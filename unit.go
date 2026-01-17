package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	canvas "glyph-forge/canvas"
	"unsafe"
)

type Unit struct {
	PosX, PosY int
	Char canvas.Char
}

// https://dev.to/chigbeef_77/bool-int-but-stupid-in-go-3jb3
// "Please use [this] in production."
func Bint(b bool) int {
	return int(*(*byte)(unsafe.Pointer(&b)))
}

func (u *Unit) Move() {

	deltaX := Bint(rl.IsKeyPressed(rl.KeyD)) - Bint(rl.IsKeyPressed(rl.KeyA))
	deltaY := Bint(rl.IsKeyPressed(rl.KeyS)) - Bint(rl.IsKeyPressed(rl.KeyW))

	if deltaX != 0 {
		u.PosX = u.PosX + deltaX
	} else {
		u.PosY = u.PosY + deltaY
	}
}
