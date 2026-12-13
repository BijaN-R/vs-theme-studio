package theme

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPkgdefRoundTrip(t *testing.T) {
	first := Default()
	second := Default()
	second.Name = "Second theme"
	second.Entry(CPP, "Comment").FG = "#AB12CD40"
	second.Entry("Environment", "IconGeneralFill").BG = ""
	second.Entry("Environment", "IconGeneralFill").FG = "#101010"
	second.FixDarkUI()
	data := SerializePkgdef([]*Theme{first, second})
	// Split a hex blob across lines, as the Visual Studio export can do.
	content := strings.Replace(string(data), "hex:", "hex:\\\r\n  ", 1)
	got, _, err := ParsePkgdef(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].GUID != first.GUID || got[1].Name != second.Name {
		t.Fatalf("theme order or metadata changed: %v", got)
	}
	if e := got[1].Find(CPP, "Comment"); e == nil || e.FG != "#AB12CD40" {
		t.Fatalf("alpha was lost: %+v", e)
	}
	if e := got[1].Find(Language, "Comment"); e == nil || e.FG != "#6A7B8C" {
		t.Fatalf("existing Language Service color was replaced: %+v", e)
	}
	if e := got[1].Find("Environment", "IconGeneralFill"); e == nil || e.BG != "#999999" || e.FG != "" {
		t.Fatalf("dark icon repair was lost: %+v", e)
	}
	if !bytes.Equal(data, SerializePkgdef(got)) {
		t.Fatal("pkgdef changed after a round trip")
	}
}

func TestVSIXExports(t *testing.T) {
	dir := t.TempDir()
	original := Default()
	initial := filepath.Join(dir, "initial.vsix")
	if err := SaveNew(initial, original, "A & B", "O'Brien", LightFallback); err != nil {
		t.Fatal(err)
	}
	source, err := Load(initial)
	if err != nil {
		t.Fatal(err)
	}
	theme := source.Themes[0]
	if theme.Name != "A & B" || theme.GUID == original.GUID || theme.Fallback != LightFallback {
		t.Fatalf("unexpected new theme metadata: %+v", theme)
	}
	theme.Name = "Updated theme"
	if err = source.SaveArchive(initial); err != nil {
		t.Fatal(err)
	}
	saved, err := Load(initial)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Themes[0].Name != "Updated theme" || saved.Themes[0].GUID != theme.GUID {
		t.Fatal("updated metadata was not saved")
	}
	readManifest := func(archive *zip.Reader) []byte {
		file, err := archive.Open("extension.vsixmanifest")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	before, after := readManifest(source.archive), readManifest(saved.archive)
	if !bytes.Equal(before, after) || !bytes.Contains(after, []byte("A &amp; B")) {
		t.Fatal("archive overwrite changed the extension manifest or XML escaping")
	}
	path := filepath.Join(dir, "export.pkgdef")
	if err = SavePkgdef(path, saved.Themes); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if _, err = Load(path); err != nil {
		t.Fatal(err)
	}
}
