package screencmd

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"path/filepath"
	"strings"
)

// encoderFor returns the function that encodes a picture for a file name. Go's
// encoders do not store the resolution, which print shops need, so each function
// adds it.
func encoderFor(name string) (func(picture image.Image, dpi int) ([]byte, error), error) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return encodeJPEG, nil
	case ".png":
		return encodePNG, nil
	}
	return nil, fmt.Errorf("the name of the output file must end in .jpg or .png, not %q", filepath.Ext(name))
}

func encodeJPEG(picture image.Image, dpi int) ([]byte, error) {
	var data bytes.Buffer
	if err := jpeg.Encode(&data, picture, &jpeg.Options{Quality: 93}); err != nil {
		return nil, err
	}
	// The JFIF segment follows the 2 bytes that start the file: the version is
	// 1.1, the unit is 1 for pixels per inch, and there is no thumbnail.
	segment := []byte{0xff, 0xe0, 0, 16, 'J', 'F', 'I', 'F', 0, 1, 1, 1}
	segment = binary.BigEndian.AppendUint16(segment, uint16(dpi))
	segment = binary.BigEndian.AppendUint16(segment, uint16(dpi))
	segment = append(segment, 0, 0)
	return insert(data.Bytes(), 2, segment), nil
}

func encodePNG(picture image.Image, dpi int) ([]byte, error) {
	var data bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&data, picture); err != nil {
		return nil, err
	}
	// The pHYs chunk follows the signature and the IHDR chunk. The unit is 1 for
	// pixels per meter.
	perMeter := uint32(math.Round(float64(dpi) / 0.0254))
	chunk := []byte("pHYs")
	chunk = binary.BigEndian.AppendUint32(chunk, perMeter)
	chunk = binary.BigEndian.AppendUint32(chunk, perMeter)
	chunk = append(chunk, 1)
	length := binary.BigEndian.AppendUint32(nil, uint32(len(chunk)-4))
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk))
	return insert(data.Bytes(), 8+25, append(length, chunk...)), nil
}

// insert returns data with part inserted at the position at.
func insert(data []byte, at int, part []byte) []byte {
	result := make([]byte, 0, len(data)+len(part))
	result = append(result, data[:at]...)
	result = append(result, part...)
	return append(result, data[at:]...)
}
