package main

import (
	"unsafe"
)

func CoordToIndex(x, y, width, height int) int {
	if x < 0 || x >= width || y < 0 || y >= height {
		return -1	
	}
	return x + y*width
}

// https://dev.to/chigbeef_77/bool-int-but-stupid-in-go-3jb3
// "Please use [this] in production."
func Bint(b bool) int {
	return int(*(*byte)(unsafe.Pointer(&b)))
}
