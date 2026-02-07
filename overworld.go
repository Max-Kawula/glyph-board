// TODO remove raylib dependency!!! input should be passed from game state?
package main

import (
	//"unsafe"
)

const (
	TileEmpty = iota
	TileSolid
)

const (
	UnitPlayer = iota
	UnitNpc
	UnitNull
)

type TileMap struct {
	Width, Height int
	Tile []int
}

type Unit struct {
	Glyph int
	Fg, Bg [4]uint8
	PosX, PosY int
}

func (u *Unit) MoveAndCollide(movX, movY int, tMap *TileMap) {
	var newPosX, newPosY int

	newPosX = u.PosX + movX
	newPosY = u.PosY + movY

	index := CoordToIndex(newPosX, newPosY, tMap.Width, tMap.Height)
	if index == -1 {
		return
	}

	//if tMap.Tile[index] != 0 || tMap.Tile[index] != int(` `) {
	if tMap.Tile[index] == 249 {
		return
	}

	u.PosX = newPosX
	u.PosY = newPosY
	return
}

func (u *Unit) NpcMeander(seed int, tMap *TileMap) {
	if seed >= 16 {
		return
	}
	dir := seed % 4
	var dX, dY int
	switch dir {
	case 0:
		dX = 1
	case 1:
		dX = -1
	case 2:
		dY = 1
	case 3:
		dY = -1
	}
	u.MoveAndCollide(dX, dY, tMap)
	return
}




// TODO this function will not work because
// map type no longer a thing
//func (u *Unit) MoveAndCollide(m Map) {
//
//}

