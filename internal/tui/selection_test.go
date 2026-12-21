package tui

import (
	"strings"
	"testing"

	"github.com/mi-subbotin/lazyagent/internal/model"
)

func TestRenderMarkdownCacheUsesConfigKey(t *testing.T) {
	m := New(nil, "")
	path := "/tmp/settings.json"
	first := model.Item{
		Origin: model.OriginClaude, Kind: model.KindMCP, Scope: model.ScopeGlobal,
		Name: "first", Path: path, ConfigKey: "mcpServers/first",
	}
	second := model.Item{
		Origin: model.OriginClaude, Kind: model.KindMCP, Scope: model.ScopeGlobal,
		Name: "second", Path: path, ConfigKey: "mcpServers/second",
	}

	_ = m.renderMarkdown(first, formatJSON, "```json\n{\"command\":\"first\"}\n```", 80)
	got := strings.Join(m.renderMarkdown(second, formatJSON, "```json\n{\"command\":\"second\"}\n```", 80), "\n")
	if !strings.Contains(got, "second") {
		t.Fatalf("second MCP detail reused cached first entry:\n%s", got)
	}
}

func TestSpaceSelectsAndDeleteUsesSelection(t *testing.T) {
	items := []model.Item{
		{Origin: model.OriginClaude, Kind: model.KindSkill, Scope: model.ScopeGlobal, Name: "alpha", Path: "/tmp/alpha/SKILL.md", Storage: model.StorageDir},
		{Origin: model.OriginClaude, Kind: model.KindSkill, Scope: model.ScopeGlobal, Name: "beta", Path: "/tmp/beta/SKILL.md", Storage: model.StorageDir},
	}
	m := newTestModel(t, items, "")
	m.expanded["Claude"] = true
	m.expanded["Claude/Skills"] = true
	m.expanded["Claude/Skills/Global"] = true
	m.rebuildTree()

	m.cursor = treeIndexByName(t, m, "alpha")
	m = feed(t, m, "space")
	m.cursor = treeIndexByName(t, m, "beta")
	m = feed(t, m, "space")
	m = feed(t, m, "d")

	if m.pending == nil {
		t.Fatal("d should open delete confirmation")
	}
	if got := len(m.pending.items); got != 2 {
		t.Fatalf("pending delete items = %d, want 2", got)
	}
}

func treeIndexByName(t *testing.T, m Model, name string) int {
	t.Helper()
	for i, n := range m.tree {
		if !n.isGroup && n.itemIdx >= 0 && m.items[n.itemIdx].Name == name {
			return i
		}
	}
	t.Fatalf("tree item %q not found", name)
	return 0
}
