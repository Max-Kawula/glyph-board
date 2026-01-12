package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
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

	tile := InitializeCanvas(80, 45, 12, "basic.vs", "basic.fs", "cp437_12x12.png", 12)

	// game loop
	count := uint32(0)
	frame := uint32(0)
	frameMax := uint32(128)
	silly := uint32(0)
	sillyMax := uint32(tile.Material.Rows*tile.Material.Columns)
	for !rl.WindowShouldClose() {

		frameFactor := float64(frame)/float64(frameMax)
		red := float32(math.Sin(frameFactor * 2.0*math.Pi + 0.00*math.Pi))
		blu := float32(math.Sin(frameFactor * 2.0*math.Pi + 0.66*math.Pi))
		grn := float32(math.Sin(frameFactor * 2.0*math.Pi + 1.33*math.Pi))
		newFg := FloatColor{red, blu, grn, 1.0}
		newBg := FloatColor{red*0.2, blu*0.2, grn*0.2, 1.0}

		for i := uint32(0); i < tile.Height; i++ {
			offset := (count + (tile.Height - i)) % tile.Width
			counter := (count + i + (tile.Width/2)) % tile.Width
			tile.WriteUv(silly, count, i)
			tile.WriteColor(newFg, offset, i, false)
			tile.WriteColor(newBg, counter, i, true)
			silly = silly + 1
			if silly >= sillyMax {
				silly = 0
			}
		}
		tile.UpdateAttribute(AttribUv)
		tile.UpdateAttribute(AttribFg)
		tile.UpdateAttribute(AttribBg)

		count = count + 1
		if count >= tile.Width {
			count = 0
		}
		frame = frame + 1
		if frame >= frameMax {
			frame = 0
		}

		rl.BeginDrawing()
			rl.ClearBackground(rl.Maroon)
			tile.Draw()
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
