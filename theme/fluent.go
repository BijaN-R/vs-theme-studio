package theme

import (
	"fmt"
	"strconv"
)

const (
	shell         = "Shell"
	shellInternal = "ShellInternal"
	environment   = "Environment"
	treeView      = "TreeView"
)

var chromeDividers = []string{"EnvironmentBody", "EnvironmentBorderInactive", "EnvironmentLayeredBorder"}

// Establish the primary shell color when creating or importing a theme.
// Empty dependent entries remain editable and visible without overriding it.
func (t *Theme) prepareChrome() {
	background := t.Entry(shellInternal, "EnvironmentBackground")
	if background.BG == "" {
		if caption := t.Find(environment, "MainWindowActiveCaption"); caption != nil {
			background.BG = caption.BG
		}
		if background.BG == "" {
			background.BG = "#171B24"
		}
	}
	color := background.BG
	t.Entry(environment, "MainWindowActiveCaption").BG = color
	t.Entry(shellInternal, "EnvironmentBody")
	t.Entry(shellInternal, "EnvironmentBorderInactive")
}

// Fluent shell brushes in VS 2026 read raw colors from the background slot.
// Preserve the legacy entries for VS 2022 and keep explicit Fluent overrides.
func (t *Theme) migrateFluentShell() {
	read := func(category, name string) Entry {
		if entry := t.Find(category, name); entry != nil {
			return *entry
		}
		return Entry{}
	}
	add := func(category, name, color string) {
		if color != "" && t.Find(category, name) == nil {
			t.Entry(category, name).BG = color
		}
	}

	caption := read(environment, "MainWindowActiveCaption")
	commandBar := read(environment, "CommandBarGradientBegin")
	fillMissing := func(name, color string) {
		if color != "" && read(shellInternal, name).BG == "" {
			t.Entry(shellInternal, name).BG = color
		}
	}
	fillMissing("EnvironmentBackground", firstColor(caption.BG, commandBar.BG))
	add(shellInternal, "EnvironmentLayeredBackground", firstColor(commandBar.BG, caption.BG))
	chromeBackground := read(shellInternal, "EnvironmentBackground").BG
	if chromeBackground != "" {
		t.Entry(environment, "MainWindowActiveCaption").BG = chromeBackground
	}
	fillMissing("EnvironmentBody", chromeBackground)
	fillMissing("EnvironmentBorderInactive", lightenChrome(chromeBackground, 10))
	toolbarBackground := firstColor(read(shellInternal, "EnvironmentLayeredBackground").BG, chromeBackground)
	fillMissing("EnvironmentLayeredBorder", lightenChrome(toolbarBackground, 5))

	tabs := read(environment, "FileTabBackground")
	selectedTab := read(environment, "FileTabSelectedBackground")
	add(shellInternal, "EnvironmentTab", firstColor(selectedTab.BG, tabs.BG))
	add(shellInternal, "EnvironmentTabInactive", tabs.BG)

	toolWindow := read(environment, "ToolWindowBackground")
	tree := read(treeView, "Background")
	add(shellInternal, "EnvironmentHeader", firstColor(toolWindow.BG, tree.BG))
	add(shellInternal, "EnvironmentHeaderInactive", firstColor(toolWindow.BG, tree.BG))
	// The pane and item styles also share brushes with other Fluent controls.
	add(shell, "SolidBackgroundFillTertiary", firstColor(tree.BG, toolWindow.BG, tabs.BG))
	add(shell, "SurfaceBackgroundFillDefault", firstColor(tree.BG, toolWindow.BG))
	add(shell, "ControlFillDefault", read(treeView, "SelectedItemActive").BG)
	add(shell, "SubtleFillSecondary", read(treeView, "SelectedItemInactive").BG)

	for _, mode := range []struct {
		legacy string
		fluent string
	}{
		{"StatusBarDefault", "Rest"},
		{"StatusBarDebugging", "Debugging"},
		{"StatusBarBuilding", "Building"},
	} {
		status := read(environment, mode.legacy)
		add(shellInternal, "StatusBarBackgroundFill"+mode.fluent, status.BG)
		text := read(environment, "StatusBarText")
		add(shellInternal, "StatusBarTextFill"+mode.fluent, firstColor(status.FG, text.BG))
	}
}

func firstColor(colors ...string) string {
	for _, color := range colors {
		if color != "" {
			return color
		}
	}
	return ""
}

// Mix each RGB channel toward white while preserving the original alpha.
func lightenChrome(color string, percent int) string {
	if len(color) != 7 && len(color) != 9 {
		return color
	}
	var rgb [3]int
	for i := range rgb {
		start := 1 + i*2
		channel, err := strconv.ParseUint(color[start:start+2], 16, 8)
		if err != nil {
			return color
		}
		value := int(channel)
		rgb[i] = value + ((255-value)*percent+50)/100
	}
	return fmt.Sprintf("#%02X%02X%02X%s", rgb[0], rgb[1], rgb[2], color[7:])
}
