package theme

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strings"
)

const (
	DarkFallback  = "{1ded0138-47ce-435e-84ef-9ec1f439b749}"
	LightFallback = "{de3dbbcd-f642-433c-8353-8f1df4370aba}"
	Language      = "Text Editor Language Service Items"
	CPP           = "Cpp Text Editor MEF Items"
	Roslyn        = "Roslyn Text Editor MEF Items"
	Editor        = "Text Editor Text Manager Items"
)

var coreKeys = []string{"Comment", "Identifier", "Keyword", "Number", "String"}

type Entry struct {
	Name   string
	BG, FG string
}
type Category struct {
	GUID    string
	Entries []Entry
}
type Theme struct {
	GUID, Name, Fallback string
	Categories           map[string]*Category
}

func uuid() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func NormalizeColor(color string) (string, error) {
	color = strings.TrimPrefix(strings.TrimSpace(color), "#")
	if len(color) == 3 {
		color = fmt.Sprintf("%c%c%c%c%c%c", color[0], color[0], color[1], color[1], color[2], color[2])
	}
	if _, err := hex.DecodeString(color); err != nil || len(color) != 6 && len(color) != 8 {
		return "", fmt.Errorf("enter a 3-, 6- or 8-digit hex color")
	}
	if len(color) == 8 && strings.EqualFold(color[6:], "ff") {
		color = color[:6]
	}
	return "#" + strings.ToUpper(color), nil
}

func Slot(category, key string) string {
	switch {
	case slices.Contains(dualColorKeys[category], key):
		return "both"
	case category == shell || category == shellInternal || slices.Contains(singleBackgroundKeys[category], key):
		return "bg"
	case category == Language || category == CPP || category == Roslyn:
		return "fg"
	default:
		return "both"
	}
}

func Default() *Theme {
	t := &Theme{"{" + uuid() + "}", "Midnight Dark", DarkFallback, make(map[string]*Category)}
	for _, row := range defaultColors {
		c := t.ensure(row[0])
		c.Entries = append(c.Entries, Entry{row[1], row[2], row[3]})
	}
	t.prepareChrome()
	return t
}

func (t *Theme) ensure(category string) *Category {
	c := t.Categories[category]
	if c == nil {
		guid := categoryGUIDs[category]
		if guid == "" {
			guid = uuid()
		}
		c = &Category{GUID: guid}
		t.Categories[category] = c
	}
	return c
}

func (t *Theme) Find(category, key string) *Entry {
	c := t.Categories[category]
	if c != nil {
		for i := range c.Entries {
			if strings.EqualFold(c.Entries[i].Name, key) {
				return &c.Entries[i]
			}
		}
	}
	return nil
}

func (t *Theme) Entry(category, key string) *Entry {
	if e := t.Find(category, key); e != nil {
		return e
	}
	c := t.ensure(category)
	c.Entries = append(c.Entries, Entry{Name: key})
	return &c.Entries[len(c.Entries)-1]
}

func (t *Theme) Clone() *Theme {
	clone := *t
	clone.Categories = maps.Clone(t.Categories)
	for name, c := range t.Categories {
		clone.Categories[name] = &Category{GUID: c.GUID, Entries: slices.Clone(c.Entries)}
	}
	return &clone
}

func (t *Theme) migrateLanguage() int {
	if c := t.Categories[Language]; c != nil {
		c.GUID = categoryGUIDs[Language]
	}
	count := 0
	for _, category := range []string{CPP, Roslyn} {
		for _, key := range coreKeys {
			if e := t.Find(category, key); e != nil && t.Find(Language, key) == nil {
				target := t.Entry(Language, key)
				target.BG, target.FG = e.BG, e.FG
				count++
			}
		}
	}
	return count
}

func (t *Theme) Mirror(category, key string) {
	if category == shellInternal && key == "EnvironmentBackground" {
		t.prepareChrome()
	}
	index := slices.IndexFunc(coreKeys, func(core string) bool { return strings.EqualFold(core, key) })
	e := t.Find(category, key)
	if index < 0 || e == nil {
		return
	}
	canonical := coreKeys[index]
	switch category {
	case Language:
		for _, name := range []string{CPP, Roslyn} {
			if mirror := t.Find(name, canonical); mirror != nil {
				mirror.BG, mirror.FG = e.BG, e.FG
			}
		}
	case CPP, Roslyn:
		mirror := t.Entry(Language, canonical)
		mirror.BG, mirror.FG = e.BG, e.FG
	}
}

