package main

//#include "rlgl.h"
import "C"
import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"unsafe"
)

const (
	VboPos = iota
	VboUv
	VboFg
	VboBg
	VboInd
	VboTotal
)

const (
	AttribPos = iota
	AttribUv
	AttribFg
	AttribBg
)

type CanvasData struct {
	Transform rl.Matrix // Model transform
	Position []float32
	Uv []float32
	Fg, Bg []float32
	Indices []uint16
	VaoId uint32
	VboId [VboTotal]uint32
	Material CanvasMaterial
}

type CanvasMaterial struct {
	Shader rl.Shader
	Texture rl.Texture2D
	Locs []int32 // Shader type contains it, but I need a slice of this array
}

func LoadCanvasMaterial(vsFile, fsFile, txFile string) CanvasMaterial {
	var mat CanvasMaterial
	mat.Shader = rl.LoadShader(vsFile, fsFile)
	mat.Locs = unsafe.Slice(mat.Shader.Locs, rl.MaxShaderLocations)
	rl.SetShaderValueMatrix(
		mat.Shader,
		mat.Locs[rl.ShaderLocMatrixProjection],
		rl.MatrixOrtho(0.0, 960.0, -540, 0.0, 0.1, 2.0),
	)
	mat.Texture = rl.LoadTexture("cp437_12x12.png")
	return mat
}

func (canvas *CanvasData) Draw() {
	rl.EnableShader(canvas.Material.Shader.ID)
	rl.EnableTexture(canvas.Material.Texture.ID)
	rl.EnableVertexArray(canvas.VaoId)
	indexCount := C.int(len(canvas.Indices))
	C.rlDrawVertexArrayElements(0, indexCount, C.NULL)
	rl.DisableVertexArray()
	rl.DisableTexture()
	rl.DisableShader()
}
