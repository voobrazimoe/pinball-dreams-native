//go:build recomp && cgo

package main

import "C"

import "pinballdreams/internal/install"

//export pd_import_new
func pd_import_new(source, destination *C.char) *C.char {
	if err := install.ImportNew(C.GoString(source), C.GoString(destination)); err != nil {
		return C.CString(err.Error())
	}
	return nil
}
