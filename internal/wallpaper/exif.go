package wallpaper

import (
	"encoding/binary"
	"image"
	"io"
)

// readJPEGOrientation returns the EXIF Orientation tag (1..8) for a JPEG stream,
// or 1 when absent/unrecognized. It only reads APP1 headers before SOS.
func readJPEGOrientation(r io.ReadSeeker) int {
	var soi [2]byte
	if _, err := io.ReadFull(r, soi[:]); err != nil || soi[0] != 0xFF || soi[1] != 0xD8 {
		return 1
	}
	for {
		var marker [2]byte
		if _, err := io.ReadFull(r, marker[:]); err != nil {
			return 1
		}
		for marker[0] == 0xFF && marker[1] == 0xFF {
			var b [1]byte
			if _, err := io.ReadFull(r, b[:]); err != nil {
				return 1
			}
			marker[1] = b[0]
		}
		if marker[0] != 0xFF {
			return 1
		}
		// SOS / EOI: stop scanning headers.
		if marker[1] == 0xDA || marker[1] == 0xD9 {
			return 1
		}
		var lenBuf [2]byte
		if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
			return 1
		}
		segLen := int(binary.BigEndian.Uint16(lenBuf[:])) - 2
		if segLen < 0 {
			return 1
		}
		if marker[1] == 0xE1 && segLen >= 14 && segLen <= 128*1024 {
			data := make([]byte, segLen)
			if _, err := io.ReadFull(r, data); err != nil {
				return 1
			}
			if orient := parseExifOrientation(data); orient >= 1 && orient <= 8 {
				return orient
			}
			continue
		}
		if _, err := r.Seek(int64(segLen), io.SeekCurrent); err != nil {
			return 1
		}
	}
}

// parseExifOrientation extracts the EXIF Orientation tag (1..8) from an APP1
// payload, returning 0 when the segment is not an EXIF header or lacks a valid
// orientation tag so callers can keep scanning subsequent APP1 segments (e.g.
// when an XMP APP1 block precedes EXIF).
func parseExifOrientation(app1 []byte) int {
	if len(app1) < 14 || string(app1[:6]) != "Exif\x00\x00" {
		return 0
	}
	tiff := app1[6:]
	var bo binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 0
	}
	if bo.Uint16(tiff[2:4]) != 42 {
		return 0
	}
	ifdOff := int(bo.Uint32(tiff[4:8]))
	if ifdOff < 8 || ifdOff+2 > len(tiff) {
		return 0
	}
	count := int(bo.Uint16(tiff[ifdOff : ifdOff+2]))
	pos := ifdOff + 2
	for i := 0; i < count && pos+12 <= len(tiff); i, pos = i+1, pos+12 {
		tag := bo.Uint16(tiff[pos : pos+2])
		typ := bo.Uint16(tiff[pos+2 : pos+4])
		cnt := bo.Uint32(tiff[pos+4 : pos+8])
		if tag == 0x0112 && typ == 3 && cnt >= 1 {
			v := int(bo.Uint16(tiff[pos+8 : pos+10]))
			if v >= 1 && v <= 8 {
				return v
			}
			return 0
		}
	}
	return 0
}

// applyOrientation transforms an image according to EXIF Orientation (1..8).
func applyOrientation(src image.Image, orient int) image.Image {
	if orient <= 1 || orient > 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return src
	}
	dstW, dstH := w, h
	if orient >= 5 && orient <= 8 {
		dstW, dstH = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch orient {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}
