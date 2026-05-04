package ui

import (
	"errors"
	"math"
)

func ScaleWH(screenW, screenH int, scale float64) (Size, error) {
	if screenW <= 0 || screenH <= 0 {
		return Size{}, errors.New("screen size must be > 0")
	}
	if scale <= 0 || scale > 1.0 {
		return Size{}, errors.New("scale must be in (0, 1]")
	}
	w := int(math.Round(float64(screenW) * scale))
	h := int(math.Round(float64(screenH) * scale))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return Size{W: w, H: h}, nil
}
