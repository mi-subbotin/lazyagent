package antigravity

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mi-subbotin/lazyagent/internal/model"
)

func TestSourceScansPluginBundle(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	plugin := filepath.Join(home, ".gemini", "config", "plugins", "review-pack")
	mustWrite(t, filepath.Join(plugin, "skills", "triage", "SKILL.md"), "---\nname: triage\ndescription: triage bugs\n---\nbody\n")
	mustWrite(t, filepath.Join(plugin, "agents", "reviewer.md"), "---\nname: reviewer\ndescription: review PRs\n---\nbody\n")
	mustWrite(t, filepath.Join(plugin, "mcp_config.json"), `{"mcpServers":{"linear":{"command":"linear-mcp"}}}`)
	mustWrite(t, filepath.Join(plugin, "hooks.json"), `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo hi"}]}]}}`)

	items, err := Source{}.List(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[model.Kind]bool{}
	for _, it := range items {
		if it.Origin != model.OriginAntigravity {
			t.Fatalf("origin = %v, want Antigravity", it.Origin)
		}
		if it.Meta["plugin"] != "review-pack" {
			t.Fatalf("plugin meta missing for %+v", it)
		}
		seen[it.Kind] = true
	}
	for _, k := range []model.Kind{model.KindSkill, model.KindAgent, model.KindMCP, model.KindHook} {
		if !seen[k] {
			t.Fatalf("missing kind %s in %+v", k, items)
		}
	}
}

func TestSourceScansLocalAgentsRoot(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("HOME", home)
	mustWrite(t, filepath.Join(project, ".agents", "mcp_config.json"), `{"servers":{"fs":{"command":"fs-mcp"}}}`)

	items, err := Source{}.List(nil, project)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1: %+v", len(items), items)
	}
	if items[0].Scope != model.ScopeLocal || items[0].Kind != model.KindMCP {
		t.Fatalf("item = %+v", items[0])
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
