package main

// some notes about this section of code:
// this is going to be the basis for interaction with the world yeah?
// its not a canvas. doesn't store visual data. although, technically,
// it could be referenced to create visual data. (this could be a separate format)
// in this regard, you may see me load an XP to this function before canvas.

import (
	//rl "github.com/gen2brain/raylib-go/raylib"
	//canvas "glyph-forge/canvas"
	//"unsafe"
	rex "glyph-forge/reximage"
)

const (
	TileEmpty = iota
	TildSolid
)

type Map struct {
	Width, Height int
	Tile []int
}

func LoadXpMap(xpName string, layer int) (newMap Map) {

	xpData, err := rex.ImportLayer(xpName, layer)
	if err != nil {
		return
	}

	newMap.Width = xpData.Width
	newMap.Height = xpData.Height
	newMap.Tile = make([]int, newMap.Width*newMap.Height)

	for i := 0; i < newMap.Width*newMap.Height; i++ {
		newMap.Tile[i] = int(xpData.Cells[i].Glyph)
	}
	return
}
