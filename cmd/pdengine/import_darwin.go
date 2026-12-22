//go:build recomp && cgo

package main

import "C"

import "pinballdreams/internal/install"

// pd_import imports chosen below root. It returns an error message, or NULL
// and the import's folder in imported; the caller frees both.
//
//export pd_import
func pd_import(chosen, root *C.char, imported **C.char) *C.char {
	dir, err := install.ImportChosen(C.GoString(chosen), C.GoString(root))
	if err != nil {
		return C.CString(err.Error())
	}
	*imported = C.CString(dir)
	return nil
}

//export pd_game_ready
func pd_game_ready(dir *C.char) C.int {
	if install.Imported(C.GoString(dir)) {
		return 1
	}
	return 0
}
