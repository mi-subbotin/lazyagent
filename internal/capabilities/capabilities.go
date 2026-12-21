// Package capabilities is the single registry for what each origin can
// store and how lazyagent can project it.
package capabilities

import "github.com/mi-subbotin/lazyagent/internal/model"

type ProjectionMode int

const (
	ProjectionNone ProjectionMode = iota
	ProjectionLink
	ProjectionLossy
	ProjectionEntrySameOrigin
	ProjectionReadOnly
)

type Capability struct {
	Origin model.Origin
	Kind   model.Kind
	Mode   ProjectionMode
}

var toolOrigins = []model.Origin{
	model.OriginClaude,
	model.OriginCodex,
	model.OriginGemini,
	model.OriginAntigravity,
}

func ToolOrigins() []model.Origin {
	return append([]model.Origin(nil), toolOrigins...)
}

func Matrix() []Capability {
	var out []Capability
	for _, o := range toolOrigins {
		for _, k := range []model.Kind{
			model.KindSkill,
			model.KindAgent,
			model.KindMCP,
			model.KindPrompt,
			model.KindMemory,
			model.KindHook,
		} {
			out = append(out, Capability{Origin: o, Kind: k, Mode: Mode(o, k)})
		}
	}
	return out
}

func Mode(origin model.Origin, kind model.Kind) ProjectionMode {
	switch origin {
	case model.OriginClaude:
		switch kind {
		case model.KindSkill, model.KindAgent, model.KindPrompt, model.KindMemory:
			return ProjectionLink
		case model.KindMCP, model.KindHook:
			return ProjectionEntrySameOrigin
		}
	case model.OriginCodex:
		switch kind {
		case model.KindSkill, model.KindPrompt, model.KindMemory:
			return ProjectionLink
		case model.KindAgent:
			return ProjectionLossy
		case model.KindMCP:
			return ProjectionEntrySameOrigin
		}
	case model.OriginGemini:
		switch kind {
		case model.KindSkill, model.KindAgent, model.KindMemory:
			return ProjectionLink
		case model.KindPrompt:
			return ProjectionLossy
		case model.KindMCP, model.KindHook:
			return ProjectionEntrySameOrigin
		}
	case model.OriginAntigravity:
		// Antigravity support starts read-only because plugin bundles can
		// contain multiple artifact kinds under one install unit.
		switch kind {
		case model.KindSkill, model.KindAgent, model.KindMCP, model.KindPrompt, model.KindMemory, model.KindHook:
			return ProjectionReadOnly
		}
	}
	return ProjectionNone
}

func CanProject(kind model.Kind, origin model.Origin) bool {
	mode := Mode(origin, kind)
	return mode == ProjectionLink || mode == ProjectionLossy
}

func IsLossy(kind model.Kind, origin model.Origin) bool {
	return Mode(origin, kind) == ProjectionLossy
}

func IsEntrySameOrigin(kind model.Kind, origin model.Origin) bool {
	return Mode(origin, kind) == ProjectionEntrySameOrigin
}
