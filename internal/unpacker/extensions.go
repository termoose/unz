package unpacker

import (
	"path/filepath"
	"strings"
)

type Extension int
type Extensions []Extension

const (
	ExtensionUnknown Extension = iota
	ExtensionTar
	ExtensionGunzip
	ExtensionBzip2
	ExtensionXZ
)

func (e Extensions) Is(exts ...Extension) bool {
	for i, ext := range exts {
		if e[i] != ext {
			return false
		}
	}

	return true
}

func getExtensionPart(filename string) string {
	s := strings.Split(filename, ".")
	return strings.Join(s[1:], ".")
}

func getAllExtensions(filename string) Extensions {
	var result Extensions

	for {
		fileType, ext := getFileType(filename)
		if ext == "" {
			break
		}

		result = append(Extensions{fileType}, result...)
		filename = strings.TrimSuffix(filename, ext)
	}

	return result
}

func getFileType(filename string) (Extension, string) {
	extension := filepath.Ext(filename)
	if len(extension) > 1 {
		return toExtension(extension[1:]), extension
	}

	return ExtensionUnknown, extension
}

func toExtension(extension string) Extension {
	switch extension {
	case "tar":
		return ExtensionTar
	case "gzip":
	case "gz":
		return ExtensionGunzip
	case "bz2":
		return ExtensionBzip2
	case "xz":
		return ExtensionXZ
	default:
		return ExtensionUnknown
	}

	return ExtensionUnknown
}
