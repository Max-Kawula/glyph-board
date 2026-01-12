package main

/*
#include "raylib.h"
#include "rlgl.h"
#include <stdlib.h>
*/
import "C"
import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"unsafe"
	//"reximage"
)

type GlyphMap struct {
	Width, Height int
	Glyph []uint32
	Fg, Bg []GlyphColor
	Canvas CanvasData
}

type GlyphColor struct {
	R, G, B, A float32
}

func (gly *GlyphMap) CopyToCanvas(attrib int) {

	cellCount := gly.Width*gly.Height

	// Did we already upload this?
	var update bool
	if gly.Canvas.VaoId != 0 {
		update = true
	}

	switch attrib {
	// i think this doesn't validate the range lol
	// if you specify a glyph out of index in gly.Glyph it will wrap the texture.
	case AttribUv:
		texWidth := float32(gly.Canvas.Material.Texture.Width)
		texHeight := float32(gly.Canvas.Material.Texture.Height)
		rows := uint32(int32(texWidth) / FontSize)
		for i := 0; i < cellCount; i++ {
			xOff := float32((gly.Glyph[i] % rows) * uint32(FontSize))
			yOff := float32((gly.Glyph[i] / rows) * uint32(FontSize))

			gly.Canvas.Uv[i*8 + 0] = xOff/texWidth  // top-left
			gly.Canvas.Uv[i*8 + 1] = yOff/texHeight
			gly.Canvas.Uv[i*8 + 2] = (xOff+float32(FontSize))/texWidth  // top-right
			gly.Canvas.Uv[i*8 + 3] = yOff/texHeight
			gly.Canvas.Uv[i*8 + 4] = xOff/texWidth  // bottom-left
			gly.Canvas.Uv[i*8 + 5] = (yOff+float32(FontSize))/texHeight
			gly.Canvas.Uv[i*8 + 6] = (xOff+float32(FontSize))/texWidth  // bottom-right
			gly.Canvas.Uv[i*8 + 7] = (yOff+float32(FontSize))/texHeight
		}
		if update {
			data := unsafe.Pointer(&gly.Canvas.Uv[0])
			size := C.int(unsafe.Sizeof(gly.Canvas.Uv[0])*uintptr(cellCount*4*2))
			vboId := C.uint(gly.Canvas.VboId[attrib])
			C.rlUpdateVertexBuffer(vboId, data, size, 0)
		}

	case AttribFg:
		for i := 0; i < cellCount; i++ {
			gly.Canvas.Fg[i*16 +  0] = gly.Fg[i].R
			gly.Canvas.Fg[i*16 +  1] = gly.Fg[i].G 
			gly.Canvas.Fg[i*16 +  2] = gly.Fg[i].B 
			gly.Canvas.Fg[i*16 +  3] = gly.Fg[i].A 
			gly.Canvas.Fg[i*16 +  4] = gly.Fg[i].R
			gly.Canvas.Fg[i*16 +  5] = gly.Fg[i].G 
			gly.Canvas.Fg[i*16 +  6] = gly.Fg[i].B 
			gly.Canvas.Fg[i*16 +  7] = gly.Fg[i].A 
			gly.Canvas.Fg[i*16 +  8] = gly.Fg[i].R
			gly.Canvas.Fg[i*16 +  9] = gly.Fg[i].G 
			gly.Canvas.Fg[i*16 + 10] = gly.Fg[i].B 
			gly.Canvas.Fg[i*16 + 11] = gly.Fg[i].A 
			gly.Canvas.Fg[i*16 + 12] = gly.Fg[i].R
			gly.Canvas.Fg[i*16 + 13] = gly.Fg[i].G 
			gly.Canvas.Fg[i*16 + 14] = gly.Fg[i].B 
			gly.Canvas.Fg[i*16 + 15] = gly.Fg[i].A 
		}
		if update {
			data := unsafe.Pointer(&gly.Canvas.Fg[0])
			size := C.int(unsafe.Sizeof(gly.Canvas.Fg[0])*uintptr(cellCount*4*4))
			vboId := C.uint(gly.Canvas.VboId[attrib])
			C.rlUpdateVertexBuffer(vboId, data, size, 0)
		}

	case AttribBg:
		for i := 0; i < cellCount; i++ {
			gly.Canvas.Bg[i*16 +  0] = gly.Bg[i].R
			gly.Canvas.Bg[i*16 +  1] = gly.Bg[i].G 
			gly.Canvas.Bg[i*16 +  2] = gly.Bg[i].B 
			gly.Canvas.Bg[i*16 +  3] = gly.Bg[i].A 
			gly.Canvas.Bg[i*16 +  4] = gly.Bg[i].R
			gly.Canvas.Bg[i*16 +  5] = gly.Bg[i].G 
			gly.Canvas.Bg[i*16 +  6] = gly.Bg[i].B 
			gly.Canvas.Bg[i*16 +  7] = gly.Bg[i].A 
			gly.Canvas.Bg[i*16 +  8] = gly.Bg[i].R
			gly.Canvas.Bg[i*16 +  9] = gly.Bg[i].G 
			gly.Canvas.Bg[i*16 + 10] = gly.Bg[i].B 
			gly.Canvas.Bg[i*16 + 11] = gly.Bg[i].A 
			gly.Canvas.Bg[i*16 + 12] = gly.Bg[i].R
			gly.Canvas.Bg[i*16 + 13] = gly.Bg[i].G 
			gly.Canvas.Bg[i*16 + 14] = gly.Bg[i].B 
			gly.Canvas.Bg[i*16 + 15] = gly.Bg[i].A 
		}
		if update {
			data := unsafe.Pointer(&gly.Canvas.Bg[0])
			size := C.int(unsafe.Sizeof(gly.Canvas.Bg[0])*uintptr(cellCount*4*4))
			vboId := C.uint(gly.Canvas.VboId[attrib])
			C.rlUpdateVertexBuffer(vboId, data, size, 0)
		}

	default:
		return
	}
}

