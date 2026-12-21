package tui

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mi-subbotin/lazyagent/internal/budget"
	"github.com/mi-subbotin/lazyagent/internal/model"
)

type sourceLoadedMsg struct {
	generation uint64
	index      int
	items      []model.Item
	err        error
}

type loadState struct {
	ctx      context.Context
	cancel   context.CancelFunc
	slots    []*sourceLoadedMsg
	received int
	failures []string
}

func newLoad(n int) loadState {
	ctx, cancel := context.WithCancel(context.Background())
	return loadState{ctx: ctx, cancel: cancel, slots: make([]*sourceLoadedMsg, n)}
}

// Model copies share the locks. An adapter may ignore cancellation, so a
// retry must not run another scan of the same adapter concurrently.
type loadLocks struct {
	sources []sync.Mutex
	checks  sync.Mutex
}

func (m Model) reload() (Model, tea.Cmd) {
	m.load.cancel()
	m.loadGeneration++
	m.load = newLoad(len(m.srcs))
	m.loading = true
	return m, m.loadCmd()
}

func (m Model) loadCmd() tea.Cmd {
	if len(m.srcs) == 0 {
		return func() tea.Msg { return itemsLoadedMsg{generation: m.loadGeneration} }
	}
	cmds := make([]tea.Cmd, len(m.srcs))
	for i, src := range m.srcs {
		cmds[i] = func() tea.Msg {
			lock := &m.locks.sources[i]
			lock.Lock()
			defer lock.Unlock()
			if m.load.ctx.Err() != nil {
				return nil
			}
			items, err := src.List(m.load.ctx, m.projectDir)
			return sourceLoadedMsg{m.loadGeneration, i, items, err}
		}
	}
	return tea.Batch(cmds...)
}

func (m Model) receiveSource(msg sourceLoadedMsg) (tea.Model, tea.Cmd) {
	l := &m.load
	if !m.loading || msg.index < 0 || msg.index >= len(l.slots) || msg.generation != m.loadGeneration || l.slots[msg.index] != nil {
		return m, nil
	}
	l.slots[msg.index] = &msg
	l.received++
	if msg.err != nil {
		l.failures = append(l.failures, m.srcs[msg.index].Name())
	}
	var all []model.Item
	for _, slot := range l.slots {
		if slot != nil && slot.err == nil {
			all = append(all, slot.items...)
		}
	}
	if l.received == 1 || (msg.err == nil && len(msg.items) > 0) {
		m.publish(all)
	}
	if l.received < len(l.slots) {
		return m, nil
	}
	l.slots = nil
	if len(l.failures) > 0 {
		m.loading = false
		return m, nil
	}
	return m, m.checkCmd(all)
}

func cloneItems(items []model.Item) []model.Item {
	out := slices.Clone(items)
	for i := range out {
		out[i].Meta = maps.Clone(out[i].Meta)
		out[i].ValidationWarnings = slices.Clone(out[i].ValidationWarnings)
	}
	return out
}

func (m *Model) publish(items []model.Item) {
	it, ok := m.currentItem()
	m.items = items
	m.rebuildTree()
	if ok {
		key := itemDupKey(it)
		for i, n := range m.tree {
			if n.itemIdx >= 0 && itemDupKey(m.items[n.itemIdx]) == key {
				m.cursor = i
				return
			}
		}
	}
}

func (m Model) readOnly() bool { return m.loading || len(m.load.failures) > 0 }

func (m Model) hasPreview() bool {
	return len(m.items) > 0 && (!m.loading || m.load.received > 0)
}

func (m Model) loadStatus() string {
	if len(m.load.failures) > 0 && !m.loading {
		return "Failed: " + strings.Join(m.load.failures, ", ") + " · read-only · r retry · q quit"
	}
	stage := fmt.Sprintf("Loading %d/%d", m.load.received, len(m.srcs))
	if m.load.received == len(m.srcs) {
		stage = "Checking items"
	}
	if !m.hasPreview() {
		return stage + " · q quit"
	}
	return stage + " · read-only · / filter · q quit"
}

func (m Model) retry() (tea.Model, tea.Cmd) {
	clear(m.glamourCache)
	clear(m.sessionBodyCache)
	clear(m.budgetCache)
	budget.ResetEstimateCache()
	return m.reload()
}

func (m Model) whileLoading(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		m.load.cancel()
		return m, tea.Quit
	}
	if m.helpOpen {
		m.helpOpen = false
		return m, nil
	}
	if !m.hasPreview() {
		switch key {
		case "q":
			m.load.cancel()
			return m, tea.Quit
		case "r":
			return m.retry()
		}
		return m, nil
	}
	if m.filterMode {
		return m.updateFilter(msg)
	}
	if m.detailFull {
		return m.updateDetail(msg)
	}
	switch key {
	case "q":
		m.load.cancel()
		return m, tea.Quit
	case "r":
		return m.retry()
	case "/":
		m.filterMode = true
		m.focus = focusTree
	case "esc":
		m.filterText = ""
		m.rebuildTree()
	case "tab", "enter":
		return m.activate(), nil
	case "j", "k", "h", "l", "up", "down", "left", "right", "t":
		return m.updateTree(msg)
	}
	return m, nil
}
