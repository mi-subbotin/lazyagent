package tui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mi-subbotin/lazyagent/internal/actions"
	"github.com/mi-subbotin/lazyagent/internal/model"
)

type healthOverlay struct {
	rows   []healthRow
	cursor int
}

type healthRow struct {
	itemIdx  int
	category string
	title    string
	detail   string
	priority int
}

func newHealthOverlay(m *Model) *healthOverlay {
	cutoffDays := m.unusedDays
	if cutoffDays <= 0 {
		cutoffDays = 30
	}
	now := time.Now()
	var rows []healthRow
	for i, it := range m.items {
		if it.Kind == model.KindSession || it.Origin == model.OriginShared {
			continue
		}
		est := m.itemTokenEstimate(it)
		unused := it.LastSeen.IsZero() || now.Sub(it.LastSeen) > time.Duration(cutoffDays)*24*time.Hour
		heavy := est >= budgetWarnTokens
		useCount := useCount30(it)
		base := fmt.Sprintf("%s/%s · %s · %s", it.Origin, it.Kind, it.Scope, lastSeenLabel(it.LastSeen, now))
		if useCount >= 0 {
			base += fmt.Sprintf(" · used %d in 30d", useCount)
		}
		if est > 0 {
			base += fmt.Sprintf(" · ~%s tokens", formatHealthTokens(est))
		}
		add := func(priority int, category string) {
			rows = append(rows, healthRow{
				itemIdx:  i,
				category: category,
				title:    it.Name,
				detail:   base,
				priority: priority,
			})
		}
		switch {
		case heavy && unused:
			add(0, "Heavy + unused")
		case it.ParseError != "":
			add(1, "Invalid")
		case it.DupGroup != "":
			add(2, "Duplicate")
		case unused:
			add(3, fmt.Sprintf("Unused %dd", cutoffDays))
		case heavy:
			add(4, "Heavy context")
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].priority != rows[j].priority {
			return rows[i].priority < rows[j].priority
		}
		return rows[i].title < rows[j].title
	})
	return &healthOverlay{rows: rows}
}

func (m Model) updateHealthOverlay(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	h := m.healthOverlay
	switch msg.String() {
	case "esc", "q":
		m.healthOverlay = nil
		return m, nil
	case "down", "j":
		if h.cursor < len(h.rows)-1 {
			h.cursor++
		}
		return m, nil
	case "up", "k":
		if h.cursor > 0 {
			h.cursor--
		}
		return m, nil
	case "enter", "tab":
		return m.jumpToHealthItem(), nil
	case "d":
		it, ok := m.healthItem()
		if !ok {
			return m, nil
		}
		m.healthOverlay = nil
		m.pending = &pendingOp{kind: pendDelete, item: it, items: []model.Item{it}}
		return m, nil
	case "f":
		it, ok := m.healthItem()
		if !ok {
			return m, nil
		}
		if it.ParseError == "" {
			m.setToast("fix: item is not invalid")
			return m, nil
		}
		plan, err := actions.Fix(it)
		if err != nil {
			m.setToast("fix: " + err.Error())
			return m, nil
		}
		m.healthOverlay = nil
		m.pending = &pendingOp{kind: pendFix, item: it, items: []model.Item{it}, fix: plan, fixes: []actions.FixPlan{plan}}
		return m, nil
	case "p":
		it, ok := m.healthItem()
		if !ok {
			return m, nil
		}
		p, err := newPlacePickerForItems([]model.Item{it}, m.projectDir)
		if err != nil {
			m.setToast(err.Error())
			return m, nil
		}
		m.healthOverlay = nil
		m.placePicker = p
		return m, nil
	}
	return m, nil
}

func (m Model) healthItem() (model.Item, bool) {
	if m.healthOverlay == nil || len(m.healthOverlay.rows) == 0 {
		return model.Item{}, false
	}
	row := m.healthOverlay.rows[m.healthOverlay.cursor]
	if row.itemIdx < 0 || row.itemIdx >= len(m.items) {
		return model.Item{}, false
	}
	return m.items[row.itemIdx], true
}

func (m Model) jumpToHealthItem() Model {
	if m.healthOverlay == nil || len(m.healthOverlay.rows) == 0 {
		return m
	}
	idx := m.healthOverlay.rows[m.healthOverlay.cursor].itemIdx
	for i, n := range m.tree {
		if !n.isGroup && n.itemIdx == idx {
			m.cursor = i
			m.detailScroll = 0
			m.healthOverlay = nil
			return m
		}
	}
	it := m.items[idx]
	m.setToast("health: item is hidden by filter/collapsed groups: " + it.Name)
	return m
}

func healthOverlayText(h healthOverlay) string {
	var b strings.Builder
	b.WriteString("Context Health\n\n")
	if len(h.rows) == 0 {
		b.WriteString("Nothing to report.\n\n[esc] close")
		return b.String()
	}
	lastCat := ""
	const window = 14
	start := h.cursor - window/2
	if start < 0 {
		start = 0
	}
	end := start + window
	if end > len(h.rows) {
		end = len(h.rows)
	}
	for i := start; i < end; i++ {
		row := h.rows[i]
		if row.category != lastCat {
			if lastCat != "" {
				b.WriteString("\n")
			}
			b.WriteString(row.category + "\n")
			lastCat = row.category
		}
		cursor := "  "
		if i == h.cursor {
			cursor = "> "
		}
		fmt.Fprintf(&b, "%s%s\n", cursor, row.title)
		fmt.Fprintf(&b, "    %s\n", row.detail)
	}
	b.WriteString("\n[enter] jump  [d] delete  [p] place  [f] fix invalid  [esc] close")
	return b.String()
}

func useCount30(it model.Item) int {
	raw := it.Meta["use_count_30d"]
	if raw == "" {
		return -1
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return -1
	}
	return n
}

func lastSeenLabel(t time.Time, now time.Time) string {
	if t.IsZero() {
		return "never seen"
	}
	days := int(now.Sub(t).Hours() / 24)
	if days <= 0 {
		return "seen today"
	}
	return fmt.Sprintf("last seen %dd ago", days)
}

func formatHealthTokens(n int) string {
	if n >= 1000 {
		return fmt.Sprintf("%dk", (n+500)/1000)
	}
	return fmt.Sprintf("%d", n)
}
