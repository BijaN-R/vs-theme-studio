package theme

import (
	"path/filepath"
	"testing"
)

func TestVSIXExportsFluentShellAndPreservesLegacyColors(t *testing.T) {
	original := Default()
	original.Entry("ShellInternal", "EnvironmentBackground").BG = "#261F43"
	original.Entry("Environment", "CommandBarGradientBegin").BG = "#281F44"
	original.Entry("Environment", "FileTabBackground").BG = "#312445"
	original.Entry("Environment", "FileTabSelectedBackground").BG = "#432653"
	original.Entry("Environment", "ToolWindowBackground").BG = "#21101D"
	original.Entry("TreeView", "Background").BG = "#231221"
	original.Entry("TreeView", "SelectedItemActive").BG = "#512A66"
	original.Entry("TreeView", "SelectedItemInactive").BG = "#32233B"
	original.Entry("Environment", "StatusBarDefault").BG = "#261F43"
	original.Entry("Environment", "StatusBarDebugging").BG = "#C76092"
	original.Entry("ShellInternal", "StatusBarTextFillRest").BG = "#FFF0CE"

	path := filepath.Join(t.TempDir(), "Grape.vsix")
	if err := SaveNew(path, original, original.Name, "Studio", DarkFallback); err != nil {
		t.Fatal(err)
	}
	saved, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	result := saved.Themes[0]
	checks := []struct{ category, token, color string }{
		{"ShellInternal", "EnvironmentBackground", "#261F43"},
		{"ShellInternal", "EnvironmentBody", "#261F43"},
		{"ShellInternal", "EnvironmentBorderInactive", "#3C3556"},
		{"ShellInternal", "EnvironmentLayeredBackground", "#281F44"},
		{"ShellInternal", "EnvironmentLayeredBorder", "#332A4D"},
		{"ShellInternal", "EnvironmentTab", "#432653"},
		{"ShellInternal", "EnvironmentTabInactive", "#312445"},
		{"ShellInternal", "EnvironmentHeader", "#21101D"},
		{"Shell", "SolidBackgroundFillTertiary", "#231221"},
		{"Shell", "ControlFillDefault", "#512A66"},
		{"Shell", "SubtleFillSecondary", "#32233B"},
		{"ShellInternal", "StatusBarBackgroundFillRest", "#261F43"},
		{"ShellInternal", "StatusBarBackgroundFillDebugging", "#C76092"},
		{"ShellInternal", "StatusBarTextFillRest", "#FFF0CE"},
		{"Environment", "StatusBarDefault", "#261F43"},
		{"TreeView", "SelectedItemActive", "#512A66"},
	}
	for _, check := range checks {
		if entry := result.Find(check.category, check.token); entry == nil || entry.BG != check.color {
			t.Errorf("%s/%s: expected %s, got %+v", check.category, check.token, check.color, entry)
		}
	}
	for category, guid := range map[string]string{
		"Shell":         "73708ded-2d56-4aad-b8eb-73b20d3f4bff",
		"ShellInternal": "5af241b7-5627-4d12-bfb1-2b67d11127d7",
	} {
		if got := result.Categories[category]; got == nil || got.GUID != guid {
			t.Errorf("%s: wrong Fluent category GUID: %+v", category, got)
		}
	}
	if original.Find("ShellInternal", "EnvironmentBody").BG != "" {
		t.Error("export modified the theme being edited")
	}

	result.Entry("ShellInternal", "StatusBarBackgroundFillRest").BG = "#291435"
	if err := saved.SaveArchive(path); err != nil {
		t.Fatal(err)
	}
	reopened, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Themes[0].Find("ShellInternal", "StatusBarBackgroundFillRest"); got == nil || got.BG != "#291435" {
		t.Fatalf("overwriting the archive lost the explicit Fluent color: %+v", got)
	}
}

func TestFluentChromeDividersUseEffectiveCaptionAndPreserveOverrides(t *testing.T) {
	original := Default()
	original.Entry("ShellInternal", "EnvironmentBackground").BG = "#261F43"
	original.Entry("ShellInternal", "EnvironmentBackground").BG = "#352358"
	original.Entry("ShellInternal", "EnvironmentBorderInactive").BG = "#6F6782"
	original.Entry("ShellInternal", "EnvironmentBorder").BG = "#9184EE"

	result, _, err := ParsePkgdef(string(SerializePkgdef([]*Theme{original})))
	if err != nil {
		t.Fatal(err)
	}
	caption := result[0].Find("Environment", "MainWindowActiveCaption")
	if caption == nil || caption.BG != "#352358" {
		t.Fatalf("legacy caption did not follow the exported Fluent background: %+v", caption)
	}
	for name, want := range map[string]string{
		"EnvironmentBody":           "#352358",
		"EnvironmentBorderInactive": "#6F6782",
		"EnvironmentBorder":         "#9184EE",
	} {
		if entry := result[0].Find("ShellInternal", name); entry == nil || entry.BG != want {
			t.Errorf("%s: expected %s, got %+v", name, want, entry)
		}
	}
}

func TestFixDarkUIRestoresChromeInheritance(t *testing.T) {
	original := Default()
	original.Entry("ShellInternal", "EnvironmentBody").BG = "#131415"
	original.Entry("ShellInternal", "EnvironmentBorderInactive").BG = "#161718"
	original.Entry("ShellInternal", "EnvironmentBorder").BG = "#9184EE"
	original.FixDarkUI()
	original.Entry("ShellInternal", "EnvironmentBackground").BG = "#261F43"

	saved, _, err := ParsePkgdef(string(SerializePkgdef([]*Theme{original})))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"EnvironmentBody":           "#261F43",
		"EnvironmentBorderInactive": "#3C3556",
		"EnvironmentBorder":         "#9184EE",
	} {
		if entry := saved[0].Find("ShellInternal", name); entry == nil || entry.BG != want {
			t.Errorf("%s: expected %s, got %+v", name, want, entry)
		}
	}
}

func TestPrimaryChromeColorAndEditableTokens(t *testing.T) {
	theme := Default()
	for _, name := range []string{"EnvironmentBackground", "EnvironmentBody", "EnvironmentBorderInactive"} {
		if theme.Find(shellInternal, name) == nil {
			t.Fatalf("missing editable token %s", name)
		}
	}
	if theme.Find(shellInternal, "EnvironmentBody").BG != "" || theme.Find(shellInternal, "EnvironmentBorderInactive").BG != "" {
		t.Fatal("dependent overrides should initially be disabled")
	}
	theme.Entry(shellInternal, "EnvironmentBackground").BG = "#261F43"
	theme.Mirror(shellInternal, "EnvironmentBackground")
	if theme.Find(environment, "MainWindowActiveCaption").BG != "#261F43" {
		t.Fatal("legacy caption did not follow primary background")
	}
	legacy := theme.Clone()
	delete(legacy.Categories, shellInternal)
	imported, _, err := ParsePkgdef(string(SerializePkgdef([]*Theme{legacy})))
	if err != nil {
		t.Fatal(err)
	}
	if imported[0].Find(shellInternal, "EnvironmentBackground").BG != "#261F43" {
		t.Fatal("legacy import did not initialize primary background")
	}
}
