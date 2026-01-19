package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	canvas "glyph-forge/canvas"
	//"math"
)

const (
	ScreenWidth int32 = 1920
	ScreenHeight int32 = 1080
)



func main() {
	rl.InitWindow(ScreenWidth, ScreenHeight, "texture test")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)
	rl.ToggleFullscreen()
	
	White := canvas.FloatColor{ 1.0, 1.0, 1.0, 1.0 }
	Black := canvas.FloatColor{ 0.0, 0.0, 0.0, 1.0 }
	//Red   := canvas.FloatColor{ 1.0, 0.0, 0.0, 1.0 }
	Gold  := canvas.FloatColor{ 0.87, 0.46, 0.20, 1.0}
	//Green := canvas.FloatColor{ 0.0, 1.0, 0.0, 1.0 }
	//Blue  := canvas.FloatColor{ 0.0, 0.0, 1.0, 1.0 }

	tile := canvas.InitializeCanvas(80, 45, "assets/basic.vs", "assets/basic.fs", "assets/cp437_12x12.png", 12, 2);
	var guy Unit
	guy.PosX = 18
	guy.PosY = 24
	guy.Char = canvas.GenerateChar(119, Gold, Black, tile.Material)
	clipping := canvas.LoadXpClip("assets/snowvillage.xp", 1, tile.Material)

	tileMap := LoadXpMap("assets/snowvillage.xp", 2)

	for !rl.WindowShouldClose() {

		// any game logic?
		guy.MoveAndCollide(tileMap)

		// reset canvas
		canvas.ClearUv(tile.Uv, tile.Material, 0)
		canvas.ClearColor(tile.Fg, White)
		canvas.ClearColor(tile.Bg, Black)

		// draw map
		canvas.ClipToCanvas(clipping, tile, 0, 0)

		// draw char
		canvas.CharToCanvas(guy.Char, tile, guy.PosX, guy.PosY)
		tile.UpdateAttribute(canvas.AttribUv)
		tile.UpdateAttribute(canvas.AttribFg)
		tile.UpdateAttribute(canvas.AttribBg)

		rl.BeginDrawing()
			rl.ClearBackground(rl.SkyBlue)
			tile.Draw()
		rl.EndDrawing()
	}
}
