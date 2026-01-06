// super crash happening when mesh is drawn
// need to check the math used when generating the mesh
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

	// just so you know, we should discard this shit
	// i think it's here so we can call BeginMode3D()
	var camera rl.Camera
	camera.Position = rl.Vector3{0.0, 0.0, 1.0}
	camera.Target = rl.Vector3{0.0, 0.0, 0.0}
	camera.Up = rl.Vector3{0.0, 1.0, 0.0}
	camera.Fovy = 192.0
	camera.Projection = rl.CameraOrthographic

	// generating canvas mesh
	mapCanvas := GenCanvas(80,45)
	rl.UploadMesh(&mapCanvas.Mesh, true)
	defer rl.UnloadMesh(&mapCanvas.Mesh)

	mapCanvas.LoadMat("cp437_12x12.png", "basic.vs", "basic.fs")
	defer rl.UnloadMaterial(mapCanvas.Material)

	var transform rl.Matrix = rl.MatrixIdentity()

	// mapCanvas.UpdateTile(79, 44, 119, rl.Blue)
	// mapCanvas.UpdateTile(80, 45, 119, rl.Red)
	// mapCanvas.UpdateBuffers()


	

	// game loop
	for !rl.WindowShouldClose() {

		for i := 0; i < 4; i++ {
			ranX := int(rl.GetRandomValue(0, 80))
			ranY := int(rl.GetRandomValue(0, 45))
			ranGlyph := rl.GetRandomValue(0, 255)
			var ranColor rl.Color
			ranColor.R = uint8(rl.GetRandomValue(0, 255))
			ranColor.G = uint8(rl.GetRandomValue(0, 255))
			ranColor.B = uint8(rl.GetRandomValue(0, 255))
			ranColor.A = uint8(255)
			mapCanvas.UpdateTile(ranX, ranY, ranGlyph, ranColor)
		}
		mapCanvas.UpdateBuffers()

		rl.BeginDrawing()
			rl.ClearBackground(rl.Maroon)
			rl.BeginMode3D(camera)
			rl.DrawMesh(mapCanvas.Mesh, mapCanvas.Material, transform)
			rl.EndMode3D()
		rl.EndDrawing()
	}
}
