//go:build recomp && cgo

package main

import "C"

import "pinballdreams/internal/install"

//export pd_import_new
func pd_import_new(source, destination *C.char) *C.char {
	src, dst := C.GoString(source), C.GoString(destination)
	if err := install.EnsureImport(src, dst); err != nil {
		return C.CString(err.Error())
	}
	return nil
}

//export pd_dos_source
func pd_dos_source(dir *C.char) C.int {
	return C.int(install.SourceID(C.GoString(dir)))
}

//export pd_game_ready
func pd_game_ready(dir *C.char) C.int {
	if install.Imported(C.GoString(dir)) {
		return 1
	}
	return 0
}
