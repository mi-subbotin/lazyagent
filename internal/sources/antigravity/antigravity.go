package antigravity

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/mi-subbotin/lazyagent/internal/model"
	"github.com/mi-subbotin/lazyagent/internal/parse"
	"github.com/mi-subbotin/lazyagent/internal/store"
)

// Source reads Google Antigravity customisation files. Antigravity
// overlaps with Gemini under ~/.gemini/config, but it has its own
// plugin-bundle concept and workspace `.agents/` directory, so lazyagent
// keeps it as a separate Origin.
type Source struct{}

func (Source) Name() string { return "antigravity" }

func (s Source) List(_ context.Context, projectDir string) ([]model.Item, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	var out []model.Item
	globalRoot := filepath.Join(home, ".gemini", "config")
	out = append(out, scanRoot(globalRoot, model.ScopeGlobal)...)
	out = append(out, scanPlugins(filepath.Join(globalRoot, "plugins"), model.ScopeGlobal)...)

	if projectDir != "" {
		localRoot := filepath.Join(projectDir, ".agents")
		out = append(out, scanRoot(localRoot, model.ScopeLocal)...)
		out = append(out, scanPlugins(filepath.Join(localRoot, "plugins"), model.ScopeLocal)...)
	}
	return out, nil
}

func scanRoot(root string, scope model.Scope) []model.Item {
	var out []model.Item
	out = append(out, scanSkills(filepath.Join(root, "skills"), scope, "")...)
	out = append(out, scanAgents(filepath.Join(root, "agents"), scope, "")...)
	out = append(out, scanRules(filepath.Join(root, "rules"), scope, "")...)
	out = append(out, scanMCPConfig(filepath.Join(root, "mcp_config.json"), scope, "")...)
	out = append(out, scanHooksFile(filepath.Join(root, "hooks.json"), scope, "")...)
	return out
}

func scanPlugins(root string, scope model.Scope) []model.Item {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out []model.Item
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pluginRoot := filepath.Join(root, e.Name())
		plugin := e.Name()
		out = append(out, scanSkills(filepath.Join(pluginRoot, "skills"), scope, plugin)...)
		out = append(out, scanAgents(filepath.Join(pluginRoot, "agents"), scope, plugin)...)
		out = append(out, scanRules(filepath.Join(pluginRoot, "rules"), scope, plugin)...)
		out = append(out, scanMCPConfig(filepath.Join(pluginRoot, "mcp_config.json"), scope, plugin)...)
		out = append(out, scanHooksFile(filepath.Join(pluginRoot, "hooks.json"), scope, plugin)...)
	}
	return out
}

func scanSkills(dir string, scope model.Scope, plugin string) []model.Item {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []model.Item
	for _, e := range entries {
		if !dirOrLinkToDir(dir, e) {
			continue
		}
		path := filepath.Join(dir, e.Name(), "SKILL.md")
		data, err := os.ReadFile(path)
		if err != nil {
			slog.Warn("antigravity: skip skill", "path", path, "err", err)
			continue
		}
		fm := parse.Parse(string(data))
		name := fm.Fields["name"]
		if name == "" {
			name = e.Name()
		}
		parseErr, warnings := parse.DiagnoseFrontmatter(fm, []string{"name", "description"})
		out = append(out, model.Item{
			Origin:             model.OriginAntigravity,
			Kind:               model.KindSkill,
			Scope:              scope,
			Name:               name,
			Path:               path,
			Description:        withPlugin(fm.Fields["description"], plugin),
			Body:               fm.Body,
			Meta:               withPluginMeta(fm.Fields, plugin),
			Storage:            model.StorageDir,
			Shared:             store.ResolvesToStore(filepath.Join(dir, e.Name())),
			ParseError:         parseErr,
			ValidationWarnings: warnings,
		})
	}
	return out
}

func scanAgents(dir string, scope model.Scope, plugin string) []model.Item {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []model.Item
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		fm := parse.Parse(string(data))
		name := fm.Fields["name"]
		if name == "" {
			name = strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		}
		parseErr, warnings := parse.DiagnoseFrontmatter(fm, []string{"name", "description"})
		out = append(out, model.Item{
			Origin:             model.OriginAntigravity,
			Kind:               model.KindAgent,
			Scope:              scope,
			Name:               name,
			Path:               path,
			Description:        withPlugin(fm.Fields["description"], plugin),
			Body:               fm.Body,
			Meta:               withPluginMeta(fm.Fields, plugin),
			Storage:            model.StorageFile,
			Shared:             store.ResolvesToStore(path),
			ParseError:         parseErr,
			ValidationWarnings: warnings,
		})
	}
	return out
}

func scanRules(dir string, scope model.Scope, plugin string) []model.Item {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []model.Item
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		name := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		out = append(out, model.Item{
			Origin:      model.OriginAntigravity,
			Kind:        model.KindMemory,
			Scope:       scope,
			Name:        name,
			Path:        path,
			Description: withPlugin("Antigravity rule", plugin),
			Body:        string(data),
			Meta:        pluginMeta(plugin),
			Storage:     model.StorageFile,
			Shared:      store.ResolvesToStore(path),
		})
	}
	return out
}

