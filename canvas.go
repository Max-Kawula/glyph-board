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

type FloatColor struct {
	R, G, B, A float32
}

type CanvasData struct {
	Width, Height uint32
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
	Rows, Columns uint32
	FontSize uint32
}

func LoadCanvasMaterial(vsFile, fsFile, txFile string, fontSz uint32) CanvasMaterial {
	var mat CanvasMaterial

	mat.Shader = rl.LoadShader(vsFile, fsFile)
	mat.Locs = unsafe.Slice(mat.Shader.Locs, rl.MaxShaderLocations)
	rl.SetShaderValueMatrix(
		mat.Shader,
		mat.Locs[rl.ShaderLocMatrixProjection],
		rl.MatrixOrtho(0.0, 960.0, -540, 0.0, 0.1, 2.0),
	)

	mat.Texture = rl.LoadTexture("cp437_12x12.png")

	mat.Rows = uint32(mat.Texture.Width/int32(fontSz))
	mat.Columns = uint32(mat.Texture.Height/int32(fontSz))
	mat.FontSize = fontSz
	return mat
}

// more later like
//func (canvas *CanvasData) WriteGlyphRegion(glyph []int, x, y, width, height int) { }

func (canvas *CanvasData) WriteUv(glyph uint32, x, y uint32) {
	if glyph >= canvas.Material.Rows*canvas.Material.Columns {
		return
	}
	if x < 0 || x >= canvas.Width || y < 0 || y >= canvas.Height {
		return
	}

	cellIndex := x + y*canvas.Width
	uvIndex := cellIndex*4*2

	texWidth := float32(canvas.Material.Texture.Width)
	texHeight := float32(canvas.Material.Texture.Height)

	xOff := float32((glyph % canvas.Material.Rows) * canvas.Material.FontSize)
	yOff := float32((glyph / canvas.Material.Rows) * canvas.Material.FontSize)

	canvas.Uv[uvIndex + 0] = xOff/texWidth  // top-left
	canvas.Uv[uvIndex + 1] = yOff/texHeight
	canvas.Uv[uvIndex + 2] = (xOff+float32(FontSize))/texWidth  // top-right
	canvas.Uv[uvIndex + 3] = yOff/texHeight
	canvas.Uv[uvIndex + 4] = xOff/texWidth  // bottom-left
	canvas.Uv[uvIndex + 5] = (yOff+float32(FontSize))/texHeight
	canvas.Uv[uvIndex + 6] = (xOff+float32(FontSize))/texWidth  // bottom-right
	canvas.Uv[uvIndex + 7] = (yOff+float32(FontSize))/texHeight
}

func (canvas *CanvasData) WriteColor(color FloatColor, x, y uint32, background bool) {

	if x < 0 || x >= canvas.Width || y < 0 || y >= canvas.Height {
		return
	}
	cellIndex := x + y*canvas.Width
	colorIndex := cellIndex*4*4

	// stupid cheat, i don't copy alpha values cause my shader probably doesn't like it
	if !background {
		canvas.Fg[colorIndex +  0] = color.R; canvas.Fg[colorIndex +  1] = color.G
		canvas.Fg[colorIndex +  2] = color.B; canvas.Fg[colorIndex +  3] =     1.0
		canvas.Fg[colorIndex +  4] = color.R; canvas.Fg[colorIndex +  5] = color.G
		canvas.Fg[colorIndex +  6] = color.B; canvas.Fg[colorIndex +  7] =     1.0 
		canvas.Fg[colorIndex +  8] = color.R; canvas.Fg[colorIndex +  9] = color.G 
		canvas.Fg[colorIndex + 10] = color.B; canvas.Fg[colorIndex + 11] =     1.0 
		canvas.Fg[colorIndex + 12] = color.R; canvas.Fg[colorIndex + 13] = color.G 
		canvas.Fg[colorIndex + 14] = color.B; canvas.Fg[colorIndex + 15] =     1.0 
	} else {
		canvas.Bg[colorIndex +  0] = color.R; canvas.Bg[colorIndex +  1] = color.G
		canvas.Bg[colorIndex +  2] = color.B; canvas.Bg[colorIndex +  3] =     1.0
		canvas.Bg[colorIndex +  4] = color.R; canvas.Bg[colorIndex +  5] = color.G
		canvas.Bg[colorIndex +  6] = color.B; canvas.Bg[colorIndex +  7] =     1.0 
		canvas.Bg[colorIndex +  8] = color.R; canvas.Bg[colorIndex +  9] = color.G 
		canvas.Bg[colorIndex + 10] = color.B; canvas.Bg[colorIndex + 11] =     1.0 
		canvas.Bg[colorIndex + 12] = color.R; canvas.Bg[colorIndex + 13] = color.G 
		canvas.Bg[colorIndex + 14] = color.B; canvas.Bg[colorIndex + 15] =     1.0 
	}
}
func (canvas *CanvasData) WriteGlyph(glyph uint32, x, y uint32, fg, bg FloatColor) {
	canvas.WriteUv(glyph, x, y)
	canvas.WriteColor(fg, x, y, false)
	canvas.WriteColor(bg, x, y, true)
}


