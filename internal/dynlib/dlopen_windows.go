//go:build windows

package dynlib

import "syscall"

func Open(name string) (uintptr, error) {
	h, err := syscall.LoadLibrary(name)
	return uintptr(h), err
}

func Lookup(handle uintptr, name string) (uintptr, error) {
	return syscall.GetProcAddress(syscall.Handle(handle), name)
}

func Close(handle uintptr) error {
	return syscall.FreeLibrary(syscall.Handle(handle))
}
