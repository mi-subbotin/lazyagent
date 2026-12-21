package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mi-subbotin/lazyagent/internal/model"
	"github.com/mi-subbotin/lazyagent/internal/sources"
	"github.com/mi-subbotin/lazyagent/internal/sources/mock"
)

type blockedSource struct {
	mockSource
	gate chan struct{}
}

func (s blockedSource) List(ctx context.Context, dir string) ([]model.Item, error) {
	select {
	case <-s.gate:
		return s.mockSource.List(ctx, dir)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func startupItem(name string) model.Item {
	return model.Item{Origin: model.OriginCodex, Kind: model.KindSkill, Scope: model.ScopeGlobal, Name: name}
}

func TestStartupProgress(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	gate := make(chan struct{})
	defer close(gate)
	slow := blockedSource{mockSource{"slow", nil}, gate}
	fast := mockSource{"fast", []model.Item{startupItem("visible")}}
	m := New([]sources.Source{slow, fast}, "")
	results := make(chan tea.Msg, 2)
	go func() {
		msg := m.Init()()
		if batch, ok := msg.(tea.BatchMsg); ok {
			for _, cmd := range batch {
				go func() { results <- cmd() }()
			}
		} else {
			results <- msg
		}
	}()
	select {
	case msg := <-results:
		next, _ := m.Update(msg)
		m = next.(Model)
	case <-time.After(2 * time.Second):
		t.Fatal("fast source waited for slow source")
	}
	if len(m.items) != 1 || !strings.Contains(m.View(), "1/2") {
		t.Fatal(m.View())
	}
}

type failingSource struct{ mockSource }

func (s failingSource) List(context.Context, string) ([]model.Item, error) {
	return nil, errors.New("unavailable")
}

func TestStartupProgressAndChecks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	first := mockSource{"first", []model.Item{startupItem("alpha")}}
	second := mockSource{"second", []model.Item{startupItem("beta")}}
	m := New([]sources.Source{first, second}, "")
	m.expanded["Codex/Skills/Global"] = true
	batch := m.Init()().(tea.BatchMsg)
	m = drain(m, batch[1])
	m = feed(t, m, "/")
	m = feed(t, m, "a")
	if it, ok := m.currentItem(); !ok || it.Name != "beta" {
		t.Fatal(treeDump(m))
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 36})
	next, checks := next.Update(batch[0]())
	m = next.(Model)
	if checks == nil || !strings.Contains(m.View(), "Checking items") {
		t.Fatal(m.View())
	}
	gate := make(chan struct{})
	done := make(chan tea.Msg, 1)
	go func() { <-gate; done <- checks() }()
	defer func() {
		if gate != nil {
			close(gate)
		}
	}()
	m = feed(t, m, "enter")
	if !m.detailFull {
		t.Fatal("detail inaccessible during checks")
	}
	m = feed(t, m, "esc")
	for _, key := range []string{"d", "p", "S", "E", "e", "n", "i", "F", "Z"} {
		n, cmd := m.Update(keyMsg(key))
		m = n.(Model)
		if cmd != nil || m.pending != nil || m.placePicker != nil || m.syncing != nil || m.editing != nil || m.installing != nil || m.creating != nil || m.fixing != nil || m.restoreOverlay != nil {
			t.Fatalf("%s allowed while loading", key)
		}
	}
	close(gate)
	msg := <-done
	gate = nil
	next, _ = m.Update(msg)
	m = next.(Model)
	it, ok := m.currentItem()
	if !ok || it.Name != "beta" || m.filterText != "a" || m.readOnly() || m.items[0].Name != "alpha" || m.width != 110 {
		t.Fatal(treeDump(m))
	}
}

func TestStartupFailureRetry(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	bad := failingSource{mockSource{"broken", nil}}
	good := mockSource{"good", []model.Item{startupItem("good")}}
	for _, srcs := range [][]sources.Source{{bad}, {good, bad}} {
		m := New(srcs, "")
		m = drain(m, m.Init())
		if m.loading || !m.readOnly() || len(m.items) != len(srcs)-1 || !strings.Contains(m.View(), "broken") {
			t.Fatal(m.View())
		}
		m = feed(t, m, "S")
		if m.syncing != nil {
			t.Fatal("partial sync allowed")
		}
		srcs[len(srcs)-1] = mockSource{"fixed", nil}
		m = feed(t, m, "r")
		if m.readOnly() || strings.Contains(m.View(), "broken") {
			t.Fatal(m.View())
		}
	}
}

func TestStartupSuperseded(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := New([]sources.Source{mockSource{"ok", []model.Item{startupItem("ok")}}}, "")
	old := m.Init()()
	next, check := m.Update(old)
	stale := check()
	m, retry := next.(Model).reload()
	for _, msg := range []tea.Msg{old, stale} {
		newer, cmd := m.Update(msg)
		m = newer.(Model)
		if cmd != nil || m.load.received != 0 || !m.loading {
			t.Fatal("stale result affected pending retry")
		}
	}
	m = drain(m, retry)
	for _, msg := range []tea.Msg{old, stale, itemsLoadedMsg{}} {
		next, cmd := m.Update(msg)
		m = next.(Model)
		if cmd != nil || len(m.items) != 1 || m.readOnly() {
			t.Fatal("old load changed state")
		}
	}
}

func TestStartupScopesAndEmpty(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, srcs := range [][]sources.Source{nil, {mockSource{"empty", nil}}} {
		m := New(srcs, "")
		m = drain(m, m.Init())
		if m.readOnly() || len(m.items) != 0 {
			t.Fatal(m.View())
		}
	}
	m := New([]sources.Source{mock.Source{}}, "")
	m = drain(m, m.Init())
	for _, it := range m.items {
		if it.Scope == model.ScopeLocal {
			t.Fatal(it)
		}
	}
	count := len(m.items)
	m.SetDiscoveredProjects([]string{"/a", "/b"}, true)
	m = feed(t, m, "r")
	if len(m.items) != count+2 || m.items[count].Meta["project"] != "/a" || m.items[count+1].Meta["project"] != "/b" {
		t.Fatal(m.items)
	}
}

func TestStartupMetadataAndIsolation(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	a := startupItem("duplicate")
	a.Meta = map[string]string{"key": "original"}
	a.Path = "/a"
	b := startupItem("duplicate")
	b.Path = "/b"
	b.Origin = model.OriginClaude
	m := New([]sources.Source{mockSource{"one", []model.Item{a}}, mockSource{"two", []model.Item{b}}}, "")
	batch := m.Init()().(tea.BatchMsg)
	m = drain(m, batch[1])
	next, cmd := m.Update(batch[0]())
	preview := next.(Model)
	final := drain(preview, cmd)
	final.items[0].Meta["key"] = "new"
	if preview.items[0].Meta["key"] != "original" || preview.items[0].DupGroup != "" {
		t.Fatal("checks mutated preview")
	}
	if final.items[0].DupGroup == "" || final.items[0].DupGroup != final.items[1].DupGroup {
		t.Fatal("missing duplicate classification")
	}
}

func TestStartupQuitCancelsScan(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := New([]sources.Source{blockedSource{mockSource{"slow", nil}, make(chan struct{})}}, "")
	_, cmd := m.Update(keyMsg("q"))
	if cmd == nil || m.load.ctx.Err() == nil {
		t.Fatal("quit did not cancel pending work")
	}
}