func InitializeCanvas(width, height, fSize uint32, vs, fs, tx string, fontSz uint32) CanvasData {

	var canvas CanvasData
	cellCount := int(width*height)
	vertexCount := cellCount * 4
	triangleCount := cellCount * 2

	if cellCount <= 0 {
		rl.TraceLog(rl.LogWarning, "Trying to initialize zero space canvas!")
		return canvas
	}

	canvas.Width = width
	canvas.Height = height
	canvas.Material.FontSize = fontSz

	canvas.Transform = rl.MatrixIdentity()

	// Load Material (hard coded because im lazy)
	if canvas.Material.Shader.ID == 0 || canvas.Material.Texture.ID == 0 {
		canvas.Material = LoadCanvasMaterial(vs, fs, tx, fontSz)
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
	px := float32(FontSize)
	for i := 0; i < cellCount; i++ {
		x := float32(uint32(i) % width)
		y := float32(uint32(i) / width)
		verts := canvas.Position[i*12:i*12+12]
		index := canvas.Indices[i*6:i*6+6]
		fg    := canvas.Fg[i*16:i*16+16]
		bg    := canvas.Bg[i*16:i*16+16]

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

		// TODO initialize uvs as first glyph
		// TODO factor this out for WriteFg and WriteBg
		for j := 0; j < 4; j++ {
			fg[0 + j*4] = 1.0
			fg[1 + j*4] = 1.0
			fg[2 + j*4] = 1.0
			fg[3 + j*4] = 1.0

			bg[0 + j*4] = 0.0
			bg[1 + j*4] = 0.0
			bg[2 + j*4] = 0.0
			bg[3 + j*4] = 1.0
		}

		// top-left
		index[0] = uint16(i)*4 + 0
		index[1] = uint16(i)*4 + 2
		index[2] = uint16(i)*4 + 1
		// bottom-right
		index[3] = uint16(i)*4 + 1
		index[4] = uint16(i)*4 + 2
		index[5] = uint16(i)*4 + 3

	}

	// Create VAO
	canvas.VaoId = rl.LoadVertexArray()
	rl.EnableVertexArray(canvas.VaoId)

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
	return canvas
}

func (canvas *CanvasData) UpdateAttribute(attrib int) {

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

//	switch attrib {
//	// i think this doesn't validate the range lol
//	// if you specify a glyph out of index in gly.Glyph it will wrap the texture.
//	case AttribUv:
//		texWidth := float32(gly.Canvas.Material.Texture.Width)
//		texHeight := float32(gly.Canvas.Material.Texture.Height)
//		rows := uint32(int32(texWidth) / FontSize)
//		for i := 0; i < cellCount; i++ {
//			xOff := float32((gly.Glyph[i] % rows) * uint32(FontSize))
//			yOff := float32((gly.Glyph[i] / rows) * uint32(FontSize))
//
//			gly.Canvas.Uv[i*8 + 0] = xOff/texWidth  // top-left
//			gly.Canvas.Uv[i*8 + 1] = yOff/texHeight
//			gly.Canvas.Uv[i*8 + 2] = (xOff+float32(FontSize))/texWidth  // top-right
//			gly.Canvas.Uv[i*8 + 3] = yOff/texHeight
//			gly.Canvas.Uv[i*8 + 4] = xOff/texWidth  // bottom-left
//			gly.Canvas.Uv[i*8 + 5] = (yOff+float32(FontSize))/texHeight
//			gly.Canvas.Uv[i*8 + 6] = (xOff+float32(FontSize))/texWidth  // bottom-right
//			gly.Canvas.Uv[i*8 + 7] = (yOff+float32(FontSize))/texHeight
//		}
//		if update {
//			data := unsafe.Pointer(&gly.Canvas.Uv[0])
//			size := C.int(unsafe.Sizeof(gly.Canvas.Uv[0])*uintptr(cellCount*4*2))
//			vboId := C.uint(gly.Canvas.VboId[attrib])
//			C.rlUpdateVertexBuffer(vboId, data, size, 0)
//		}
//
//	case AttribFg:
//		for i := 0; i < cellCount; i++ {
//			gly.Canvas.Fg[i*16 +  0] = gly.Fg[i].R
//			gly.Canvas.Fg[i*16 +  1] = gly.Fg[i].G 
//			gly.Canvas.Fg[i*16 +  2] = gly.Fg[i].B 
//			gly.Canvas.Fg[i*16 +  3] = gly.Fg[i].A 
//			gly.Canvas.Fg[i*16 +  4] = gly.Fg[i].R
//			gly.Canvas.Fg[i*16 +  5] = gly.Fg[i].G 
//			gly.Canvas.Fg[i*16 +  6] = gly.Fg[i].B 
//			gly.Canvas.Fg[i*16 +  7] = gly.Fg[i].A 
//			gly.Canvas.Fg[i*16 +  8] = gly.Fg[i].R
//			gly.Canvas.Fg[i*16 +  9] = gly.Fg[i].G 
//			gly.Canvas.Fg[i*16 + 10] = gly.Fg[i].B 
//			gly.Canvas.Fg[i*16 + 11] = gly.Fg[i].A 
//			gly.Canvas.Fg[i*16 + 12] = gly.Fg[i].R
//			gly.Canvas.Fg[i*16 + 13] = gly.Fg[i].G 
//			gly.Canvas.Fg[i*16 + 14] = gly.Fg[i].B 
//			gly.Canvas.Fg[i*16 + 15] = gly.Fg[i].A 
//		}
//		if update {
//			data := unsafe.Pointer(&gly.Canvas.Fg[0])
//			size := C.int(unsafe.Sizeof(gly.Canvas.Fg[0])*uintptr(cellCount*4*4))
//			vboId := C.uint(gly.Canvas.VboId[attrib])
//			C.rlUpdateVertexBuffer(vboId, data, size, 0)
//		}
//
//	case AttribBg:
//		for i := 0; i < cellCount; i++ {
//			gly.Canvas.Bg[i*16 +  0] = gly.Bg[i].R
//			gly.Canvas.Bg[i*16 +  1] = gly.Bg[i].G 
//			gly.Canvas.Bg[i*16 +  2] = gly.Bg[i].B 
//			gly.Canvas.Bg[i*16 +  3] = gly.Bg[i].A 
//			gly.Canvas.Bg[i*16 +  4] = gly.Bg[i].R
//			gly.Canvas.Bg[i*16 +  5] = gly.Bg[i].G 
//			gly.Canvas.Bg[i*16 +  6] = gly.Bg[i].B 
//			gly.Canvas.Bg[i*16 +  7] = gly.Bg[i].A 
//			gly.Canvas.Bg[i*16 +  8] = gly.Bg[i].R
//			gly.Canvas.Bg[i*16 +  9] = gly.Bg[i].G 
//			gly.Canvas.Bg[i*16 + 10] = gly.Bg[i].B 
//			gly.Canvas.Bg[i*16 + 11] = gly.Bg[i].A 
//			gly.Canvas.Bg[i*16 + 12] = gly.Bg[i].R
//			gly.Canvas.Bg[i*16 + 13] = gly.Bg[i].G 
//			gly.Canvas.Bg[i*16 + 14] = gly.Bg[i].B 
//			gly.Canvas.Bg[i*16 + 15] = gly.Bg[i].A 
//		}
//		if update {
//			data := unsafe.Pointer(&gly.Canvas.Bg[0])
//			size := C.int(unsafe.Sizeof(gly.Canvas.Bg[0])*uintptr(cellCount*4*4))
//			vboId := C.uint(gly.Canvas.VboId[attrib])
//			C.rlUpdateVertexBuffer(vboId, data, size, 0)
//		}
//
//	default:
//		return
//	}
