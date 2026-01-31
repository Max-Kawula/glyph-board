// some terms that just popped into my head
// encode: glyph []int, fG, bG []uint8 >>> uv, fg, bg []float32
// copy :         uv, fg, bg []float32 >>> uv, fg, bg []float32

// MAJOR TODO:
//  - Create functions to validate Canvas and Brush types
package canvas

import (
	"errors"
)

const (
	ColorFg = 0
	ColorBg = 1
)

type GlyphBox struct {
	x0, y0, x1, y1 float32
}

type FloatColor struct {
	R, G, B, A float32
}

// Canvas covers both CanvasMesh and Clip
type Canvas struct {
	Width, Height int
	CellCount int
	Pos []float32
	Uv, Fg, Bg []float32
	Ind []uint16
	Brsh *Brush
}

type Brush struct {
	FontW, FontH int
	ImgW, ImgH int
	Row, Col int
	ImagePath string
	Table []GlyphBox
}

////////////////////////////////////////////
////// CANVAS GENERATION / VALIDATION //////
////////////////////////////////////////////
func GeneratePosition(width, height int, fontW, fontH int) (position []float32) {

	cellCount := width*height
	vertexCount := cellCount * 4

	if cellCount <= 0 {
		return
	}

	position = make([]float32, vertexCount*3)

	// Generate vertices
	px := float32(fontW)
	for i := 0; i < cellCount; i++ {
		x := float32(i % width)
		y := float32(i / width)

		// TODO generate mesh with no Z offset
		// a.k.a. use a view matrix

		// top-left
		position[i*12 + 0] = x*px
		position[i*12 + 1] = -y*px
		position[i*12 + 2] = -1.0
		// top-right
		position[i*12 + 3] = x*px + px
		position[i*12 + 4] = -y*px
		position[i*12 + 5] = -1.0
		// bottom-left
		position[i*12 + 6] = x*px
		position[i*12 + 7] = -y*px - px
		position[i*12 + 8] = -1.0
		// bottom-right
		position[i*12 +  9] = x*px + px
		position[i*12 + 10] = -y*px - px
		position[i*12 + 11] = -1.0
	}
	return 
}

func GenerateIndices(width, height int) (indices []uint16) {

	cellCount := width*height
	triangleCount := cellCount * 2

	if cellCount <= 0 {
		return
	}

	indices = make([]uint16, triangleCount*3)

	// Generate indices
	for i := 0; i < cellCount; i++ {

		// top-left
		indices[i*6 + 0] = uint16(i)*4 + 0
		indices[i*6 + 1] = uint16(i)*4 + 2
		indices[i*6 + 2] = uint16(i)*4 + 1
		// bottom-right
		indices[i*6 + 3] = uint16(i)*4 + 1
		indices[i*6 + 4] = uint16(i)*4 + 2
		indices[i*6 + 5] = uint16(i)*4 + 3

	}
	return
}

func (c *Canvas) Validate(checkBuffer bool) (err error) {
	if c.Width < 1 || c.Height < 1 {
		err = errors.New("Canvas dimensions cannot be lower than 1x1.")
		return
	}
	if c.Width*c.Height != c.CellCount {
		err = errors.New("Canvas dimensions do not match cell count.")
		return
	}
	if c.Brsh == nil {
		err = errors.New("Brush is not initialized.")
		return
	}
	// TODO insert check for path?
	if !checkBuffer {
		return
	}
	if len(c.Pos) != c.CellCount*4*3 {
		err = errors.New("Position buffer size is invalid.")
		return
	}
	if len(c.Uv) != c.CellCount*4*2 {
		err = errors.New("Uv buffer size is invalid.")
		return
	}
	if len(c.Fg) != c.CellCount*4*4 {
		err = errors.New("Fg buffer size is invalid.")
		return
	}
	if len(c.Bg) != c.CellCount*4*4 {
		err = errors.New("Fg buffer size is invalid.")
		return
	}
	if len(c.Ind) != c.CellCount*2*3 {
		err = errors.New("Index element buffer size is invalid.")
		return
	}
	return
}

