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
)

const (
	TileEmpty = iota
	TildSolid
)

type Map struct {
	Width, Height int
	Tile []int
}

