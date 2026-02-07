package main

//#include "rlgl.h"
import "C"
import (
	rl "github.com/gen2brain/raylib-go/raylib"
	//"math"
	"log"
	cnvs "glyph-forge/canvas"
	"fmt"
)

const (
	ScreenWidth int32 = 1920
	ScreenHeight int32 = 1080
)

func main() {
	rl.InitWindow(ScreenWidth, ScreenHeight, "texture test")

	rl.SetTargetFPS(60)
	rl.ToggleFullscreen()
	
	var err error
	// this exists in here because brush presets do not precompute
	// the glyphtables. TODO FIXME later
	cnvs.BrushPreset[0].Initialize()
	err = cnvs.BrushPreset[0].Validate(true)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(cnvs.BrushPreset[0].Table)

	gameState, err := GameInitialize(80, 45, 0)

	// load xp file as basis for world
	tiles, err := ImportXp("assets/snow_entrance.xp")
	if err != nil {
		log.Fatal(err)
	}
	// create render object
	gameState.Background.Brsh = &cnvs.BrushPreset[0]
	gameState.Background.Width = tiles[0].Width
	gameState.Background.Height = tiles[0].Height
	gameState.Background.CellCount = tiles[0].Width*tiles[0].Height
	gameState.Background.Initialize()
	err = gameState.Background.Validate(true)
	if err != nil {
		log.Fatal(err)
	}
	gameState.Background.EncodeUvData(tiles[0].Glyph)
	gameState.Background.EncodeColorData(tiles[0].Color)

	// create world shit
	gameState.WorldMap.Width = tiles[1].Width
	gameState.WorldMap.Height = tiles[1].Height
	gameState.WorldMap.Tile = tiles[1].Glyph
	//gameState.WorldMap.Tile = make([]int, tiles[1].Width*tiles[1].Height)
	//copy(tiles[1].Glyph, gameState.WorldMap.Tile)

	// place player
	gameState.Units[UnitPlayer].Glyph = 119
	gameState.Units[UnitPlayer].Fg = [4]uint8{205, 50, 0, 255}
	gameState.Units[UnitPlayer].Bg = [4]uint8{0,0,0,255}
	gameState.Units[UnitPlayer].PosX = 30
	gameState.Units[UnitPlayer].PosY = 30

	// add random
	gameState.Units[1].Glyph = 117
	gameState.Units[1].Fg = [4]uint8{0, 150, 205, 255}
	gameState.Units[1].Bg = [4]uint8{0,0,0,255}
	gameState.Units[1].PosX = 20
	gameState.Units[1].PosY = 40

	// gameplay loop
	for !rl.WindowShouldClose() {
		GameStateSelect(&gameState)
	}
}
