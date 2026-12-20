//go:build linux || darwin || android

package dynlib

import "github.com/ebitengine/purego"

func Open(name string) (uintptr, error) {
	return purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

func Lookup(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}

func Close(handle uintptr) error {
	return purego.Dlclose(handle)
}
