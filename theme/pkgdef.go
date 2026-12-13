package theme

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const themeRoot = "$RootKey$\\Themes\\"

func swapGUIDOrder(b []byte) {
	b[0], b[1], b[2], b[3] = b[3], b[2], b[1], b[0]
	b[4], b[5] = b[5], b[4]
	b[6], b[7] = b[7], b[6]
}

func decodeCategory(data []byte) (*Category, error) {
	if len(data) < 32 {
		return nil, fmt.Errorf("incomplete category header")
	}
	guid := slices.Clone(data[12:28])
	swapGUIDOrder(guid)
	category := &Category{GUID: fmt.Sprintf("%x-%x-%x-%x-%x", guid[:4], guid[4:6], guid[6:8], guid[8:10], guid[10:])}
	count := binary.LittleEndian.Uint32(data[28:32])
	data = data[32:]
	for range count {
		if len(data) < 4 {
			return nil, fmt.Errorf("incomplete token header")
		}
		size := int(binary.LittleEndian.Uint32(data[:4]))
		data = data[4:]
		if size > len(data) {
			return nil, fmt.Errorf("incomplete token name")
		}
		e := Entry{Name: strings.ToValidUTF8(string(data[:size]), "\uFFFD")}
		data = data[size:]
		for _, color := range []*string{&e.BG, &e.FG} {
			if len(data) == 0 {
				return nil, fmt.Errorf("missing color slot for %q", e.Name)
			}
			hasColor := data[0] == 1
			data = data[1:]
			if hasColor {
				if len(data) < 4 {
					return nil, fmt.Errorf("incomplete color for %q", e.Name)
				}
				*color, _ = NormalizeColor(hex.EncodeToString(data[:4]))
				data = data[4:]
			}
		}
		category.Entries = append(category.Entries, e)
	}
	return category, nil
}

func encodeCategory(c *Category) []byte {
	data := make([]byte, 32)
	binary.LittleEndian.PutUint32(data[4:8], 11)
	binary.LittleEndian.PutUint32(data[8:12], 1)
	guid, _ := hex.DecodeString(strings.ReplaceAll(c.GUID, "-", ""))
	if len(guid) == 16 {
		swapGUIDOrder(guid)
		copy(data[12:28], guid)
	}
	binary.LittleEndian.PutUint32(data[28:32], uint32(len(c.Entries)))
	for _, e := range c.Entries {
		data = binary.LittleEndian.AppendUint32(data, uint32(len(e.Name)))
		data = append(data, e.Name...)
		for _, color := range []string{e.BG, e.FG} {
			if color == "" {
				data = append(data, 0)
				continue
			}
			b, _ := hex.DecodeString(color[1:])
			data = append(data, 1)
			data = append(data, b...)
			if len(b) == 3 {
				data = append(data, 255)
			}
		}
	}
	binary.LittleEndian.PutUint32(data, uint32(len(data)))
	return data
}

func ParsePkgdef(content string) ([]*Theme, []string, error) {
	content = strings.TrimPrefix(content, "\uFEFF")
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\\\n", "")
	themes := make([]*Theme, 0)
	byGUID := make(map[string]*Theme)
	var repaired []string
	var current *Theme
	var category string
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = nil
			pos := strings.Index(strings.ToLower(line), strings.ToLower(themeRoot))
			if pos < 0 {
				continue
			}
			guid, cat, _ := strings.Cut(line[pos+len(themeRoot):len(line)-1], "\\")
			guid, category = strings.ToLower(strings.TrimSpace(guid)), strings.TrimSpace(cat)
			if !strings.HasPrefix(guid, "{") || !strings.HasSuffix(guid, "}") {
				continue
			}
			current = byGUID[guid]
			if current == nil {
				current = &Theme{guid, "Unnamed Theme", DarkFallback, make(map[string]*Category)}
				byGUID[guid] = current
				themes = append(themes, current)
			}
			continue
		}
		if current == nil {
			continue
		}
		if category == "" {
			key, value, _ := strings.Cut(line, "=")
			value = strings.TrimSpace(value)
			if len(value) < 2 || value[0] != '"' || value[len(value)-1] != '"' {
				continue
			}
			value = value[1 : len(value)-1]
			switch strings.ToLower(strings.TrimSpace(key)) {
			case "\"name\"", "@":
				current.Name = value
			case "\"fallbackid\"":
				current.Fallback = value
			}
			continue
		}
		pos := strings.Index(strings.ToLower(line), "hex:")
		if pos < 0 {
			continue
		}
		var data []byte
		for _, part := range strings.Split(line[pos+4:], ",") {
			if n, err := strconv.ParseUint(strings.TrimSpace(part), 16, 8); err == nil {
				data = append(data, byte(n))
			}
		}
		decoded, err := decodeCategory(data)
		if err != nil {
			return nil, nil, fmt.Errorf("%s / %s: %w", current.Name, category, err)
		}
		if label := repairGUID(category, decoded, false); label != "" && !slices.Contains(repaired, label) {
			repaired = append(repaired, label)
		}
		current.Categories[category] = decoded
	}
	if len(themes) == 0 {
		return nil, nil, fmt.Errorf("no themes found in .pkgdef")
	}
	migrated := 0
	for _, t := range themes {
		migrated += t.migrateLanguage()
		t.prepareChrome()
	}
	if migrated > 0 {
		repaired = append(repaired, fmt.Sprintf("%s (%d tokens)", Language, migrated))
	}
	return themes, repaired, nil
}

func SerializePkgdef(themes []*Theme) []byte {
	var out strings.Builder
	for _, original := range themes {
		t := original.Clone()
		t.migrateLanguage()
		t.migrateFluentShell()
		fallback := t.Fallback
		if fallback == "" {
			fallback = DarkFallback
		}
		fmt.Fprintf(&out, "[%s%s]\r\n@=\"%s\"\r\n\"Name\"=\"%s\"\r\n\"FallbackId\"=\"%s\"\r\n\r\n", themeRoot, t.GUID, t.Name, t.Name, fallback)
		for _, name := range slices.Sorted(maps.Keys(t.Categories)) {
			cat := t.Categories[name]
			if len(cat.Entries) == 0 {
				continue
			}
			fmt.Fprintf(&out, "[%s%s\\%s]\r\n\"Data\"=hex:", themeRoot, t.GUID, name)
			for i, b := range encodeCategory(cat) {
				if i > 0 {
					out.WriteByte(',')
				}
				fmt.Fprintf(&out, "%02x", b)
			}
			out.WriteString("\r\n\r\n")
		}
	}
	return []byte(out.String())
}
