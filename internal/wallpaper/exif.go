package wallpaper

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"image"
	"io"
	"os"
)

// maxExifScan limits the header bytes that the EXIF search reads. EXIF data
// is near the start of a JPEG file.
const maxExifScan = 1 << 20

// exifHeader starts an APP1 payload that has EXIF data.
const exifHeader = "Exif\x00\x00"

// Orientation returns the EXIF orientation of the JPEG file at path, from 1 to
// 8. It returns 1 for a file of another type, a file without the tag, damaged
// EXIF data and a file that it cannot read. The content decides the type, not
// the file name.
//
// DecodeImage ignores this tag, so that the extracted palette does not depend
// on it. Code that shows the image turns its downscaled copy with
// applyOrientation.
func Orientation(path string) int {
	// An open of a FIFO blocks, so read regular files only.
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return 1
	}
	f, err := os.Open(path)
	if err != nil {
		return 1
	}
	defer f.Close()
	return readJPEGOrientation(f)
}

// readJPEGOrientation reads the segments before the image data of a JPEG
// stream and returns the orientation of the first usable EXIF segment.
func readJPEGOrientation(r io.Reader) int {
	br := bufio.NewReader(io.LimitReader(r, maxExifScan))
	var word [2]byte
	if _, err := io.ReadFull(br, word[:]); err != nil || word != [2]byte{0xFF, 0xD8} {
		return 1
	}
	for {
		marker, err := br.ReadByte()
		if err != nil || marker != 0xFF {
			return 1
		}
		for marker == 0xFF { // A marker can have fill bytes before it.
			if marker, err = br.ReadByte(); err != nil {
				return 1
			}
		}
		switch {
		case marker == 0x01 || marker >= 0xD0 && marker <= 0xD8:
			continue // These markers have no length.
		case marker == 0xD9 || marker == 0xDA:
			return 1 // End of the headers.
		}
		if _, err := io.ReadFull(br, word[:]); err != nil {
			return 1
		}
		size := int(binary.BigEndian.Uint16(word[:])) - 2
		if size < 0 {
			return 1
		}
		if marker != 0xE1 {
			if _, err := br.Discard(size); err != nil {
				return 1
			}
			continue
		}
		// The tag is usually near the start of the segment. Read the full
		// segment only when the first part is EXIF data without the tag.
		head, err := br.Peek(min(size, br.Size()))
		if err != nil {
			return 1
		}
		orientation := parseExifOrientation(head)
		if orientation == 0 && size > len(head) && bytes.HasPrefix(head, []byte(exifHeader)) {
			app1 := make([]byte, size) // At most 65533 bytes.
			if _, err := io.ReadFull(br, app1); err != nil {
				return 1
			}
			orientation, size = parseExifOrientation(app1), 0
		}
		if orientation != 0 {
			return orientation
		}
		// XMP also uses APP1, so continue after a segment without the tag.
		if _, err := br.Discard(size); err != nil {
			return 1
		}
	}
}

// parseExifOrientation returns the orientation tag of an APP1 payload, or 0
// when the payload is not EXIF data or has no valid tag.
func parseExifOrientation(app1 []byte) int {
	if len(app1) < 14 || !bytes.HasPrefix(app1, []byte(exifHeader)) {
		return 0
	}
	tiff := app1[6:]
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return 0
	}
	// Compare in uint64, so a large offset cannot overflow int.
	offset := uint64(order.Uint32(tiff[4:8]))
	if offset < 8 || offset+2 > uint64(len(tiff)) {
		return 0
	}
	count := int(order.Uint16(tiff[offset:]))
	entries := tiff[offset+2:]
	for ; count > 0 && len(entries) >= 12; count, entries = count-1, entries[12:] {
		// Tag 0x0112 is Orientation. Type 3 is SHORT.
		if order.Uint16(entries) != 0x0112 || order.Uint16(entries[2:]) != 3 || order.Uint32(entries[4:]) != 1 {
			continue
		}
		if value := int(order.Uint16(entries[8:])); value >= 1 && value <= 8 {
			return value
		}
		return 0
	}
	return 0
}

// applyOrientation returns src as the EXIF orientation shows it. Orientations
// 5 to 8 swap the width and the height. It returns src for orientation 1 and
// for values out of range.
func applyOrientation(src *image.RGBA, orientation int) *image.RGBA {
	if orientation < 2 || orientation > 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dstW, dstH := w, h
	if orientation >= 5 {
		dstW, dstH = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch orientation {
			case 2: // Mirror left to right.
				dx, dy = w-1-x, y
			case 3: // Turn 180 degrees.
				dx, dy = w-1-x, h-1-y
			case 4: // Mirror top to bottom.
				dx, dy = x, h-1-y
			case 5: // Transpose.
				dx, dy = y, x
			case 6: // Turn 90 degrees clockwise.
				dx, dy = h-1-y, x
			case 7: // Transverse.
				dx, dy = h-1-y, w-1-x
			case 8: // Turn 90 degrees counterclockwise.
				dx, dy = y, w-1-x
			}
			copy(dst.Pix[dst.PixOffset(dx, dy):][:4], src.Pix[src.PixOffset(b.Min.X+x, b.Min.Y+y):][:4])
		}
	}
	return dst
}
