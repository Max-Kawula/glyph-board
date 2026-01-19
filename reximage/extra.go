// modified version for just my engine

package reximage

import (
	"compress/gzip"
	"encoding/binary"
	"errors"
	"os"
	"strings"
)

func ImportLayer(path string, layerNo int) (image ImageData, err error) {
	image = ImageData{}

	if layerNo < 1 || layerNo > 9 {
		err = errors.New("Layer selection invalid.")
	}

	if !strings.HasSuffix(path, ".xp") {
		err = errors.New("File is not an XP image.")
		return
	}

	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	//xp data is gzipped
	data, err := gzip.NewReader(f)
	if err != nil {
		return
	}
	defer data.Close()

	//read rexpaint version num and the number of layers
	var version int32
	var numLayers uint32
	err = binary.Read(data, binary.LittleEndian, &version)
	err = binary.Read(data, binary.LittleEndian, &numLayers)
	if int(numLayers) < layerNo {
		err = errors.New("Layer selection not present.")
	}
	if err != nil {
		return
	}


	//read into the first layer so we can get the image dimensions and initialize cell data
	var w, h uint32
	err = binary.Read(data, binary.LittleEndian, &w)
	err = binary.Read(data, binary.LittleEndian, &h)
	if err != nil {
		return
	}

	image.Init(int(w), int(h))

	//read layers, painting from lowest layer to highest
	for layer := range int(numLayers) {
		if layer != 0 {
			//if reading subsequent layers, throw away the dimension bytes since we've already read them before
			err = binary.Read(data, binary.LittleEndian, &w)
			err = binary.Read(data, binary.LittleEndian, &h)
		}

		if layer != layerNo - 1 {
			// gzip requires we read the bytes in order so i just waste them.
			for _ = range image.Width * image.Height {
				discard := CellData{}
				err = binary.Read(data, binary.LittleEndian, &discard)
				if err != nil {
					return
				}
			}
			continue
		}

		for i := range image.Width * image.Height {
			//read bytes for each cell.
			c := CellData{}
			err = binary.Read(data, binary.LittleEndian, &c)
			if err != nil {
				return
			}

			//skip drawing this cell if bgcolour = (255, 0, 255), which rexpaints uses to indicate undrawn cells
			if c.Undrawn() {
				continue
			}

			//xp images are encoded in the totally insane column-major order for some reason, we correct that here
			//(sorry Kyzrati, gotta put my foot down on this one)
			image.SetCell(i/image.Height, i%image.Height, c)
		}
		return
	}
	return
}