func (c *Canvas) Initialize() {
	if c.Brsh == nil {
		return
	}

	if c.Width < 0 || c.Height < 0 {
		return
	}
	c.Pos = GeneratePosition(c.Width, c.Height, c.Brsh.FontW, c.Brsh.FontH)
	c.Uv = make([]float32, c.CellCount*4*2)
	c.Fg = make([]float32, c.CellCount*4*4)
	c.Bg = make([]float32, c.CellCount*4*4)
	c.Ind = GenerateIndices(c.Width, c.Height)

	c.ClearUv(0)
	c.ClearColor([4]uint8{255,255,255,255}, 0)
	c.ClearColor([4]uint8{  0,  0,  0,255}, 1)
	return
}

func (b *Brush) Validate(checkTable bool) (err error) {
	if b.FontW < 2 || b.FontH < 2 {
		err = errors.New("Font Size cannot be lower than 4x4.")
		return
	}
	if b.ImgW < b.FontW || b.ImgH < b.FontH {
		err = errors.New("Font image dimensions cannot be lower than font dimensions")
		return
	}
	// maybe we should check with modulo for remainders?
	if b.ImgW/b.FontW != b.Row || b.ImgH/b.FontH != b.Col {
		err = errors.New("Row and/or column count is invalid.")
		return
	}
	if len(b.Table) != b.Row*b.Col && checkTable {
		err = errors.New("Table size does not match the value of row*column")
		return
	}
	return
}

