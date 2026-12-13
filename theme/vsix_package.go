package theme

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

const (
	coreEditor         = "Microsoft.VisualStudio.Component.CoreEditor"
	targetSDK          = "17.0"
	editorPrerequisite = `<Prerequisites><Prerequisite Id="Microsoft.VisualStudio.Component.CoreEditor" Version="[17.0,)" DisplayName="Visual Studio core editor" /></Prerequisites>`
)

type vsixManifest struct {
	Metadata struct {
		Identity struct {
			ID       string `xml:"Id,attr"`
			Version  string `xml:"Version,attr"`
			Language string `xml:"Language,attr"`
		}
		DisplayName string
		Description string
	}
	Prerequisites *struct {
		Items []struct {
			ID      string `xml:"Id,attr"`
			Version string `xml:"Version,attr"`
		} `xml:"Prerequisite"`
	}
}

// Keep discriminators and manifest headers first, as emitted by VsixUtil.
// The Visual Studio SDK rejects catalogs with these keys out of order.
type setupPackage struct {
	ID           string            `json:"id"`
	Version      string            `json:"version"`
	Type         string            `json:"type"`
	SDK          string            `json:"sdk"`
	Payloads     []vsixPayload     `json:"payloads,omitempty"`
	VSIXID       string            `json:"vsixId"`
	ExtensionDir string            `json:"extensionDir"`
	Files        []vsixFile        `json:"files,omitempty"`
	InstallSizes map[string]int    `json:"installSizes"`
	Dependencies map[string]string `json:"dependencies,omitempty"`
}

type vsixPayload struct {
	FileName string `json:"fileName"`
	Size     int    `json:"size"`
}

type vsixFile struct {
	FileName string  `json:"fileName"`
	SHA256   *string `json:"sha256"`
}

type vsixCatalog struct {
	ManifestVersion string `json:"manifestVersion"`
	Info            struct {
		ID           string `json:"id"`
		ManifestType string `json:"manifestType"`
	} `json:"info"`
	Packages []any `json:"packages"`
}

type vsixComponent struct {
	ID                 string            `json:"id"`
	Version            string            `json:"version"`
	Type               string            `json:"type"`
	Extension          bool              `json:"extension"`
	Dependencies       map[string]string `json:"dependencies"`
	LocalizedResources []vsixResource    `json:"localizedResources"`
}

type vsixResource struct {
	Language    string `json:"language"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// packageThemeVSIX emits the setup manifest and catalog used by VSIX v3.
// A fixed-size ZIP representation of the catalog lets its payload size settle
// after writing the package with the measured size.
func packageThemeVSIX(path, pkgdefName string, pkgdef, manifest []byte) error {
	var info vsixManifest
	if err := xml.Unmarshal(manifest, &info); err != nil {
		return fmt.Errorf("read VSIX manifest: %w", err)
	}
	id, version := info.Metadata.Identity.ID, info.Metadata.Identity.Version
	if id == "" || version == "" {
		return fmt.Errorf("VSIX manifest is missing its identity or version")
	}
	if info.Prerequisites == nil {
		closingTag := []byte("</PackageManifest>")
		if !bytes.Contains(manifest, closingTag) {
			return fmt.Errorf("VSIX manifest is missing </PackageManifest>")
		}
		manifest = bytes.Replace(manifest, closingTag, []byte(editorPrerequisite+"\n</PackageManifest>"), 1)
	}
	dependencies := map[string]string{coreEditor: targetSDK}
	if info.Prerequisites != nil {
		for _, prerequisite := range info.Prerequisites.Items {
			value := prerequisite.Version
			if strings.HasPrefix(value, "[") && strings.HasSuffix(value, ",)") {
				value = strings.TrimSuffix(strings.TrimPrefix(value, "["), ",)")
			}
			dependencies[prerequisite.ID] = value
		}
	}

	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(id)))
	extensionDir := `[installdir]\Common7\IDE\Extensions\` + digest[:8] + "." + digest[8:11]
	installSizes := map[string]int{"targetDrive": len(pkgdef) + len(manifest)}
	bundle := setupPackage{
		ID: id, Version: version, Type: "Vsix", SDK: targetSDK, VSIXID: id,
		ExtensionDir: extensionDir, InstallSizes: installSizes,
	}
	setupManifest := bundle
	setupManifest.Files = []vsixFile{{FileName: "/extension.vsixmanifest"}, {FileName: "/" + pkgdefName}}
	setupManifest.Dependencies = dependencies

	componentDependencies := map[string]string{id: version}
	for name, versionRange := range dependencies {
		componentDependencies[name] = versionRange
	}
	component := vsixComponent{
		ID: "Component." + id, Version: version, Type: "Component", Extension: true,
		Dependencies: componentDependencies,
		LocalizedResources: []vsixResource{{
			Language: info.Metadata.Identity.Language, Title: info.Metadata.DisplayName,
			Description: info.Metadata.Description,
		}},
	}
	catalog := vsixCatalog{ManifestVersion: "1.1"}
	catalog.Info.ID = id + ",version=" + version + ",sdk=" + targetSDK
	catalog.Info.ManifestType = "Extension"
	setup, err := json.Marshal(setupManifest)
	if err != nil {
		return err
	}
	var out bytes.Buffer
	size := 0
	for {
		bundle.Payloads = []vsixPayload{{FileName: filepath.Base(path), Size: size}}
		catalog.Packages = []any{component, bundle}
		catalogJSON, err := json.Marshal(catalog)
		if err != nil {
			return err
		}
		out.Reset()
		w := zip.NewWriter(&out)
		for _, part := range []struct {
			name   string
			data   []byte
			method uint16
		}{
			{"extension.vsixmanifest", manifest, zip.Deflate},
			{pkgdefName, pkgdef, zip.Deflate},
			{"[Content_Types].xml", []byte(contentTypes), zip.Deflate},
			{"manifest.json", setup, zip.Deflate},
			{"catalog.json", catalogJSON, zip.Store},
		} {
			partWriter, err := w.CreateHeader(&zip.FileHeader{Name: part.name, Method: part.method})
			if err != nil {
				return err
			}
			if _, err := partWriter.Write(part.data); err != nil {
				return err
			}
		}
		if err := w.Close(); err != nil {
			return err
		}
		if out.Len() == size {
			break
		}
		size = out.Len()
	}
	return writeFile(path, func(w io.Writer) error {
		_, err := out.WriteTo(w)
		return err
	})
}

// A simple theme archive can be rebuilt with new setup metadata while keeping
// its identity. Archives that carry other assets stay on the copy-through path.
func (s *Source) themeOnlyManifest() (*zip.File, bool) {
	var manifest *zip.File
	for _, file := range s.archive.File {
		if file == s.pkgdef {
			continue
		}
		switch file.Name {
		case "extension.vsixmanifest":
			manifest = file
		case "[Content_Types].xml", "manifest.json", "catalog.json":
		default:
			return nil, false
		}
	}
	return manifest, manifest != nil
}
