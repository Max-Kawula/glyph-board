package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	FontSize int32 = 12 // AxA pixels
	FontScale float32 = 2.0 // scaled by x
	ScreenWidth int32 = 1920
	ScreenHeight int32 = 1080
)

func main() {
	rl.InitWindow(ScreenWidth, ScreenHeight, "texture test")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)
	rl.ToggleFullscreen()

	// generating canvas mesh
	var tilemap GlyphMap
	tilemap.Width = 80
	tilemap.Height = 45
	tilemap.InitializeCanvas()


	// game loop
	for !rl.WindowShouldClose() {

		rl.BeginDrawing()
			rl.ClearBackground(rl.Maroon)
			tilemap.Canvas.Draw()
		rl.EndDrawing()
	}
}


/* // DEMO 0 - Draws a couple of characters
 * tilemap.Glyph = make([]uint32, tilemap.Width*tilemap.Height)
 * tilemap.Glyph[20] = 119
 * tilemap.Glyph[21] = 119
 * tilemap.Glyph[22] = 119
 * tilemap.Glyph[23] = 119
 * 
 * tilemap.Fg = make([]GlyphColor, tilemap.Width*tilemap.Height)
 * for i := 0; i < tilemap.Width*tilemap.Height; i ++ {
 * 	tilemap.Fg[i] = GlyphColor{1.0, 1.0, 1.0, 1.0}
 * }
 * tilemap.Fg[20] = GlyphColor{1.0, 0.4, 0.0, 1.0} 
 * tilemap.Fg[21] = GlyphColor{0.0, 0.4, 1.0, 1.0}
 * 
 * tilemap.Bg = make([]GlyphColor, tilemap.Width*tilemap.Height)
 * for i := 0; i < tilemap.Width*tilemap.Height; i ++ {
 * 	tilemap.Bg[i] = GlyphColor{0.0, 0.0, 0.0, 1.0}
 * }
 * tilemap.Bg[22] = GlyphColor{0.4, 0.2, 0.0, 1.0}
 * tilemap.Bg[23] = GlyphColor{0.0, 0.2, 0.4, 1.0}
 * 
 * tilemap.InitializeCanvas()
 * 
 * tilemap.Bg[20] = GlyphColor{0.6, 0.0, 0.0, 0.0}
 * tilemap.Bg[21] = GlyphColor{0.6, 0.0, 0.0, 0.0}
 * tilemap.CopyToCanvas(AttribBg)
 */

/* // DEMO 1 - Draws in a raster pattern across screen with rotating colors and random glyphs
 * count := 0
 * var frame uint32 = 0
 * var frameReset uint32 = 512
 * for !rl.WindowShouldClose() {
 * 
 * 	tilemap.Glyph[count] = frame
 * 	frameFactor := float64(frame)/float64(frameReset)
 * 	red := math.Sin(frameFactor * 2.0*math.Pi + 0.00*math.Pi)
 * 	blu := math.Sin(frameFactor * 2.0*math.Pi + 0.66*math.Pi)
 * 	grn := math.Sin(frameFactor * 2.0*math.Pi + 1.33*math.Pi)
 * 	tilemap.Fg[count].R = float32(red)
 * 	tilemap.Fg[count].G = float32(grn)
 * 	tilemap.Fg[count].B = float32(blu)
 * 	tilemap.Fg[count].A = float32(1.0)
 * 
 * 	tilemap.CopyToCanvas(AttribUv)
 * 	tilemap.CopyToCanvas(AttribFg)
 * 
 * 	count = count + 1
 * 	if count >= tilemap.Width*tilemap.Height {
 * 		count = 0
 * 	}
 * 
 * 	frame = (frame + 1) % frameReset
 * 
 * 	rl.BeginDrawing()
 * 		rl.ClearBackground(rl.Maroon)
 * 		tilemap.Canvas.Draw()
 * 	rl.EndDrawing()
 * }
 */
