package screenimage

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"math"
)

// Go's encoders do not store the resolution, which print shops need, so the
// functions in this file add it.

// EncodeJPEG encodes a picture as a JPEG file that records its resolution in
// pixels per inch.
func EncodeJPEG(picture image.Image, dpi float64) ([]byte, error) {
	var data bytes.Buffer
	if err := jpeg.Encode(&data, picture, &jpeg.Options{Quality: 93}); err != nil {
		return nil, err
	}
	// The JFIF segment follows the 2 bytes that start the file: the version is
	// 1.1, the unit is 1 for pixels per inch, and there is no thumbnail.
	segment := []byte{0xff, 0xe0, 0, 16, 'J', 'F', 'I', 'F', 0, 1, 1, 1}
	perInch := uint16(math.Round(dpi))
	segment = binary.BigEndian.AppendUint16(segment, perInch)
	segment = binary.BigEndian.AppendUint16(segment, perInch)
	segment = append(segment, 0, 0)
	return insert(data.Bytes(), 2, segment), nil
}

// EncodePNG encodes a picture as a PNG file that records its resolution in pixels
// per inch.
func EncodePNG(picture image.Image, dpi float64) ([]byte, error) {
	var data bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&data, picture); err != nil {
		return nil, err
	}
	return WithResolution(data.Bytes(), dpi), nil
}

// WithResolution returns a PNG file that does not record its resolution with the
// resolution in pixels per inch.
func WithResolution(file []byte, dpi float64) []byte {
	// The pHYs chunk follows the signature and the IHDR chunk. The unit is 1 for
	// pixels per meter.
	perMeter := uint32(math.Round(dpi / 0.0254))
	chunk := []byte("pHYs")
	chunk = binary.BigEndian.AppendUint32(chunk, perMeter)
	chunk = binary.BigEndian.AppendUint32(chunk, perMeter)
	chunk = append(chunk, 1)
	length := binary.BigEndian.AppendUint32(nil, uint32(len(chunk)-4))
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk))
	return insert(file, 8+25, append(length, chunk...))
}

// insert returns data with part inserted at the position at.
func insert(data []byte, at int, part []byte) []byte {
	result := make([]byte, 0, len(data)+len(part))
	result = append(result, data[:at]...)
	result = append(result, part...)
	return append(result, data[at:]...)
}
