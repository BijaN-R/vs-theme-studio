package theme

import (
	"archive/zip"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThemeVSIXSetupMetadata(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Theme.vsix")
	sourceTheme := Default()
	if err := SaveNew(path, sourceTheme, "Grape & Plum", "Studio", DarkFallback); err != nil {
		t.Fatal(err)
	}
	check := func(path string) string {
		t.Helper()
		archive, err := zip.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		defer archive.Close()
		read := func(name string) []byte {
			t.Helper()
			for _, file := range archive.File {
				if file.Name == name {
					data, err := readZipEntry(file)
					if err != nil {
						t.Fatal(err)
					}
					return data
				}
			}
			t.Fatalf("missing VSIX part %s", name)
			return nil
		}

		manifestXML := read("extension.vsixmanifest")
		var manifest vsixManifest
		if err := xml.Unmarshal(manifestXML, &manifest); err != nil {
			t.Fatal(err)
		}
		if manifest.Prerequisites == nil || len(manifest.Prerequisites.Items) != 1 ||
			manifest.Prerequisites.Items[0].ID != coreEditor ||
			manifest.Prerequisites.Items[0].Version != "[17.0,)" {
			t.Fatalf("missing open-ended CoreEditor prerequisite: %s", manifestXML)
		}
		if !strings.Contains(string(read("[Content_Types].xml")), `Extension="json" ContentType="application/json"`) {
			t.Fatal("package did not declare the JSON content type")
		}
		var setup struct {
			ID           string
			SDK          string
			Files        []struct{ FileName string }
			Dependencies map[string]string
		}
		if err := json.Unmarshal(read("manifest.json"), &setup); err != nil {
			t.Fatal(err)
		}
		if setup.ID != manifest.Metadata.Identity.ID || setup.SDK != "17.0" || setup.Dependencies[coreEditor] != "17.0" ||
			len(setup.Files) != 2 || setup.Files[1].FileName != "/GrapePlum.pkgdef" {
			t.Fatalf("invalid setup metadata: %+v", setup)
		}

		var catalog struct {
			ManifestVersion string
			Packages        []struct {
				ID       string
				Type     string
				Payloads []struct {
					FileName string
					Size     int64
				}
			}
		}
		if err := json.Unmarshal(read("catalog.json"), &catalog); err != nil {
			t.Fatal(err)
		}
		stat, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if catalog.ManifestVersion != "1.1" || len(catalog.Packages) != 2 || catalog.Packages[1].ID != setup.ID ||
			catalog.Packages[1].Type != "Vsix" || len(catalog.Packages[1].Payloads) != 1 ||
			catalog.Packages[1].Payloads[0].FileName != filepath.Base(path) ||
			catalog.Packages[1].Payloads[0].Size != stat.Size() {
			t.Fatalf("invalid catalog metadata: %+v", catalog)
		}
		return setup.ID
	}
	id := check(path)

	source, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(dir, "Legacy.vsix")
	err = writeZIP(legacy, func(w *zip.Writer) error {
		for _, file := range source.archive.File {
			switch file.Name {
			case "manifest.json", "catalog.json":
				continue
			case "extension.vsixmanifest":
				data, err := readZipEntry(file)
				if err != nil {
					return err
				}
				part, err := w.Create(file.Name)
				if err != nil {
					return err
				}
				if _, err := part.Write([]byte(strings.Replace(string(data), editorPrerequisite, "", 1))); err != nil {
					return err
				}
			default:
				if err := w.Copy(file); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	source, err = Load(legacy)
	if err != nil {
		t.Fatal(err)
	}
	repacked := filepath.Join(dir, "Updated.vsix")
	if err := source.SaveArchive(repacked); err != nil {
		t.Fatal(err)
	}
	if updatedID := check(repacked); updatedID != id {
		t.Fatalf("repacking changed the extension identity from %s to %s", id, updatedID)
	}
}