func (b *Brush) Initialize() {
	glyphCount := b.Row*b.Col

	// FIXME validate will check this, you can skip.
	// really, these checks should prevent a crash
	// validate will tell if it's ready for use.
	if b.ImgW % b.FontW != 0 || b.ImgH % b.FontH != 0 {
		return
	}

	if glyphCount < 1 {
		return
	}

	b.Table = make([]GlyphBox, glyphCount)
	for i := 0; i < glyphCount; i++ {

		var box GlyphBox

		x0 := (i % b.Row) * b.FontW
		y0 := (i / b.Row) * b.FontH
		x1 := x0 + b.FontW
		y1 := y0 + b.FontH

		// pixel space to uv space
		box.x0 = float32(x0) / float32(b.ImgW)
		box.y0 = float32(y0) / float32(b.ImgH)
		box.x1 = float32(x1) / float32(b.ImgW)
		box.y1 = float32(y1) / float32(b.ImgH)

		b.Table[i] = box
	}
	return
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

////////////////////////////
////// CANVAS DRAWING //////
////////////////////////////
func (c *Canvas) WriteUv(glyph int, x, y int) {

	box := c.Brsh.Table[glyph]
	index := CoordToIndex(x, y, c.Width, c.Height)
	if index == -1 {
		return
	}
	offset := index*8
 	c.Uv[offset + 0] = box.x0  // top-left
 	c.Uv[offset + 1] = box.y0 
 	c.Uv[offset + 2] = box.x1  // top-right
 	c.Uv[offset + 3] = box.y0 
 	c.Uv[offset + 4] = box.x0  // bottom-left
 	c.Uv[offset + 5] = box.y1 
 	c.Uv[offset + 6] = box.x1  // bottom-right
 	c.Uv[offset + 7] = box.y1 
	return
}

func (c *Canvas) ClearUv(glyph int) {

	box := c.Brsh.Table[glyph]

	for i := 0; i < c.CellCount; i++ {
		c.Uv[i*8 + 0] = box.x0  // top-left
		c.Uv[i*8 + 1] = box.y0 
		c.Uv[i*8 + 2] = box.x1  // top-right
		c.Uv[i*8 + 3] = box.y0 
		c.Uv[i*8 + 4] = box.x0  // bottom-left
		c.Uv[i*8 + 5] = box.y1 
		c.Uv[i*8 + 6] = box.x1  // bottom-right
		c.Uv[i*8 + 7] = box.y1 
	}
	return
}

func (c *Canvas) WriteColor(color [4]uint8, x, y int, field int) {
	var dest []float32
	index := CoordToIndex(x, y, c.Width, c.Height)
	if index == -1 {
		return
	}
	if field == ColorFg {
		dest = c.Fg[index:index + 16]
	} else {
		dest = c.Bg[index:index + 16]
	}
	WriteColorSlice(dest, color)
	return
}

func (c *Canvas) ClearColor(color [4]uint8, field int) {
	var dest []float32
	if field == ColorFg {
		dest = c.Fg
	} else {
		dest = c.Bg
	}
	WriteColorSlice(dest, color)
	return
}

func WriteColorSlice(buffer []float32, color [4]uint8) {
	vertexCount := len(buffer)/4
	if vertexCount % 4 != 0 {
		return
	}
	colR := float32(color[0])/255.0
	colG := float32(color[1])/255.0
	colB := float32(color[2])/255.0
	colA := float32(1.0)

	for i := 0; i < vertexCount; i++ {
		buffer[i*4 + 0] = colR
		buffer[i*4 + 1] = colG
		buffer[i*4 + 2] = colB
		buffer[i*4 + 3] = colA
	}
	return
}

/////////////////////////////
////// CANVAS ENCODING //////
/////////////////////////////
func (c *Canvas) EncodeUvData(glyph []int) {
	if len(glyph) != c.CellCount {
		return
	}
	maxGlyph := len(c.Brsh.Table)
	for i := 0; i < c.CellCount; i++ {
		g := glyph[i]
		if g > maxGlyph {
			continue
		}
		box := c.Brsh.Table[g]
		c.Uv[i*8 + 0] = box.x0  // top-left
		c.Uv[i*8 + 1] = box.y0 
		c.Uv[i*8 + 2] = box.x1  // top-right
		c.Uv[i*8 + 3] = box.y0 
		c.Uv[i*8 + 4] = box.x0  // bottom-left
		c.Uv[i*8 + 5] = box.y1 
		c.Uv[i*8 + 6] = box.x1  // bottom-right
		c.Uv[i*8 + 7] = box.y1 
	}
}

// data is serialized like fgR, fgG, fgB, bgR, bgG, bgB, ...
// it is not common for color to be formatted like this.
// just for loading in color in one stream.
func (c *Canvas) EncodeColorData(color []uint8) {
	if len(color) != c.CellCount*6 {
		return
	}
	for i := 0; i < c.CellCount; i++ {
		fR := float32(color[i*6 + 0])/255.0; bR := float32(color[i*6 + 3])/255.0;
		fG := float32(color[i*6 + 1])/255.0; bG := float32(color[i*6 + 4])/255.0;
		fB := float32(color[i*6 + 2])/255.0; bB := float32(color[i*6 + 5])/255.0;
		
		for j := 0; j < 4; j++ {
			c.Fg[i*16+j*4 + 0] = fR;  c.Bg[i*16+j*4 + 0] = bR
			c.Fg[i*16+j*4 + 1] = fG;  c.Bg[i*16+j*4 + 1] = bG
			c.Fg[i*16+j*4 + 2] = fB;  c.Bg[i*16+j*4 + 2] = bB
			c.Fg[i*16+j*4 + 3] = 1.0; c.Bg[i*16+j*4 + 3] = 1.0
		}
	}
	return
}

		

func CanvasCopy(src, dst Canvas, x, y int) {

	cellCount := src.Width*src.Height
	for i := 0; i < cellCount; i++ {
		srcX := i % src.Width + x
		srcY := i / src.Width + y

		destIndex := CoordToIndex(srcX, srcY, dst.Width, dst.Height)
		if destIndex == -1 {
			continue
		}

		for j := 0; j < 8; j++ {
			dst.Uv[destIndex*8 + j] = src.Uv[i*8 + j]
		}
		for j := 0; j < 16; j++ {
			dst.Fg[destIndex*16 + j] = src.Fg[i*16 + j]
		}
		for j := 0; j < 16; j++ {
			dst.Bg[destIndex*16 + j] = src.Bg[i*16 + j]
		}
	}
}

