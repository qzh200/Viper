//go:build ignore

// Command gen draws the Viper icon, writes assets/icon/viper.ico and the
// Windows resource object cmd/viperui/icon_windows_amd64.syso, which embeds
// the icon as resource ID 1 for Explorer, the taskbar and MyGo's window class.
//
// Run it from the repository root: go run assets/icon/gen.go
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

var iconSizes = []int{16, 24, 32, 48, 64, 128, 256}

const supersample = 4

func main() {
	images := make([][]byte, len(iconSizes))
	for i, size := range iconSizes {
		data, err := encodePNG(downsample(draw(size), size))
		if err != nil {
			log.Fatalf("encode %d: %v", size, err)
		}
		images[i] = data
	}

	if err := os.WriteFile("assets/icon/viper.ico", buildICO(images), 0o644); err != nil {
		log.Fatalf("write ico: %v", err)
	}
	resources, relocs := buildSyso(images)
	if err := os.WriteFile("cmd/viperui/icon_windows_amd64.syso", coff(resources, relocs), 0o644); err != nil {
		log.Fatalf("write syso: %v", err)
	}
}

// draw renders the icon at size*supersample pixels.
func draw(size int) *image.NRGBA {
	n := size * supersample
	img := image.NewNRGBA(image.Rect(0, 0, n, n))

	backgroundTop := color.NRGBA{R: 0x18, G: 0x25, B: 0x3d, A: 0xff}
	backgroundBottom := color.NRGBA{R: 0x07, G: 0x0b, B: 0x14, A: 0xff}
	border := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x14}
	accentStart := color.NRGBA{R: 0x2d, G: 0xf3, B: 0xc0, A: 0xff}
	accentEnd := color.NRGBA{R: 0x2a, G: 0xa8, B: 0xff, A: 0xff}

	radius, inset := 0.225, 0.014
	v := [][2]float64{
		{0.268, 0.286}, {0.418, 0.286}, {0.500, 0.612},
		{0.582, 0.286}, {0.732, 0.286},
		{0.584, 0.754}, {0.416, 0.754},
	}

	for y := range n {
		fy := (float64(y) + 0.5) / float64(n)
		for x := range n {
			fx := (float64(x) + 0.5) / float64(n)
			if !insideRoundedRect(fx, fy, 0, 0, 1, 1, radius) {
				continue
			}

			pixel := lerp(backgroundTop, backgroundBottom, fy*0.85+fx*0.15)
			if !insideRoundedRect(fx, fy, inset, inset, 1-inset, 1-inset, radius) {
				pixel = border
			}
			if pointInPolygon(fx, fy, v) {
				pixel = lerp(accentStart, accentEnd, clamp01((fx-0.26)/0.48))
			}
			img.SetNRGBA(x, y, pixel)
		}
	}
	return img
}

// downsample averages supersample×supersample blocks in premultiplied space.
func downsample(src *image.NRGBA, size int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	count := float64(supersample * supersample)
	for y := range size {
		for x := range size {
			var r, g, b, a float64
			for dy := range supersample {
				for dx := range supersample {
					c := src.NRGBAAt(x*supersample+dx, y*supersample+dy)
					alpha := float64(c.A) / 255
					r += float64(c.R) * alpha
					g += float64(c.G) * alpha
					b += float64(c.B) * alpha
					a += alpha
				}
			}
			if a == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(r / a)), G: uint8(math.Round(g / a)),
				B: uint8(math.Round(b / a)), A: uint8(math.Round(a / count * 255)),
			})
		}
	}
	return dst
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func insideRoundedRect(x, y, left, top, right, bottom, radius float64) bool {
	if x < left || x > right || y < top || y > bottom {
		return false
	}
	cx := math.Max(left+radius, math.Min(x, right-radius))
	cy := math.Max(top+radius, math.Min(y, bottom-radius))
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= radius*radius
}

func pointInPolygon(x, y float64, points [][2]float64) bool {
	inside := false
	for i, j := 0, len(points)-1; i < len(points); j, i = i, i+1 {
		xi, yi := points[i][0], points[i][1]
		xj, yj := points[j][0], points[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			inside = !inside
		}
	}
	return inside
}

