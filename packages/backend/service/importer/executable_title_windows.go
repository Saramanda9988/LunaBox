package importer

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Read VERSIONINFO without launching the executable. Missing or malformed
// resources are common, so leave the folder name intact on failure.
func ExecutableInfo(path string) (string, string, string) {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 || size > 1<<20 {
		return "", "", ""
	}
	data := make([]byte, size)
	block := unsafe.Pointer(&data[0])
	if windows.GetFileVersionInfo(path, 0, size, block) != nil {
		return "", "", ""
	}
	var translations *uint16
	var length uint32
	if windows.VerQueryValue(block, "\\VarFileInfo\\Translation", unsafe.Pointer(&translations), &length) != nil || translations == nil || length > size {
		return "", "", ""
	}
	// Translation length is in bytes, string lengths are in UTF-16 code units.
	pairs := unsafe.Slice(translations, length/2)
	for len(pairs) >= 2 {
		prefix := fmt.Sprintf("\\StringFileInfo\\%04x%04x\\", pairs[0], pairs[1])
		read := func(key string) string {
			var value *uint16
			var units uint32
			if windows.VerQueryValue(block, prefix+key, unsafe.Pointer(&value), &units) != nil || value == nil || units > size/2 {
				return ""
			}
			return windows.UTF16ToString(unsafe.Slice(value, units))
		}
		product, desc := read("ProductName"), read("FileDescription")
		if product != "" || desc != "" {
			return product, desc, read("CompanyName")
		}
		pairs = pairs[2:]
	}
	return "", "", ""
}
