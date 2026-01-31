package main

//#include "rlgl.h"
import "C"
import (
	rl "github.com/gen2brain/raylib-go/raylib"
	//"math"
	"log"
	cnvs "glyph-forge/canvas"
)

const (
	ScreenWidth int32 = 1920
	ScreenHeight int32 = 1080
	// i moved these constants to raylib-canvas
	//DefaultFont string = "assets/cp437_12x12.png"
	//DefaultVs string = "assets/basic.vs"
	//DefaultFs string = "assets/basic.fs"
)

// lets go over my made up scenario. let's say im planning on loading the level.

func main() {
	rl.InitWindow(ScreenWidth, ScreenHeight, "texture test")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)
	rl.ToggleFullscreen()
	
	var err error
	var brush cnvs.Brush
	brush.FontW = 12
	brush.FontH = 12
	brush.ImgW = 192
	brush.ImgH = 192
	brush.Row = 16
	brush.Col = 16
	brush.ImagePath = "assets/cp437_12x12.png"
	brush.Initialize()
	err = brush.Validate(true)
	if err != nil {
		log.Fatal(err)
	}

	var glyphMesh GlyphMesh
	glyphMesh.Cnvs.Width = 80
	glyphMesh.Cnvs.Height = 45
	glyphMesh.Cnvs.CellCount = 80*45
	glyphMesh.Cnvs.Brsh = &brush
	glyphMesh.Cnvs.Initialize()
	err = glyphMesh.Cnvs.Validate(true)
	err = glyphMesh.UploadCanvas(2)
	if err != nil {
		log.Fatal(err)
	}

	var worldMap cnvs.Canvas
	worldMap.Brsh = glyphMesh.Cnvs.Brsh
	worldMap.Width = 60
	worldMap.Height = 60
	worldMap.CellCount = 60*60
	worldMap.Initialize()
	err = worldMap.Validate(true)
	if err != nil {
		log.Fatal(err)
	}

	// XpToTileData is not reading shit, at least not right!
	tiles, err := ImportXp("assets/snow_entrance.xp")
	if err != nil {
		log.Fatal(err)
	}
	worldMap.EncodeUvData(tiles[0].Glyph)
	worldMap.EncodeColorData(tiles[0].Color)
	cnvs.CanvasCopy(worldMap, glyphMesh.Cnvs, 0, 0)
	glyphMesh.UpdateAttribute(AttribUv)
	glyphMesh.UpdateAttribute(AttribFg)
	glyphMesh.UpdateAttribute(AttribBg)

	for !rl.WindowShouldClose() {

		//table.Cnvs.ClearUv(0)
		//table.Cnvs.ClearColor([4]uint8{255,255,255,255}, 0)
		//table.Cnvs.ClearColor([4]uint8{  0,  0,  0,255}, 1)

		//table.UpdateAttribute(AttribUv)
		//table.UpdateAttribute(AttribFg)
		//table.UpdateAttribute(AttribBg)

		rl.BeginDrawing()
			rl.ClearBackground(rl.SkyBlue)
			DrawGlyphMesh(glyphMesh)
		rl.EndDrawing()
	}
	glyphMesh.Unload()
}