func (t *Theme) SyncExplorer() error {
	plain := t.Find(Editor, "Plain Text")
	if plain == nil || plain.BG == "" {
		return fmt.Errorf("Plain Text background is not set")
	}
	tree := t.Entry("TreeView", "Background")
	tree.BG = plain.BG
	if tree.FG == "" {
		tree.FG = "#CBD5E1"
	}
	window := t.Entry("Environment", "ToolWindowBackground")
	window.BG, window.FG = plain.BG, ""
	return nil
}

var brokenGUIDs = map[string]string{
	"92fcfdc4-a2a6-4bad-9a91-0e0e00000000": "TreeView",
	"5551a05d-2201-431a-898e-482047e14402": "ThemedDialog",
	"b5e9bd33-6d3e-4b5d-925e-8a43b79820b4": "CommonControls",
}

func repairGUID(name string, c *Category, includeEnvironment bool) string {
	if label := brokenGUIDs[c.GUID]; label != "" {
		c.GUID = categoryGUIDs[label]
		return label
	}
	expected := categoryGUIDs[name]
	if expected == "" || c.GUID == expected {
		return ""
	}
	switch name {
	case "TreeView", "ThemedDialog", "CommonControls", "CommonDocument", Language:
	case "Environment":
		if !includeEnvironment {
			return ""
		}
	default:
		return ""
	}
	c.GUID = expected
	return name
}

func tooDark(color string) bool {
	b, _ := hex.DecodeString(strings.TrimPrefix(color, "#"))
	return len(b) < 3 || .299*float64(b[0])+.587*float64(b[1])+.114*float64(b[2]) < 105 || len(b) == 4 && b[3] < 128
}

func (t *Theme) FixDarkUI() int {
	count := 0
	for name, c := range t.Categories {
		if repairGUID(name, c, true) != "" {
			count++
		}
	}
	count += t.migrateLanguage()
	for name, c := range t.Categories {
		for i := range c.Entries {
			e := &c.Entries[i]
			if slices.Contains(singleBackgroundKeys[name], e.Name) && e.BG == "" && e.FG != "" {
				e.BG, e.FG = e.FG, ""
				count++
			}
		}
	}
	update := func(e *Entry, bg, fg string) {
		if e.BG != bg || e.FG != fg {
			e.BG, e.FG = bg, fg
			count++
		}
	}
	for _, key := range []string{"StatusBarDefault", "StatusBarDebugging", "StatusBarBuilding", "StatusBarNoSolution"} {
		e := t.Entry("Environment", key)
		bg := e.BG
		if bg == "" {
			bg = "#1F3A5F"
			if key == "StatusBarDebugging" {
				bg = "#B45309"
			}
		}
		update(e, bg, "#F1F5F9")
	}
	update(t.Entry("Environment", "StatusBarText"), "#F1F5F9", "")
	for _, name := range chromeDividers {
		if entry := t.Find(shellInternal, name); entry != nil {
			update(entry, "", entry.FG)
		}
	}
	for _, row := range defaultColors {
		switch row[0] {
		case "Environment", "CommonDocument", "ThemedDialog", "CommonControls", "TreeView", "Output Window":
			if t.Find(row[0], row[1]) == nil {
				update(t.Entry(row[0], row[1]), row[2], row[3])
			}
		}
	}
	for _, row := range repairTextColors {
		e := t.Entry(row[0], row[1])
		bg := e.BG
		if tooDark(bg) {
			bg = row[2]
		}
		update(e, bg, "")
	}
	for _, row := range repairSurfaceColors {
		e := t.Entry(row[0], row[1])
		bg, fg := e.BG, e.FG
		if bg == "" {
			bg = row[2]
		}
		if tooDark(fg) {
			fg = row[3]
		}
		update(e, bg, fg)
	}
	for _, row := range repairGlyphColors {
		e := t.Entry(row[0], row[1])
		if tooDark(e.BG) {
			update(e, row[2], "")
		}
	}
	icon := t.Entry("Environment", "IconGeneralFill")
	fill := icon.BG
	if fill == "" {
		fill = icon.FG
	}
	if tooDark(fill) {
		fill = "#999999"
	}
	update(icon, fill, "")
	t.Fallback = DarkFallback
	return count
}
