package canvas

//#include "rlgl.h"
import "C"
import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"unsafe"
	rex "glyph-forge/reximage"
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

type FloatColor struct {
	R, G, B, A float32
}

type GlyphBox struct {
	x0, y0, x1, y1 float32
}

type Clip struct {
	Width, Height int
	Uv []float32
	Fg, Bg []float32
}

type Char struct {
	Uv [8]float32
	Fg, Bg [16]float32
}

type CanvasMesh struct {
	Width, Height int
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
	Rows, Columns int
	FontSize int
}

//////////////////////////////
////// HELPER FUNCTIONS //////
//////////////////////////////
func CoordToIndex(x, y, width, height int) int {
	if x < 0 || x >= width || y < 0 || y >= height {
		return -1	
	}
	return x + y*width
}

func GlyphToBox(glyph int, material CanvasMaterial) GlyphBox {
	var box GlyphBox

	texWidth := float32(material.Texture.Width)
	texHeight := float32(material.Texture.Height)

	font := float32(material.FontSize)

	// this is "unsafe" because we don't check if glyph is inbounds?
	x0 := float32(glyph % material.Rows) * font
	y0 := float32(glyph / material.Rows) * font
	x1 := x0 + font
	y1 := y0 + font

	// pixel space to uv space
	box.x0 = x0 / texWidth
	box.y0 = y0 / texHeight
	box.x1 = x1 / texWidth
	box.y1 = y1 / texHeight

	return box
}

/////////////////////////////////////////////////////////////////////////////
////// DATA ORIENTED DESIGN (works on any []float32 given enough info) //////
/////////////////////////////////////////////////////////////////////////////
func ClearColor(canvasColor []float32, newColor FloatColor) {
	vertexCount := len(canvasColor)/4
	for i := 0; i < vertexCount; i++ {
		canvasColor[i*4 + 0] = newColor.R
		canvasColor[i*4 + 1] = newColor.G
		canvasColor[i*4 + 2] = newColor.B
		canvasColor[i*4 + 3] = newColor.A
	}
}

// TODO TODO
// i think a glyphbox would be a good use here why not?
func ClearUv(canvasUv []float32, material CanvasMaterial, glyph int) {

	if glyph >= material.Rows*material.Columns {
		return
	}

	cellCount := len(canvasUv)/8

	texWidth := float32(material.Texture.Width)
	texHeight := float32(material.Texture.Height)

	xOff := float32((glyph % material.Rows) * material.FontSize)
	yOff := float32((glyph / material.Rows) * material.FontSize)

	font := float32(material.FontSize)

	for i := 0; i < cellCount; i++ {
		canvasUv[i*8 + 0] = xOff        / texWidth  // top-left
		canvasUv[i*8 + 1] = yOff        / texHeight
		canvasUv[i*8 + 2] = (xOff+font) / texWidth  // top-right
		canvasUv[i*8 + 3] = yOff        / texHeight
		canvasUv[i*8 + 4] = xOff        / texWidth  // bottom-left
		canvasUv[i*8 + 5] = (yOff+font) / texHeight
		canvasUv[i*8 + 6] = (xOff+font) / texWidth  // bottom-right
		canvasUv[i*8 + 7] = (yOff+font) / texHeight
	}
}

func SetColor(color []float32, index int, newColor FloatColor) {
	offset := index*16
	for i := 0; i < 4; i++ { // 4 verts in one cell
		color[offset + i*4 + 0] = newColor.R
		color[offset + i*4 + 1] = newColor.G
		color[offset + i*4 + 2] = newColor.B
		color[offset + i*4 + 3] = newColor.A
	}
}

func SetUv(uv []float32, index int, box GlyphBox) {
	offset := index*8

	uv[offset + 0] = box.x0  // top-left
	uv[offset + 1] = box.y0 
	uv[offset + 2] = box.x1  // top-right
	uv[offset + 3] = box.y0 
	uv[offset + 4] = box.x0  // bottom-left
	uv[offset + 5] = box.y1 
	uv[offset + 6] = box.x1  // bottom-right
	uv[offset + 7] = box.y1 
	return
}

func GenerateChar(glyph int, fg, bg FloatColor, material CanvasMaterial) Char {
	var char Char
	box := GlyphToBox(glyph, material)
	SetUv(char.Uv[:], 0, box)
	SetColor(char.Fg[:], 0, fg)
	SetColor(char.Bg[:], 0, bg)
	return char
}

func CharToCanvas(char Char, canvas CanvasMesh, x, y int) {

	destIndex := CoordToIndex(x, y, canvas.Width, canvas.Height)
	if destIndex == -1 {
		return
	}

	for i := 0; i < 8; i++ {
		canvas.Uv[destIndex*8 + i] = char.Uv[i]
	}
	for i := 0; i < 16; i++ {
		canvas.Fg[destIndex*16 + i] = char.Fg[i]
	}
	for i := 0; i < 16; i++ {
		canvas.Bg[destIndex*16 + i] = char.Bg[i]
	}
}

