package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	//"fmt"
)

const (
	FontSize int32 = 12 // AxA pixels
	FontScale float32 = 2.0 // scaled by x
	XTile int32 = 80
	YTile int32 = 45
	CanvasWidth int32 = FontSize*XTile
	CanvasHeight int32 = FontSize*YTile
	ScreenWidth int32 = 1920
	ScreenHeight int32 = 1080
)

func GlyphFromImage(n int32, glyphSize int32, img *rl.Image) rl.Rectangle {
	var rect rl.Rectangle
	rect.X = float32(n*glyphSize % img.Width)
	rect.Y = float32(n/(img.Height/glyphSize)*glyphSize)
	rect.Width =  float32(glyphSize)
	rect.Height = float32(glyphSize)
	return rect
}

func DrawGlyphToImage(canvas, font *rl.Image, glyphNo, x, y int32, color rl.Color) {
	glyphRec := GlyphFromImage(glyphNo, FontSize, font)
	tileRec := rl.Rectangle{
		float32(x*FontSize),
		float32(y*FontSize),
		float32(FontSize),
		float32(FontSize),
	}
	rl.ImageDraw(canvas, font, glyphRec, tileRec, color)
}

func UpdateCanvas(tex rl.Texture2D, img *rl.Image) {
	buffer := rl.LoadImageColors(img)
	rl.UpdateTexture(tex, buffer)
	rl.UnloadImageColors(buffer)
}

func main() {
	rl.InitWindow(ScreenWidth, ScreenHeight, "texture test")
	defer rl.CloseWindow()

	// canvas is image displayed as texture
	var canvasImage *rl.Image = rl.GenImageColor(int(CanvasWidth), int(CanvasHeight), rl.Black)
	rl.ImageFormat(canvasImage, rl.UncompressedR8g8b8a8)
	canvasTexture := rl.LoadTextureFromImage(canvasImage)
	defer rl.UnloadImage(canvasImage)
	defer rl.UnloadTexture(canvasTexture)

	// load font
	fontImage := rl.LoadImage("cp437_12x12.png")
	defer rl.UnloadImage(fontImage)

	rl.SetTargetFPS(60)
	rl.ToggleFullscreen()

	var randomGlyph int32
	var randomX int32
	var randomY int32
	var randomColor rl.Color

	for !rl.WindowShouldClose() {

		if rl.GetFrameTime() < 0.5 {
			randomGlyph = rl.GetRandomValue(1, 255)
			randomY = rl.GetRandomValue(0, YTile-1)
			randomX = rl.GetRandomValue(0, XTile-1)
			randomColor = rl.Color{
				uint8(rl.GetRandomValue(0, 255)),
				uint8(rl.GetRandomValue(0, 255)),
				uint8(rl.GetRandomValue(0, 255)),
				254,
			}

			DrawGlyphToImage(canvasImage, fontImage, randomGlyph, randomX, randomY, randomColor)

			UpdateCanvas(canvasTexture, canvasImage)
		}
		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)
		rl.DrawTextureEx(canvasTexture, rl.Vector2Zero(), 0.0, FontScale, rl.White)

		rl.EndDrawing()
	}
}