// MAJOR TODO
// I just wondered to myself... WHY THIS THING NEED TO COPY DATA FROM GLYPHMAP?
// i think there is a way to split the Canvas from this.
// 
// vague idea in my head says we can use the vertex data as the source of truth.
// simply create interface functions for reading/modifying it
// 
// for example, if we index every 4th vertex, we would have the exact 4 floats needed.
func (gly *GlyphMap) InitializeCanvas() {

	cellCount := gly.Width*gly.Height
	if cellCount <= 0 {
		rl.TraceLog(rl.LogWarning, "Trying to initialize zero space canvas!")
		return
	}
	if gly.Canvas.VaoId > 0 {
		rl.TraceLog(rl.LogWarning, "Trying to reupload a Canvas!")
		return
	}


	gly.Canvas.Transform = rl.MatrixIdentity()

	// Load Material (hard coded because im lazy)
	if gly.Canvas.Material.Shader.ID == 0 || gly.Canvas.Material.Texture.ID == 0 {
		gly.Canvas.Material = LoadCanvasMaterial("basic.vs", "basic.fs", "cp437_12x12.png")
	}

	// glsl errors can nuke the program
	if rl.IsShaderValid(gly.Canvas.Material.Shader) == false {
		rl.TraceLog(rl.LogWarning, "Shader not valid, exiting canvas initialization...")
		return
	}

	// Vertex data is generated/loaded depending on what you had in the GlyphMap
	vertexCount := cellCount * 4
	triangleCount := cellCount * 2

	gly.Canvas.Position = make([]float32, vertexCount*3)
	gly.Canvas.Indices = make([]uint16, triangleCount*3)

	// Initial geometry generation
	px := float32(FontSize)
	for i := 0; i < cellCount; i++ {
		x := float32(i % gly.Width)
		y := float32(i / gly.Width)
		verts := gly.Canvas.Position[i*12:i*12+12]
		index := gly.Canvas.Indices[i*6:i*6+6]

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

		index[0] = uint16(i)*4 + 0
		index[1] = uint16(i)*4 + 2
		index[2] = uint16(i)*4 + 1
		index[3] = uint16(i)*4 + 1
		index[4] = uint16(i)*4 + 2
		index[5] = uint16(i)*4 + 3
	}

	// Load Uvs
	if len(gly.Glyph) != cellCount {
		gly.Glyph = make([]uint32, cellCount)
	}
	gly.Canvas.Uv = make([]float32, cellCount*4*2)
	gly.CopyToCanvas(AttribUv)

	// Load foreground color
	if len(gly.Fg) != cellCount {
		gly.Fg = make([]GlyphColor, cellCount)
		for i := 0; i < cellCount; i++ {
			gly.Fg[i] = GlyphColor{255, 255, 255, 255}
		}
	}
	gly.Canvas.Fg = make([]float32, cellCount*4*4)
	gly.CopyToCanvas(AttribFg)

	// Load background color
	if len(gly.Bg) != cellCount {
		gly.Bg = make([]GlyphColor, cellCount)
		for i := 0; i < cellCount; i++ {
			gly.Bg[i] = GlyphColor{0, 0, 0, 255}
		}
	}
	gly.Canvas.Bg = make([]float32, cellCount*4*4)
	gly.CopyToCanvas(AttribBg)

	// Create VAO
	gly.Canvas.VaoId = rl.LoadVertexArray()
	rl.EnableVertexArray(gly.Canvas.VaoId)

	// Upload Position
	posBuffer := unsafe.Pointer(&gly.Canvas.Position[0])
	posSize := unsafe.Sizeof(gly.Canvas.Position[0])*uintptr(3*vertexCount)
	gly.Canvas.VboId[VboPos] = uint32(C.rlLoadVertexBuffer(posBuffer, C.int(posSize), false))
	C.rlSetVertexAttribute(AttribPos, 3, C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(AttribPos)
	
	// Upload Uv
	uvBuffer := unsafe.Pointer(&gly.Canvas.Uv[0])
	uvSize := unsafe.Sizeof(gly.Canvas.Uv[0])*uintptr(2*vertexCount)
	gly.Canvas.VboId[VboUv] = uint32(C.rlLoadVertexBuffer(uvBuffer, C.int(uvSize), true))
	C.rlSetVertexAttribute(AttribUv, 2, C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(AttribUv)

	// Upload Fg
	fgBuffer := unsafe.Pointer(&gly.Canvas.Fg[0])
	fgSize := unsafe.Sizeof(gly.Canvas.Fg[0])*uintptr(4*vertexCount)
	gly.Canvas.VboId[VboFg] = uint32(C.rlLoadVertexBuffer(fgBuffer, C.int(fgSize), true))
	C.rlSetVertexAttribute(AttribFg, 4, C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(AttribFg)

	// Upload Bg
	bgBuffer := unsafe.Pointer(&gly.Canvas.Bg[0])
	bgSize := unsafe.Sizeof(gly.Canvas.Bg[0])*uintptr(4*vertexCount)
	gly.Canvas.VboId[VboBg] = uint32(C.rlLoadVertexBuffer(bgBuffer, C.int(bgSize), true))
	C.rlSetVertexAttribute(AttribBg, 4, C.RL_FLOAT, false, 0, 0)
	C.rlEnableVertexAttribute(AttribBg)

	// Upload Indices
	indBuffer := unsafe.Pointer(&gly.Canvas.Indices[0])
	indSize := unsafe.Sizeof(gly.Canvas.Indices[0])*uintptr(3*triangleCount)
	gly.Canvas.VboId[VboInd] = uint32(C.rlLoadVertexBufferElement(indBuffer, C.int(indSize), false))

	rl.DisableVertexArray()
}

//TODO this is definitely not UP to DATE
/*
func (c *Canvas) UpdateTile(x, y int, glyph int32, col rl.Color) {
	// avoid fuckery
	if x >= c.Width || x < 0 || y >= c.Height || y < 0 {
		return
	}

	mapSlice := unsafe.Slice(c.Material.Maps, rl.MaxMaterialMaps)
	texWidth := float32(mapSlice[rl.MapAlbedo].Texture.Width)
	texHeight := float32(mapSlice[rl.MapAlbedo].Texture.Height)

	rows := int32(texWidth) / FontSize 
	xOff := float32((glyph % rows) * FontSize)
	yOff := float32((glyph / rows) * FontSize)

	// obtain slices
	index := x + y*c.Width
	texes := c.Texcoords[index*8:index*8+8]
	color := c.Colors[index*16:index*16+16]

	texes[0] = xOff/texWidth  // top-left
	texes[1] = yOff/texHeight

	texes[2] = (xOff+float32(FontSize))/texWidth  // top-right
	texes[3] = yOff/texHeight
	
	texes[4] = xOff/texWidth  // bottom-left
	texes[5] = (yOff+float32(FontSize))/texHeight

	texes[6] = (xOff+float32(FontSize))/texWidth  // bottom-right
	texes[7] = (yOff+float32(FontSize))/texHeight

	color[ 0] = col.R
	color[ 1] = col.G
	color[ 2] = col.B
	color[ 3] = col.A

	color[ 4] = col.R
	color[ 5] = col.G
	color[ 6] = col.B
	color[ 7] = col.A

	color[ 8] = col.R
	color[ 9] = col.G
	color[10] = col.B
	color[11] = col.A

	color[12] = col.R
	color[13] = col.G
	color[14] = col.B
	color[15] = col.A

	return
}


func (c *Canvas) UpdateBuffers() {
	texcoordSize := int(unsafe.Sizeof(c.Texcoords[0]))*len(c.Texcoords)
	texcoordBytes := unsafe.Slice((*byte)(unsafe.Pointer(&c.Texcoords[0])), texcoordSize)
	rl.UpdateMeshBuffer(c.Mesh, VboIdTexcoords, texcoordBytes, 0)

	colorSize := int(unsafe.Sizeof(c.Colors[0]))*len(c.Colors)
	colorBytes := unsafe.Slice((*byte)(unsafe.Pointer(&c.Colors[0])), colorSize)
	rl.UpdateMeshBuffer(c.Mesh, VboIdColor, colorBytes, 0)
}

// :FORBIDDEN CODE: MAX STOP WRITING THIS!!!
// unsigned int rlLoadVertexBuffer(const void *buffer, int size, bool dynamic);
// i think it's totally fine to treat void pointers like this:
// unsafe.Pointer(&data[0])

func LoadVertexBuffer(buffer []byte, dynamic bool) uint32 {
	cBuffer := unsafe.Pointer(buffer)
	cLength := len(buffer)
	vbo := uint32(C.rlLoadVertexBuffer(cBuffer, cLength, dynamic))
}

func SetVertexAttribute(index uint32, compSize, compType int32, normalized bool, stride int32, offset int32) {
	C.rlSetVertexAttribute(unsigned int index, int compSize, int type, bool normalized, int stride, int offset);
	C.rlEnableVertexAttribute(vbo)
}
*/