func ClipToCanvas(clip Clip, canvas CanvasMesh, x, y int) {
	
	cellCount := clip.Width*clip.Height
	for i := 0; i < cellCount; i++ {
		srcX := i % clip.Width + x
		srcY := i / clip.Width + y

		destIndex := CoordToIndex(srcX, srcY, canvas.Width, canvas.Height)
		if destIndex == -1 {
			continue
		}

		for j := 0; j < 8; j++ {
			canvas.Uv[destIndex*8 + j] = clip.Uv[i*8 + j]
		}
		for j := 0; j < 16; j++ {
			canvas.Fg[destIndex*16 + j] = clip.Fg[i*16 + j]
		}
		for j := 0; j < 16; j++ {
			canvas.Bg[destIndex*16 + j] = clip.Bg[i*16 + j]
		}
	}
}

////////////////////////////////////////////////////////////////
////// GPU related functions, updatings verts and drawing //////
////////////////////////////////////////////////////////////////
func (canvas *CanvasMesh) UpdateAttribute(attrib int) {

	cellCount := canvas.Width*canvas.Height
	vertexCount := 4*cellCount

	if canvas.VaoId <= 0 {
		return
	}

	var data unsafe.Pointer
	var size C.int
	var vboId C.uint
	switch attrib {
	case AttribUv:
		data = unsafe.Pointer(&canvas.Uv[0])
		size = C.int(unsafe.Sizeof(canvas.Uv[0])*uintptr(vertexCount*2))
		vboId = C.uint(canvas.VboId[attrib])

	case AttribFg:
		data = unsafe.Pointer(&canvas.Fg[0])
		size = C.int(unsafe.Sizeof(canvas.Fg[0])*uintptr(vertexCount*4))
		vboId = C.uint(canvas.VboId[attrib])

	case AttribBg:
		data = unsafe.Pointer(&canvas.Bg[0])
		size = C.int(unsafe.Sizeof(canvas.Bg[0])*uintptr(vertexCount*4))
		vboId = C.uint(canvas.VboId[attrib])
	}
	C.rlUpdateVertexBuffer(vboId, data, size, 0)
}

