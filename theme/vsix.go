package theme

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Source struct {
	Name    string
	Themes  []*Theme
	Repairs []string
	archive *zip.Reader
	pkgdef  *zip.File
}

func Load(path string) (*Source, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	source := &Source{Name: filepath.Base(path)}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".pkgdef":
	case ".vsix", ".zip":
		source.archive, err = zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			return nil, err
		}
		for _, file := range source.archive.File {
			if file.FileInfo().IsDir() || !strings.EqualFold(filepath.Ext(file.Name), ".pkgdef") {
				continue
			}
			source.pkgdef = file
			break
		}
		if source.pkgdef == nil {
			return nil, fmt.Errorf("no .pkgdef found in %s", source.Name)
		}
		raw, err = readZipEntry(source.pkgdef)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("open a .vsix, .zip or .pkgdef file")
	}
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("the .pkgdef is not valid UTF-8")
	}
	source.Themes, source.Repairs, err = ParsePkgdef(string(raw))
	if err != nil {
		return nil, err
	}
	return source, nil
}

func (s *Source) HasArchive() bool { return s.archive != nil }

func SavePkgdef(path string, themes []*Theme) error {
	return writeFile(path, func(w io.Writer) error {
		_, err := w.Write(SerializePkgdef(themes))
		return err
	})
}

func (s *Source) SaveArchive(path string) error {
	if !s.HasArchive() {
		return fmt.Errorf("open a VSIX archive first")
	}
	pkgdef := SerializePkgdef(s.Themes)
	if file, ok := s.themeOnlyManifest(); ok {
		manifest, err := readZipEntry(file)
		if err != nil {
			return err
		}
		return packageThemeVSIX(path, s.pkgdef.Name, pkgdef, manifest)
	}
	return writeZIP(path, func(w *zip.Writer) error {
		if err := w.SetComment(s.archive.Comment); err != nil {
			return err
		}
		for _, file := range s.archive.File {
			if file != s.pkgdef {
				if err := w.Copy(file); err != nil {
					return err
				}
				continue
			}
			header := file.FileHeader
			header.Method = zip.Deflate
			entry, err := w.CreateHeader(&header)
			if err != nil {
				return err
			}
			if _, err = entry.Write(pkgdef); err != nil {
				return err
			}
		}
		return nil
	})
}

func SafeID(s, fallback string) string {
	id := strings.Map(func(c rune) rune {
		if c <= unicode.MaxASCII && (unicode.IsLetter(c) || unicode.IsDigit(c)) {
			return c
		}
		return -1
	}, s)
	if id == "" {
		return fallback
	}
	return id
}

func SaveNew(path string, t *Theme, name, publisher, fallback string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if fallback != LightFallback {
		fallback = DarkFallback
	}
	clone := t.Clone()
	clone.Name, clone.GUID, clone.Fallback = name, "{"+uuid()+"}", fallback
	id := SafeID(name, "CustomTheme")
	extensionID := SafeID(publisher, "VSThemeStudio") + "." + id + "." + uuid()[:8]
	pkgdefName := id + ".pkgdef"
	var escapedName, escapedPublisher bytes.Buffer
	if err := xml.EscapeText(&escapedName, []byte(name)); err != nil {
		return err
	}
	if err := xml.EscapeText(&escapedPublisher, []byte(publisher)); err != nil {
		return err
	}
	manifest := strings.NewReplacer("{ext_id}", extensionID, "{publisher}", escapedPublisher.String(), "{display_name}", escapedName.String(), "{pkgdef_name}", pkgdefName, "{prerequisites}", editorPrerequisite).Replace(manifestTemplate)
	return packageThemeVSIX(path, pkgdefName, SerializePkgdef([]*Theme{clone}), []byte(manifest))
}

func readZipEntry(entry *zip.File) ([]byte, error) {
	file, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

func ValidateName(name string) error {
	if strings.TrimSpace(name) == "" || strings.ContainsAny(name, "\r\n\x00") {
		return fmt.Errorf("enter a theme name on one line")
	}
	return nil
}

func writeZIP(path string, write func(*zip.Writer) error) error {
	return writeFile(path, func(out io.Writer) error {
		archive := zip.NewWriter(out)
		if err := write(archive); err != nil {
			return err
		}
		return archive.Close()
	})
}

func writeFile(path string, write func(io.Writer) error) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".vs-theme-studio-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := write(file)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

const contentTypes = `<?xml version="1.0" encoding="utf-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="vsixmanifest" ContentType="text/xml" />
  <Default Extension="pkgdef" ContentType="text/plain" />
  <Default Extension="json" ContentType="application/json" />
</Types>`

const manifestTemplate = `<?xml version="1.0" encoding="utf-8"?>
<PackageManifest Version="2.0.0" xmlns="http://schemas.microsoft.com/developer/vsx-schema/2011">
  <Metadata>
    <Identity Id="{ext_id}" Version="1.0.0" Language="en-US" Publisher="{publisher}" />
    <DisplayName>{display_name}</DisplayName>
    <Description xml:space="preserve">Custom Visual Studio 2022 / 2026 color theme built with VS Theme Studio.</Description>
    <Tags>theme,color,dark</Tags>
  </Metadata>
  <Installation>
    <InstallationTarget Id="Microsoft.VisualStudio.Community" Version="[17.0,)"><ProductArchitecture>amd64</ProductArchitecture></InstallationTarget>
    <InstallationTarget Id="Microsoft.VisualStudio.Pro" Version="[17.0,)"><ProductArchitecture>amd64</ProductArchitecture></InstallationTarget>
    <InstallationTarget Id="Microsoft.VisualStudio.Enterprise" Version="[17.0,)"><ProductArchitecture>amd64</ProductArchitecture></InstallationTarget>
  </Installation>
  <Dependencies />
  {prerequisites}
  <Assets>
    <Asset Type="Microsoft.VisualStudio.VsPackage" Path="{pkgdef_name}" />
  </Assets>
</PackageManifest>`
