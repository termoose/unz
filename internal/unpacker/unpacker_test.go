package unpacker

import "testing"

func TestGunzipExtensionParser(t *testing.T) {
	filename := "file.tar.gz"
	fileType, _ := getFileType(filename)

	if fileType != ExtensionGunzip {
		t.Errorf("expected Gunzip extension on %s", filename)
	}
}

func TestUnknownExtensionParser(t *testing.T) {
	filename := "file_no_extension"
	fileType, _ := getFileType(filename)

	if fileType != ExtensionUnknown {
		t.Errorf("expected unknown extension on %s", filename)
	}
}

func TestAllExtensions(t *testing.T) {
	filename := "file.tar.gz.xz"
	allExt := getAllExtensions(filename)

	if allExt[0] != ExtensionTar {
		t.Errorf("last extension not tar it's %+v", allExt)
	}

	if allExt[1] != ExtensionGunzip {
		t.Errorf("last extension not tar it's %+v", allExt)
	}

	if allExt[2] != ExtensionXZ {
		t.Errorf("last extension not tar it's %+v", allExt)
	}
}

func TestIsExtension(t *testing.T) {
	filename := "file.tar.gz.xz"
	allExt := getAllExtensions(filename)

	if !allExt.Is(ExtensionTar, ExtensionGunzip, ExtensionXZ) {
		t.Errorf("filename extension does not match!")
	}
}
