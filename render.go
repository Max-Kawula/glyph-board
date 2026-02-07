// consider this a glue between canvas, the gameloop and raylib at the same time.
package main

//#include "rlgl.h"
import "C"
import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"errors"
	"unsafe"
	"runtime"
	cnvs "glyph-forge/canvas"
)

const (
	AttribPos = iota
	AttribUv
	AttribFg
	AttribBg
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
	DefaultFont string = "assets/cp437_12x12.png"
	DefaultVs string = "assets/basic.vs"
	DefaultFs string = "assets/basic.fs"
)

type GlyphMesh struct {
	Cnvs cnvs.Canvas
	Shader rl.Shader
	Texture rl.Texture2D
	VaoId uint32
	VboId [VboTotal]uint32
}

func UploadBuffer(buffer []float32, attrib, compSize int, dynamic bool) (id uint32) {
	
	ptr := unsafe.Pointer(&buffer[0])
	size := C.int(unsafe.Sizeof(buffer[0])*uintptr(len(buffer)))
	id = uint32(C.rlLoadVertexBuffer(ptr, size, C.bool(dynamic)))
	C.rlSetVertexAttribute(C.uint(attrib), C.int(compSize), C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(C.uint(attrib))
	return
}

// i hate this function but i swear it's efficient
// we should make a version that updates ALL attributes lol
func (gly *GlyphMesh) UpdateAttribute() {
	var buffer []float32
	var compCount int
	var vboId C.uint
	var data unsafe.Pointer
	var size C.int

	if gly.VaoId <= 0 {
		return
	}

	buffer = gly.Cnvs.Uv
	compCount = 2*gly.Cnvs.CellCount*4
	vboId = C.uint(gly.VboId[AttribUv])
	data = unsafe.Pointer(&buffer[0])
	size = C.int(unsafe.Sizeof(buffer[0]) * uintptr(compCount))
	C.rlUpdateVertexBuffer(vboId, data, size, 0)
	
	buffer = gly.Cnvs.Fg
	compCount = 4*gly.Cnvs.CellCount*4
	vboId = C.uint(gly.VboId[AttribFg])
	data = unsafe.Pointer(&buffer[0])
	size = C.int(unsafe.Sizeof(buffer[0]) * uintptr(compCount))
	C.rlUpdateVertexBuffer(vboId, data, size, 0)
	
	buffer = gly.Cnvs.Bg
	compCount = 4*gly.Cnvs.CellCount*4
	vboId = C.uint(gly.VboId[AttribBg])
	data = unsafe.Pointer(&buffer[0])
	size = C.int(unsafe.Sizeof(buffer[0]) * uintptr(compCount))
	C.rlUpdateVertexBuffer(vboId, data, size, 0)

	runtime.KeepAlive(buffer)
	return
}

// DEPRECATED FUNCTION
// I don't really update it until all has been done anyways
func (gly *GlyphMesh) UpdateAttributeNo(attrib int) {
	var buffer []float32
	var compCount int
	var vboId C.uint
	var data unsafe.Pointer
	var size C.int

	if gly.VaoId <= 0 {
		return
	}

	switch attrib {
	case AttribUv:
		buffer = gly.Cnvs.Uv
		compCount = 2*gly.Cnvs.CellCount*4
	case AttribFg:
		buffer = gly.Cnvs.Fg
		compCount = 4*gly.Cnvs.CellCount*4
	case AttribBg:
		buffer = gly.Cnvs.Bg
		compCount = 4*gly.Cnvs.CellCount*4
	default:
		return
	}
	vboId = C.uint(gly.VboId[attrib])

	if len(buffer) == 0 {
		return
	}
	data = unsafe.Pointer(&buffer[0])
	size = C.int(unsafe.Sizeof(buffer[0]) * uintptr(compCount))
	C.rlUpdateVertexBuffer(vboId, data, size, 0)
	runtime.KeepAlive(buffer)
	return
}

// have a canvas generated first!
func (gly *GlyphMesh) UploadCanvas() (err error) {
	scale := float32(gly.Cnvs.Brsh.Scale)

	err = gly.Cnvs.Validate(true)
	if err != nil {
		return
	}

	if gly.Cnvs.Brsh == nil {
		err = errors.New("Brush not initialized.")
		return
	}

	// Upload Shader
	gly.Shader = rl.LoadShader(DefaultVs, DefaultFs)
	if gly.Shader.ID == 0 {
		err = errors.New("Shader did not load.")
		return
	}
	locations := unsafe.Slice(gly.Shader.Locs, rl.MaxShaderLocations)
	rl.SetShaderValueMatrix(
		gly.Shader,
		locations[rl.ShaderLocMatrixProjection],
		rl.MatrixOrtho(0.0, 1920.0/scale, -1080.0/scale, 0.0, 0.1, 2.0),
	)

	// Upload texture
	gly.Texture = rl.LoadTexture(gly.Cnvs.Brsh.ImagePath)
	if gly.Texture.ID == 0 {
		err = errors.New("Texture did not load.")
		return
	}

	// upload our buffers...
	gly.VaoId = rl.LoadVertexArray()
	if gly.VaoId == 0 {
		err = errors.New("Failed to load VAO")
		return
	}
	rl.EnableVertexArray(gly.VaoId)

	// new generation of uploading shit
	gly.VboId[AttribPos] = UploadBuffer(gly.Cnvs.Pos, AttribPos, 3, false)
	gly.VboId[AttribUv] = UploadBuffer(gly.Cnvs.Uv, AttribUv, 2, true)
	gly.VboId[AttribFg] = UploadBuffer(gly.Cnvs.Fg, AttribFg, 4, true)
	gly.VboId[AttribBg] = UploadBuffer(gly.Cnvs.Bg, AttribBg, 4, true)

	// Upload Indices
	indBuffer := unsafe.Pointer(&gly.Cnvs.Ind[0])
	indSize := unsafe.Sizeof(gly.Cnvs.Ind[0])*uintptr(gly.Cnvs.CellCount*2*3)
	gly.VboId[VboInd] = uint32(C.rlLoadVertexBufferElement(indBuffer, C.int(indSize), false))

	rl.DisableVertexArray()
	return
}

func DrawGlyphMesh(gly GlyphMesh) {
	rl.EnableShader(gly.Shader.ID)
	rl.EnableTexture(gly.Texture.ID)
	rl.EnableVertexArray(gly.VaoId)
	indexCount := C.int(gly.Cnvs.CellCount*6)
	C.rlDrawVertexArrayElements(0, indexCount, C.NULL)
	rl.DisableVertexArray()
	rl.DisableTexture()
	rl.DisableShader()
	return
}

func (gly *GlyphMesh) Unload() {
	rl.UnloadShader(gly.Shader)
	rl.UnloadTexture(gly.Texture)
	C.rlUnloadVertexArray(C.uint(gly.VaoId))
	for i := 0; i < VboTotal; i++ {
		C.rlUnloadVertexBuffer(C.uint(gly.VboId[i]))
	}
}

/////////////////////////////
////// HELPER SHIT IDK //////
/////////////////////////////
func (gly *GlyphMesh) DrawUnit(u Unit) {
	gly.Cnvs.WriteUv(u.Glyph, u.PosX, u.PosY)
	gly.Cnvs.WriteColor(u.Fg, u.PosX, u.PosY, 0)
	gly.Cnvs.WriteColor(u.Bg, u.PosX, u.PosY, 1)
	return
}
