package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"vsthemestudio/theme"
)

type App struct {
	ctx       context.Context
	mu        sync.Mutex
	source    *theme.Source
	originals []*theme.Theme
	variant   int
}

type StudioState struct {
	Source       string
	CanOverwrite bool
	Variant      int
	Variants     []string
	Theme        *theme.Theme
	Message      string
}

func newApp() *App {
	t := theme.Default()
	app := &App{}
	app.setSource(&theme.Source{Name: "Built-in: Midnight Dark", Themes: []*theme.Theme{t}})
	return app
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) setSource(source *theme.Source) {
	a.source = source
	a.variant = 0
	a.originals = make([]*theme.Theme, len(source.Themes))
	for i, t := range source.Themes {
		a.originals[i] = t.Clone()
	}
}

func (a *App) active() *theme.Theme { return a.source.Themes[a.variant] }

func (a *App) state(message string) StudioState {
	names := make([]string, len(a.source.Themes))
	for i, t := range a.source.Themes {
		names[i] = t.Name
	}
	return StudioState{a.source.Name, a.source.HasArchive(), a.variant, names, a.active().Clone(), message}
}

func (a *App) State() StudioState {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state("")
}

func (a *App) Open() (StudioState, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Open a Visual Studio theme",
		Filters: []runtime.FileFilter{{DisplayName: "Visual Studio themes", Pattern: "*.vsix;*.pkgdef;*.zip"}},
	})
	if err != nil || path == "" {
		return a.state(""), err
	}
	source, err := theme.Load(path)
	if err != nil {
		return StudioState{}, err
	}
	a.setSource(source)
	message := "Opened " + source.Name
	if len(source.Repairs) > 0 {
		message += " · Repaired " + strings.Join(source.Repairs, ", ")
	}
	return a.state(message), nil
}

func (a *App) SelectVariant(index int) (StudioState, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if index < 0 || index >= len(a.source.Themes) {
		return StudioState{}, fmt.Errorf("unknown theme variant")
	}
	a.variant = index
	return a.state(""), nil
}

func (a *App) Rename(name string) (StudioState, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	name = strings.TrimSpace(name)
	if err := theme.ValidateName(name); err != nil {
		return StudioState{}, err
	}
	a.active().Name = name
	return a.state(""), nil
}

func (a *App) TokenSlot(category, key string) string { return theme.Slot(category, key) }

func (a *App) SetColor(category, key, slot, value string) (StudioState, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if category == "" || key == "" || (slot != "BG" && slot != "FG") {
		return StudioState{}, fmt.Errorf("select a color token and slot")
	}
	if value != "" {
		color, err := theme.NormalizeColor(value)
		if err != nil {
			return StudioState{}, err
		}
		value = color
	}
	t := a.active()
	e := t.Entry(category, key)
	if slot == "BG" {
		e.BG = value
	} else {
		e.FG = value
	}
	t.Mirror(category, key)
	return a.state(""), nil
}

func (a *App) ResetToken(category, key string) StudioState {
	a.mu.Lock()
	defer a.mu.Unlock()
	t := a.active()
	if e := t.Find(category, key); e != nil {
		e.BG, e.FG = "", ""
		if original := a.originals[a.variant].Find(category, key); original != nil {
			e.BG, e.FG = original.BG, original.FG
		}
		t.Mirror(category, key)
	}
	return a.state("Reset " + key)
}

func (a *App) SyncExplorer() (StudioState, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.active().SyncExplorer(); err != nil {
		return StudioState{}, err
	}
	return a.state("Solution Explorer background synced to the editor"), nil
}

func (a *App) FixDarkUI() StudioState {
	a.mu.Lock()
	defer a.mu.Unlock()
	count := a.active().FixDarkUI()
	return a.state(fmt.Sprintf("Dark UI repaired · %d color or category updates", count))
}

func (a *App) Save(kind, name, publisher string, dark bool) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	active := a.active()
	title, file, extension := "Save theme definition", theme.SafeID(active.Name, "Theme")+".pkgdef", "pkgdef"
	switch kind {
	case "pkgdef":
	case "overwrite":
		title, extension = "Save VSIX", "vsix"
		file = theme.SafeID(active.Name, "CustomTheme") + ".vsix"
		if a.source.HasArchive() {
			title = "Save updated VSIX"
			file = strings.TrimSuffix(a.source.Name, filepath.Ext(a.source.Name)) + ".vsix"
		}
	case "new":
		name, publisher = strings.TrimSpace(name), strings.TrimSpace(publisher)
		if err := theme.ValidateName(name); err != nil {
			return "", err
		}
		if publisher == "" {
			publisher = "VS Theme Studio"
		}
		title, file, extension = "Save new VSIX", theme.SafeID(name, "CustomTheme")+".vsix", "vsix"
	default:
		return "", fmt.Errorf("unknown export format")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: title, DefaultFilename: file,
		Filters: []runtime.FileFilter{{DisplayName: strings.ToUpper(extension), Pattern: "*." + extension}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if filepath.Ext(path) == "" {
		path += "." + extension
	}
	switch kind {
	case "pkgdef":
		err = theme.SavePkgdef(path, a.source.Themes)
	case "overwrite":
		if a.source.HasArchive() {
			err = a.source.SaveArchive(path)
		} else {
			err = theme.SaveNew(path, active, active.Name, "VSThemeStudio", active.Fallback)
		}
	case "new":
		fallback := theme.LightFallback
		if dark {
			fallback = theme.DarkFallback
		}
		err = theme.SaveNew(path, active, name, publisher, fallback)
	}
	if err != nil {
		return "", err
	}
	return "Saved " + path, nil
}
