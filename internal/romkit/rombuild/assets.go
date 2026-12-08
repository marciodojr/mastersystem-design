package rombuild

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
)

var identifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

func generateAssets(root string, assets []asset) ([]byte, []byte, error) {
	var header, source bytes.Buffer
	header.WriteString("#ifndef SMS_KIT_ASSETS_H\n#define SMS_KIT_ASSETS_H\n")
	source.WriteString("#include \"sms_assets.h\"\n")
	seen := make(map[string]bool)
	totalSize := 0
	for _, export := range assets {
		if !identifier.MatchString(export.Name) || seen[export.Name] {
			return nil, nil, fmt.Errorf("invalid or duplicate asset name %q", export.Name)
		}
		seen[export.Name] = true
		path, err := projectFile(root, export.Path)
		if err != nil {
			return nil, nil, err
		}
		data, err := readAsset(path, headerOffset-totalSize)
		if err != nil {
			return nil, nil, err
		}
		if err := validateAsset(export.Type, data); err != nil {
			return nil, nil, fmt.Errorf("asset %q: %w", export.Name, err)
		}
		totalSize += len(data)
		declaration := fmt.Sprintf("const unsigned char %s[%d]", export.Name, len(data))
		fmt.Fprintf(&header, "extern %s;\n", declaration)
		fmt.Fprintf(&source, "%s = {", declaration)
		for index, value := range data {
			if index%16 == 0 {
				source.WriteString("\n    ")
			}
			fmt.Fprintf(&source, "0x%02x, ", value)
		}
		source.WriteString("\n};\n")
	}
	header.WriteString("#endif\n")
	return header.Bytes(), source.Bytes(), nil
}

func readAsset(path string, remaining int) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(remaining)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > remaining {
		return nil, fmt.Errorf("asset %q exceeds remaining cartridge capacity", path)
	}
	return data, nil
}

func validateAsset(kind string, data []byte) error {
	switch kind {
	case "tiles":
		if len(data) > 0 && len(data)%32 == 0 {
			return nil
		}
		return fmt.Errorf("tiles must contain whole, nonempty 32-byte patterns")
	case "palette":
		if len(data) == 16 {
			for _, color := range data {
				if color > 0x3f {
					return fmt.Errorf("palette color %#02x exceeds six bits", color)
				}
			}
			return nil
		}
		return fmt.Errorf("palette must have exactly 16 colors")
	case "psg":
		for len(data) > 0 {
			if data[0] == 0 {
				if len(data) == 1 {
					return nil
				}
				return fmt.Errorf("extra data after PSG terminator")
			}
			if len(data) < 2 || int(data[1])+2 > len(data) {
				return fmt.Errorf("truncated PSG record")
			}
			data = data[int(data[1])+2:]
		}
		return fmt.Errorf("missing PSG terminator")
	default:
		return fmt.Errorf("unsupported asset type %q", kind)
	}
}