func lerp(a, b color.NRGBA, t float64) color.NRGBA {
	t = clamp01(t)
	return color.NRGBA{
		R: uint8(math.Round(float64(a.R) + (float64(b.R)-float64(a.R))*t)),
		G: uint8(math.Round(float64(a.G) + (float64(b.G)-float64(a.G))*t)),
		B: uint8(math.Round(float64(a.B) + (float64(b.B)-float64(a.B))*t)),
		A: uint8(math.Round(float64(a.A) + (float64(b.A)-float64(a.A))*t)),
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// buildICO writes the ICO container with one PNG entry per size.
func buildICO(images [][]byte) []byte {
	var buf bytes.Buffer
	writeLittle(&buf, uint16(0), uint16(1), uint16(len(images)))
	offset := 6 + 16*len(images)
	for i, data := range images {
		dimension := byte(iconSizes[i])
		if iconSizes[i] == 256 {
			dimension = 0
		}
		writeLittle(&buf, dimension, dimension, byte(0), byte(0), uint16(1), uint16(32),
			uint32(len(data)), uint32(offset))
		offset += len(data)
	}
	for _, data := range images {
		buf.Write(data)
	}
	return buf.Bytes()
}

// buildSyso builds a COFF object with a .rsrc section holding the icon group
// (RT_GROUP_ICON, ID 1) and the images (RT_ICON, IDs 1..N), in the neutral
// language, so LoadIconW(instance, 1) finds them.
func buildSyso(images [][]byte) (resources []byte, relocOffsets []uint32) {
	type resource struct {
		data []byte
	}
	groups := []struct {
		id    uint32
		names []resource
	}{
		{3, func() []resource {
			list := make([]resource, 0, len(images))
			for _, data := range images {
				list = append(list, resource{data: data})
			}
			return list
		}()},
		{14, []resource{{data: groupIcon(images)}}},
	}

	offset := 16 + 8*len(groups)
	typeOffsets := make([]int, len(groups))
	for i, group := range groups {
		offset = align4(offset)
		typeOffsets[i] = offset
		offset += 16 + 8*len(group.names)
	}
	nameOffsets := make([][]int, len(groups))
	for i, group := range groups {
		nameOffsets[i] = make([]int, len(group.names))
		for j := range group.names {
			offset = align4(offset)
			nameOffsets[i][j] = offset
			offset += 16 + 8
		}
	}
	entryOffsets := make([][]int, len(groups))
	for i, group := range groups {
		entryOffsets[i] = make([]int, len(group.names))
		for j := range group.names {
			offset = align4(offset)
			entryOffsets[i][j] = offset
			offset += 16
		}
	}
	blobOffsets := make([][]int, len(groups))
	for i, group := range groups {
		blobOffsets[i] = make([]int, len(group.names))
		for j, item := range group.names {
			offset = align4(offset)
			blobOffsets[i][j] = offset
			offset += len(item.data)
		}
	}

	resources = make([]byte, align4(offset))
	putDirectory := func(at int, ids []uint32, targets []int, toData bool) {
		binary.LittleEndian.PutUint16(resources[at+14:], uint16(len(ids)))
		for i, id := range ids {
			put32(resources, at+16+8*i, id)
			target := uint32(targets[i])
			if !toData {
				target |= 0x80000000
			}
			put32(resources, at+16+8*i+4, target)
		}
	}

	rootIDs := make([]uint32, len(groups))
	rootTargets := make([]int, len(groups))
	for i, group := range groups {
		rootIDs[i] = group.id
		rootTargets[i] = typeOffsets[i]
	}
	putDirectory(0, rootIDs, rootTargets, false)

	for i, group := range groups {
		ids := make([]uint32, len(group.names))
		targets := make([]int, len(group.names))
		for j := range group.names {
			ids[j] = uint32(j + 1)
			targets[j] = nameOffsets[i][j]
		}
		putDirectory(typeOffsets[i], ids, targets, false)

		for j, item := range group.names {
			putDirectory(nameOffsets[i][j], []uint32{0}, []int{entryOffsets[i][j]}, true)

			entry := entryOffsets[i][j]
			relocOffsets = append(relocOffsets, uint32(entry))
			put32(resources, entry, uint32(blobOffsets[i][j]))
			put32(resources, entry+4, uint32(len(item.data)))
			put32(resources, entry+8, 0)
			put32(resources, entry+12, 0)
			copy(resources[blobOffsets[i][j]:], item.data)
		}
	}

	return resources, relocOffsets
}

func groupIcon(images [][]byte) []byte {
	var buf bytes.Buffer
	writeLittle(&buf, uint16(0), uint16(1), uint16(len(images)))
	for i, data := range images {
		dimension := byte(iconSizes[i])
		if iconSizes[i] == 256 {
			dimension = 0
		}
		writeLittle(&buf, dimension, dimension, byte(0), byte(0), uint16(1), uint16(32),
			uint32(len(data)), uint16(i+1))
	}
	return buf.Bytes()
}

func coff(resources []byte, relocOffsets []uint32) []byte {
	var buf bytes.Buffer
	relocAt := 60
	rawAt := align4(relocAt + 10*len(relocOffsets))
	symbolAt := rawAt + align4(len(resources))

	var header bytes.Buffer
	writeLittle(&header, uint16(0x8664), uint16(1), uint32(0), uint32(symbolAt), uint32(2), uint16(0), uint16(0))

	var name [8]byte
	copy(name[:], ".rsrc")
	var section bytes.Buffer
	section.Write(name[:])
	writeLittle(&section, uint32(len(resources)), uint32(0), uint32(len(resources)), uint32(rawAt),
		uint32(relocAt), uint32(0), uint16(len(relocOffsets)), uint16(0), uint32(0x40000040))

	buf.Write(header.Bytes())
	buf.Write(section.Bytes())
	for _, offset := range relocOffsets {
		writeLittle(&buf, offset, uint32(0), uint16(3)) // IMAGE_REL_AMD64_ADDR32NB on the .rsrc symbol
	}
	for buf.Len() < rawAt {
		buf.WriteByte(0)
	}
	buf.Write(resources)
	for buf.Len() < symbolAt {
		buf.WriteByte(0)
	}

	writeLittle(&buf, name, uint32(0), int16(1), uint16(0), byte(3), byte(1))
	writeLittle(&buf, uint32(len(resources)), uint16(0), uint16(0), uint32(0), int16(1), byte(0), [3]byte{})
	writeLittle(&buf, uint32(0))
	return buf.Bytes()
}

func writeLittle(buf *bytes.Buffer, values ...any) {
	for _, value := range values {
		if err := binary.Write(buf, binary.LittleEndian, value); err != nil {
			log.Fatalf("write: %v", err)
		}
	}
}

func put32(buf []byte, at int, value uint32) {
	binary.LittleEndian.PutUint32(buf[at:], value)
}

func align4(n int) int { return (n + 3) &^ 3 }