// rewrite in C or make separate source file?
func (canvas *CanvasMesh) Upload() {
	// Create VAO
	canvas.VaoId = rl.LoadVertexArray()
	if canvas.VaoId == 0 {
		return
	}
	rl.EnableVertexArray(canvas.VaoId)
	cellCount := canvas.Width*canvas.Height
	vertexCount := cellCount * 4
	triangleCount := cellCount * 2


	// Upload Position
	posBuffer := unsafe.Pointer(&canvas.Position[0])
	posSize := unsafe.Sizeof(canvas.Position[0])*uintptr(3*vertexCount)
	canvas.VboId[VboPos] = uint32(C.rlLoadVertexBuffer(posBuffer, C.int(posSize), false))
	C.rlSetVertexAttribute(AttribPos, 3, C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(AttribPos)
	
	// Upload Uv
	uvBuffer := unsafe.Pointer(&canvas.Uv[0])
	uvSize := unsafe.Sizeof(canvas.Uv[0])*uintptr(2*vertexCount)
	canvas.VboId[VboUv] = uint32(C.rlLoadVertexBuffer(uvBuffer, C.int(uvSize), true))
	C.rlSetVertexAttribute(AttribUv, 2, C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(AttribUv)

	// Upload Fg
	fgBuffer := unsafe.Pointer(&canvas.Fg[0])
	fgSize := unsafe.Sizeof(canvas.Fg[0])*uintptr(4*vertexCount)
	canvas.VboId[VboFg] = uint32(C.rlLoadVertexBuffer(fgBuffer, C.int(fgSize), true))
	C.rlSetVertexAttribute(AttribFg, 4, C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(AttribFg)

	// Upload Bg
	bgBuffer := unsafe.Pointer(&canvas.Bg[0])
	bgSize := unsafe.Sizeof(canvas.Bg[0])*uintptr(4*vertexCount)
	canvas.VboId[VboBg] = uint32(C.rlLoadVertexBuffer(bgBuffer, C.int(bgSize), true))
	C.rlSetVertexAttribute(AttribBg, 4, C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(AttribBg)

	// Upload Indices
	indBuffer := unsafe.Pointer(&canvas.Indices[0])
	indSize := unsafe.Sizeof(canvas.Indices[0])*uintptr(3*triangleCount)
	canvas.VboId[VboInd] = uint32(C.rlLoadVertexBufferElement(indBuffer, C.int(indSize), false))

	rl.DisableVertexArray()

	return
}

func (canvas *CanvasMesh) Draw() {
	rl.EnableShader(canvas.Material.Shader.ID)
	rl.EnableTexture(canvas.Material.Texture.ID)
	rl.EnableVertexArray(canvas.VaoId)
	indexCount := C.int(len(canvas.Indices))
	C.rlDrawVertexArrayElements(0, indexCount, C.NULL)
	rl.DisableVertexArray()
	rl.DisableTexture()
	rl.DisableShader()
}

/////////////////////////////////////
////// File related functions. //////
/////////////////////////////////////
func LoadCanvasMaterial(vsFile, fsFile, txFile string, fontSz, scale int) CanvasMaterial {
	var mat CanvasMaterial

	scalar := float32(scale)

	mat.Shader = rl.LoadShader(vsFile, fsFile)
	mat.Locs = unsafe.Slice(mat.Shader.Locs, rl.MaxShaderLocations)
	rl.SetShaderValueMatrix(
		mat.Shader,
		mat.Locs[rl.ShaderLocMatrixProjection],
		rl.MatrixOrtho(0.0, 1920.0/scalar, -1080.0/scalar, 0.0, 0.1, 2.0),
	)

	mat.Texture = rl.LoadTexture(txFile)

	mat.Rows = int(mat.Texture.Width/int32(fontSz))
	mat.Columns = int(mat.Texture.Height/int32(fontSz))
	mat.FontSize = fontSz
	return mat
}

func InitializeCanvas(width, height int, vs, fs, tx string, fontSz, scale int) CanvasMesh {

	var canvas CanvasMesh
	cellCount := width*height
	vertexCount := cellCount * 4
	triangleCount := cellCount * 2

	if cellCount <= 0 {
		rl.TraceLog(rl.LogWarning, "Trying to initialize zero space canvas!")
		return canvas
	}

	canvas.Width = width
	canvas.Height = height

	if canvas.Material.Shader.ID == 0 || canvas.Material.Texture.ID == 0 {
		canvas.Material = LoadCanvasMaterial(vs, fs, tx, fontSz, scale)
	}

	// glsl errors can nuke the program
	if rl.IsShaderValid(canvas.Material.Shader) == false {
		rl.TraceLog(rl.LogWarning, "Shader not valid, exiting canvas initialization...")
		return canvas
	}

	canvas.Position = make([]float32, vertexCount*3)
	canvas.Uv = make([]float32, vertexCount*2)
	canvas.Fg = make([]float32, vertexCount*4)
	canvas.Bg = make([]float32, vertexCount*4)
	canvas.Indices = make([]uint16, triangleCount*3)

	// Generate vertices and indices
	px := float32(fontSz)
	for i := 0; i < cellCount; i++ {
		x := float32(i % width)
		y := float32(i / width)
		verts := canvas.Position[i*12:i*12+12]
		index := canvas.Indices[i*6:i*6+6]

		// top-left
		verts[ 0] = x*px
		verts[ 1] = -y*px
		verts[ 2] = -1.0
		// top-right
		verts[ 3] = x*px + px
		verts[ 4] = -y*px
		verts[ 5] = -1.0
		// bottom-left
		verts[ 6] = x*px
		verts[ 7] = -y*px - px
		verts[ 8] = -1.0
		// bottom-right
		verts[ 9] = x*px + px
		verts[10] = -y*px - px
		verts[11] = -1.0

		// top-left
		index[0] = uint16(i)*4 + 0
		index[1] = uint16(i)*4 + 2
		index[2] = uint16(i)*4 + 1
		// bottom-right
		index[3] = uint16(i)*4 + 1
		index[4] = uint16(i)*4 + 2
		index[5] = uint16(i)*4 + 3

	}
	
	ClearColor(canvas.Fg, FloatColor{1.0, 1.0, 1.0, 1.0})
	ClearColor(canvas.Bg, FloatColor{0.0, 0.0, 0.0, 1.0})
	ClearUv(canvas.Uv, canvas.Material, 0)

	canvas.Upload()

	return canvas
}


func LoadXpClip(xpName string, layer int, material CanvasMaterial) Clip {
	
	var clip Clip
	xpData, err := rex.ImportLayer(xpName, layer)
	if err != nil {
		rl.TraceLog(rl.LogWarning, "Error loading XP file!")
		return clip
	}

	clip.Width = xpData.Width
	clip.Height = xpData.Height
	cellCount := clip.Width*clip.Height
	vertexCount := cellCount * 4

	clip.Uv = make([]float32, vertexCount*2)
	clip.Fg = make([]float32, vertexCount*4)
	clip.Bg = make([]float32, vertexCount*4)

	// package im using loads it as array of structs
	// perhaps todo is return ImageData as struct of arrays?
	for i := 0; i < cellCount; i++ {
		xpCell := xpData.Cells[i]
		glyph := int(xpCell.Glyph)
		glyphBox := GlyphToBox(glyph, material)

		// handle 'undrawn' pixels
		var fg, bg FloatColor
		if xpCell.Undrawn() {
			fg = FloatColor{1.0, 1.0, 1.0, 1.0}
			bg = FloatColor{0.0, 0.0, 0.0, 1.0}
		} else {
			fg = FloatColor{
			       float32(xpData.Cells[i].R_f)/255.0,
			       float32(xpData.Cells[i].G_f)/255.0,
			       float32(xpData.Cells[i].B_f)/255.0,
			       1.0,
			}
			bg = FloatColor{
				float32(xpData.Cells[i].R_b)/255.0,
				float32(xpData.Cells[i].G_b)/255.0,
				float32(xpData.Cells[i].B_b)/255.0,
				1.0,
			}
		}

		SetUv(clip.Uv, i, glyphBox)
		SetColor(clip.Fg, i, fg)
		SetColor(clip.Bg, i, bg)
	}

	return clip
}
