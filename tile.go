package main

import (
	//rl "github.com/gen2brain/raylib-go/raylib"
)

type Map struct {
	Width int32
	Height int32
	Glyph []int32
	// Color []rl.Color
}

type Unit struct {
	PosX int
	PosY int
	Glyph int32
}
