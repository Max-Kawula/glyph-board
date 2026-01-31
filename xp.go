// Code is based on the reximage library by Benjamin Nicholls.
// https://github.com/BenNicholls/reximage
//
// Copyright 2025 Benjamin Nicholls
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of
// this software and associated documentation files (the “Software”), to deal
// in the Software without restriction, including without limitation the rights to
// use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
// of the Software, and to permit persons to whom the Software is furnished to do
// so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package main

import (
	"compress/gzip"
	"encoding/binary"
	"errors"
	"os"
)

type XpLayer struct {
	Width, Height int
	Glyph []int
	Color []uint8
}

type xpCell struct {
	Glyph uint32
	Color [6]uint8
}

func ImportXp(xp string) (layer []XpLayer, err error) {
	// Open file
	f, err := os.Open(xp)
	if err != nil {
		return
	}
	defer f.Close()

	// Decompress gzip format
	data, err := gzip.NewReader(f)
	if err != nil {
		return
	}
	defer data.Close()

	// Read header
	var version, numLayers int32
	err = binary.Read(data, binary.LittleEndian, &version)
	err = binary.Read(data, binary.LittleEndian, &numLayers)
	if err != nil {
		return
	}

	if version != -1 {
		err = errors.New("Version number invalid.")
		return
	}
	if numLayers < 1 {
		err = errors.New("Layer count invalid.")
		return
	}

	layer = make([]XpLayer, numLayers)
	for i := 0; i < int(numLayers); i++ {
		var w, h int32
		err = binary.Read(data, binary.LittleEndian, &w)
		err = binary.Read(data, binary.LittleEndian, &h)
		layer[i].Width = int(w)
		layer[i].Height = int(h)
		layer[i].Glyph = make([]int, w*h)
		layer[i].Color = make([]uint8, w*h*6)
		for j := 0; j < int(w*h); j++ {
			cell := xpCell{}
			err = binary.Read(data, binary.LittleEndian, &cell)
			if err != nil {
				return
			}
			// xp is written in Col-Major order
			// convert to Row-Major
			index := (j/int(h))+((j%int(h))*int(w))

			layer[i].Glyph[index] = int(cell.Glyph)
			layer[i].Color[index*6 + 0] = cell.Color[0]
			layer[i].Color[index*6 + 1] = cell.Color[1]
			layer[i].Color[index*6 + 2] = cell.Color[2]
			layer[i].Color[index*6 + 3] = cell.Color[3]
			layer[i].Color[index*6 + 4] = cell.Color[4]
			layer[i].Color[index*6 + 5] = cell.Color[5]
		}
	}
	return
}
// for your reference from manual.txt:
//	#-----xp format version (32)
// 	A-----number of layers (32)
// 	 /----image width (32)
// 	 |    image height (32)
// 	 |  /-ASCII code (32) (little-endian!)
// 	B|  | foreground color red (8)
// 	 |  | foreground color green (8)
// 	 |  | foreground color blue (8)
// 	 | C| background color red (8)
// 	 |  | background color green (8)
// 	 \--\-background color blue (8)



