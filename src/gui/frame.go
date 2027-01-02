package gui

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"regexp"
	"strconv"
	"strings"
)

var cell = regexp.MustCompile(`\x1b\[38;2;(\d+);(\d+);(\d+)m\x1b\[48;2;(\d+);(\d+);(\d+)m▀`)

func frameImage(frame string) (*image.RGBA, error) {
	lines := strings.Split(strings.TrimRight(frame, "\n"), "\n")
	width := len(cell.FindAllStringIndex(lines[0], -1))
	if width == 0 {
		return nil, errors.New("empty frame")
	}

	img := image.NewRGBA(image.Rect(0, 0, width, len(lines)*2))
	for row, line := range lines {
		cells := cell.FindAllStringSubmatch(line, -1)
		if len(cells) != width {
			return nil, fmt.Errorf("row %d has %d cells, want %d", row, len(cells), width)
		}
		for x, c := range cells {
			up, err := parseColor(c[1:4])
			if err != nil {
				return nil, err
			}
			down, err := parseColor(c[4:7])
			if err != nil {
				return nil, err
			}
			img.SetRGBA(x, row*2, up)
			img.SetRGBA(x, row*2+1, down)
		}
	}
	return img, nil
}

func parseColor(v []string) (color.RGBA, error) {
	var rgb [3]uint8
	for i, s := range v {
		n, err := strconv.ParseUint(s, 10, 8)
		if err != nil {
			return color.RGBA{}, fmt.Errorf("bad colour component %q", s)
		}
		rgb[i] = uint8(n)
	}
	return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}, nil
}
