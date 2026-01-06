package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"unsafe"
)

const (
	VboIdPosition = iota
	VboIdTexcoords
	VboIdNormals
	VboIdColor
)

// Go is making me keep track of shit
// essentially, for me to update a buffer, i need a decent reference
type Canvas struct {
	Width, Height int
	Mesh rl.Mesh // basically the 'interface' for raylib
	Vertices []float32
	Texcoords []float32
	Colors []uint8
	Indices []uint16
	Material rl.Material
	OrthoLoc int32
	ViewLoc int32
}

func (c *Canvas) LoadMat(textureFile, vsFile, fsFile string) {

	c.Material = rl.LoadMaterialDefault()

	c.Material.Shader = rl.LoadShader(vsFile, fsFile)
	if rl.IsShaderValid(c.Material.Shader) != true {
		// go goes crazy if this fails
		rl.TraceLog(rl.LogFatal, "Shader bad!!! Quitting!!!")
	}
	ortho := rl.MatrixOrtho(0.0, 960.0, -540, 0.0, 0.1, 2.0)
	projMatLoc := rl.GetShaderLocation(c.Material.Shader, "orthoMat")
	rl.SetShaderValueMatrix(c.Material.Shader, projMatLoc, ortho)

	matMaps := unsafe.Slice(c.Material.Maps, rl.MaxMaterialMaps)
	matMaps[rl.MapAlbedo].Texture = rl.LoadTexture(textureFile)

	return
}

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

func GenCanvas(width, height int) Canvas {
	var canvas Canvas
	canvas.Width = width
	canvas.Height = height

	vertexCount := width*height*4
	triangleCount := width*height*2
	px := float32(FontSize)// * FontScale

	canvas.Vertices = make([]float32, vertexCount*3)
	canvas.Texcoords = make([]float32, vertexCount*2)
	canvas.Colors = make([]uint8, vertexCount*4)
	canvas.Indices = make([]uint16, triangleCount*3)

	// INITIALIZATION
	for i, _ := range canvas.Colors {
		canvas.Colors[i] = 255
	}

	// the loop is hurting brain, but here is mheight
	for i := 0; i < width*height; i++ { // for each tile
		x := float32(i % width)
		y := float32(i / width)
		verts := canvas.Vertices[i*12:i*12+12]
		//texes := texCoords[i*8:i*8+8]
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

		// arbitraily selects the glyph 0x01
		//texes[0] = 12.0/192.0 // top-left
		//texes[1] =  0.0/192.0
		//texes[2] = 24.0/192.0 // top-right
		//texes[3] =  0.0/192.0             
		//texes[4] = 12.0/192.0 // bottom-left
		//texes[5] = 12.0/192.0
		//texes[6] = 24.0/192.0 // bottom-right
		//texes[7] = 12.0/192.0

		// my friend, winding order is CCW!
		index[0] = uint16(i)*4 + 0
		index[1] = uint16(i)*4 + 2
		index[2] = uint16(i)*4 + 1
		index[3] = uint16(i)*4 + 1
		index[4] = uint16(i)*4 + 2
		index[5] = uint16(i)*4 + 3
	}
	canvas.Mesh.VertexCount = int32(vertexCount)
	canvas.Mesh.TriangleCount = int32(triangleCount)
	canvas.Mesh.Vertices = &canvas.Vertices[0]
	canvas.Mesh.Texcoords = &canvas.Texcoords[0]
	canvas.Mesh.Colors = &canvas.Colors[0]
	canvas.Mesh.Indices = &canvas.Indices[0]
	return canvas
}

