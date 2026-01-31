package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"unsafe"
)

const (
	TileEmpty = iota
	TildSolid
)

type TileMap struct {
	Width, Height int
	Tile []int
}

type Unit struct {
	PosX, PosY int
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

// i don't think this is required?
//func LoadXpTileMap(xpName string, layer int) (newMap TileMap) {
//
//	xpData, err := rex.ImportLayer(xpName, layer)
//	if err != nil {
//		return
//	}
//
//	newMap.Width = xpData.Width
//	newMap.Height = xpData.Height
//	newMap.Tile = make([]int, newMap.Width*newMap.Height)
//
//	for i := 0; i < newMap.Width*newMap.Height; i++ {
//		newMap.Tile[i] = int(xpData.Cells[i].Glyph)
//	}
//	return
//}

// TODO this function will not work because
// map type no longer a thing
//func (u *Unit) MoveAndCollide(m Map) {
//
//	var newPosX, newPosY int
//
//	deltaX := Bint(rl.IsKeyPressed(rl.KeyD)) - Bint(rl.IsKeyPressed(rl.KeyA))
//	deltaY := Bint(rl.IsKeyPressed(rl.KeyS)) - Bint(rl.IsKeyPressed(rl.KeyW))
//	if deltaX | deltaY == 0 {
//		return
//	}
//
//	// logic to prevent movement in more than one direction
//	if deltaX != 0 {
//		deltaY = 0
//	}
//
//	newPosY = u.PosY + deltaY
//	newPosX = u.PosX + deltaX
//
//	index := canvas.CoordToIndex(newPosX, newPosY, m.Width, m.Height)
//	if index == -1 {
//		return
//	}
//
//	if m.Tile[index] != 0 {
//		return
//	}
//
//	u.PosX = newPosX
//	u.PosY = newPosY
//	return
//}

