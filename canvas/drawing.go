// Tooling for drawing on the Canvas.
package canvas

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
		dest = c.Fg[index*16:index*16 + 16]
	} else {
		dest = c.Bg[index*16:index*16 + 16]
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
	colA := float32(color[3])/255.0

	for i := 0; i < vertexCount; i++ {
		buffer[i*4 + 0] = colR
		buffer[i*4 + 1] = colG
		buffer[i*4 + 2] = colB
		buffer[i*4 + 3] = colA
	}
	return
}
////////////////////////////
////// TEXT FUNCTIONS //////
////////////////////////////
func (c *Canvas) WriteText(text string, x, y int) {
	for i, char := range text {
		c.WriteUv(int(char), x+i, y)
	}
}

////////////////////////////// These functions more or less just copy memory.
////// MEMORY FUNCTIONS ////// Encode functions expect data serialized.
//////////////////////////////

// TODO should encode functions validate the canvas before drawing?
// only so much that it avoids a crash yeah?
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
// this is because xp format doesn't store alpha. why waste bytes?
func (c *Canvas) EncodeColorData(color []uint8) {
	if len(color) != c.CellCount*6 {
		return
	}
	for i := 0; i < c.CellCount; i++ {
		// TODO i want a lookup table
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