func scanMCPConfig(path string, scope model.Scope, plugin string) []model.Item {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	servers, ok := firstMap(raw, "mcpServers", "servers", "mcp_servers")
	if !ok {
		return nil
	}
	out := make([]model.Item, 0, len(servers))
	for name, entry := range servers {
		out = append(out, model.Item{
			Origin:      model.OriginAntigravity,
			Kind:        model.KindMCP,
			Scope:       scope,
			Name:        name,
			Path:        path,
			Description: withPlugin(mcpDescription(entry), plugin),
			RawJSON:     parse.MCPToJSON(entry),
			RawTOML:     parse.MCPToTOML(entry),
			Storage:     model.StorageEntry,
			ConfigKey:   parse.JoinKey("mcpServers", name),
			Meta:        pluginMeta(plugin),
		})
	}
	return out
}

func scanHooksFile(path string, scope model.Scope, plugin string) []model.Item {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	hooksAny, ok := raw["hooks"].(map[string]any)
	if !ok {
		hooksAny = raw
	}
	var out []model.Item
	for event, eventEntriesAny := range hooksAny {
		eventEntries, ok := eventEntriesAny.([]any)
		if !ok {
			continue
		}
		for matcherIdx, eventEntryAny := range eventEntries {
			eventEntry, ok := eventEntryAny.(map[string]any)
			if !ok {
				continue
			}
			matcher, _ := eventEntry["matcher"].(string)
			innerHooks, ok := eventEntry["hooks"].([]any)
			if !ok {
				innerHooks = []any{eventEntry}
			}
			for hookIdx, innerAny := range innerHooks {
				inner, ok := innerAny.(map[string]any)
				if !ok {
					continue
				}
				command, _ := inner["command"].(string)
				name := event
				if matcher != "" {
					name = event + ":" + matcher
				}
				if len(innerHooks) > 1 {
					name = fmt.Sprintf("%s[%d]", name, hookIdx)
				}
				configKey := fmt.Sprintf("hooks/%s/%d/hooks/%d", event, matcherIdx, hookIdx)
				out = append(out, model.Item{
					Origin:      model.OriginAntigravity,
					Kind:        model.KindHook,
					Scope:       scope,
					Name:        name,
					Path:        path,
					Description: withPlugin(hookDescription(command), plugin),
					Body:        hookBody(event, matcher, inner),
					RawJSON:     parse.MCPToJSON(inner),
					RawTOML:     parse.MCPToTOML(inner),
					Storage:     model.StorageEntry,
					ConfigKey:   configKey,
					ParseError:  validateHookEntry(inner),
					Meta: map[string]string{
						"event":   event,
						"matcher": matcher,
						"command": command,
						"plugin":  plugin,
					},
				})
			}
		}
	}
	return out
}

func dirOrLinkToDir(parent string, e fs.DirEntry) bool {
	if e.IsDir() {
		return true
	}
	if e.Type()&fs.ModeSymlink == 0 {
		return false
	}
	info, err := os.Stat(filepath.Join(parent, e.Name()))
	return err == nil && info.IsDir()
}

func firstMap(m map[string]any, keys ...string) (map[string]any, bool) {
	for _, k := range keys {
		if v, ok := m[k].(map[string]any); ok {
			return v, true
		}
	}
	return nil, false
}

func withPlugin(s, plugin string) string {
	if plugin == "" {
		return s
	}
	if s == "" {
		return "plugin: " + plugin
	}
	return s + "  [plugin: " + plugin + "]"
}

func pluginMeta(plugin string) map[string]string {
	if plugin == "" {
		return nil
	}
	return map[string]string{"plugin": plugin}
}

func withPluginMeta(in map[string]string, plugin string) map[string]string {
	if plugin == "" {
		return in
	}
	out := map[string]string{}
	for k, v := range in {
		out[k] = v
	}
	out["plugin"] = plugin
	return out
}

func mcpDescription(entry any) string {
	m, ok := entry.(map[string]any)
	if !ok {
		return ""
	}
	for _, key := range []string{"command", "url", "type"} {
		if v, ok := m[key].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func hookDescription(command string) string {
	for _, ln := range strings.Split(command, "\n") {
		t := strings.TrimSpace(ln)
		if t == "" {
			continue
		}
		if len(t) > 80 {
			return t[:80] + "..."
		}
		return t
	}
	return ""
}

func hookBody(event, matcher string, inner map[string]any) string {
	var b strings.Builder
	b.WriteString("# Antigravity Hook\n\n")
	b.WriteString("WARNING: runs shell\n\n")
	b.WriteString(fmt.Sprintf("- event: `%s`\n", event))
	if matcher != "" {
		b.WriteString(fmt.Sprintf("- matcher: `%s`\n", matcher))
	}
	if t, ok := inner["type"].(string); ok && t != "" {
		b.WriteString(fmt.Sprintf("- type: `%s`\n", t))
	}
	if cmd, ok := inner["command"].(string); ok && cmd != "" {
		b.WriteString("\n```bash\n")
		b.WriteString(cmd)
		b.WriteString("\n```\n")
	}
	return b.String()
}

func validateHookEntry(inner map[string]any) string {
	var problems []string
	if cmd, ok := inner["command"].(string); !ok || strings.TrimSpace(cmd) == "" {
		problems = append(problems, "missing or empty command")
	}
	if t, ok := inner["type"].(string); !ok || strings.TrimSpace(t) == "" {
		problems = append(problems, "missing type")
	}
	return strings.Join(problems, "; ")
}
