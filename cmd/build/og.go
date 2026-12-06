package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unicode"
)

const (
	ogWidth  = 1200
	ogHeight = 630
)

type ogSegment struct {
	x1, y1, x2, y2 float64
}

type ogGlyph struct {
	adv  float64
	segs []ogSegment
}

var ogFont = map[rune]ogGlyph{
	' ': {adv: 0.42},
	'A': {adv: 0.94, segs: []ogSegment{{0.08, 1.0, 0.48, 0.02}, {0.48, 0.02, 0.88, 1.0}, {0.22, 0.66, 0.74, 0.66}}},
	'B': {adv: 0.92, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.10, 0.0, 0.64, 0.0}, {0.64, 0.0, 0.82, 0.14}, {0.82, 0.14, 0.82, 0.34}, {0.82, 0.34, 0.64, 0.48}, {0.10, 0.48, 0.68, 0.48}, {0.68, 0.48, 0.86, 0.62}, {0.86, 0.62, 0.86, 0.86}, {0.86, 0.86, 0.66, 1.0}, {0.10, 1.0, 0.66, 1.0}}},
	'C': {adv: 0.90, segs: []ogSegment{{0.84, 0.16, 0.64, 0.0}, {0.64, 0.0, 0.32, 0.0}, {0.32, 0.0, 0.10, 0.20}, {0.10, 0.20, 0.10, 0.80}, {0.10, 0.80, 0.32, 1.0}, {0.32, 1.0, 0.64, 1.0}, {0.64, 1.0, 0.84, 0.84}}},
	'D': {adv: 0.92, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.10, 0.0, 0.60, 0.0}, {0.60, 0.0, 0.86, 0.22}, {0.86, 0.22, 0.86, 0.78}, {0.86, 0.78, 0.60, 1.0}, {0.10, 1.0, 0.60, 1.0}}},
	'E': {adv: 0.88, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.10, 0.0, 0.82, 0.0}, {0.10, 0.48, 0.70, 0.48}, {0.10, 1.0, 0.82, 1.0}}},
	'F': {adv: 0.84, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.10, 0.0, 0.80, 0.0}, {0.10, 0.50, 0.68, 0.50}}},
	'G': {adv: 0.92, segs: []ogSegment{{0.84, 0.14, 0.64, 0.0}, {0.64, 0.0, 0.32, 0.0}, {0.32, 0.0, 0.10, 0.20}, {0.10, 0.20, 0.10, 0.80}, {0.10, 0.80, 0.32, 1.0}, {0.32, 1.0, 0.68, 1.0}, {0.68, 1.0, 0.86, 0.82}, {0.86, 0.82, 0.86, 0.52}, {0.52, 0.52, 0.86, 0.52}}},
	'H': {adv: 0.90, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.82, 0.0, 0.82, 1.0}, {0.10, 0.50, 0.82, 0.50}}},
	'I': {adv: 0.52, segs: []ogSegment{{0.26, 0.0, 0.26, 1.0}, {0.08, 0.0, 0.44, 0.0}, {0.08, 1.0, 0.44, 1.0}}},
	'J': {adv: 0.82, segs: []ogSegment{{0.72, 0.0, 0.72, 0.78}, {0.72, 0.78, 0.54, 1.0}, {0.54, 1.0, 0.26, 1.0}, {0.26, 1.0, 0.10, 0.82}}},
	'K': {adv: 0.88, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.80, 0.0, 0.12, 0.54}, {0.36, 0.38, 0.82, 1.0}}},
	'L': {adv: 0.82, segs: []ogSegment{{0.12, 0.0, 0.12, 1.0}, {0.12, 1.0, 0.76, 1.0}}},
	'M': {adv: 1.00, segs: []ogSegment{{0.08, 1.0, 0.08, 0.0}, {0.08, 0.0, 0.50, 0.62}, {0.50, 0.62, 0.92, 0.0}, {0.92, 0.0, 0.92, 1.0}}},
	'N': {adv: 0.90, segs: []ogSegment{{0.10, 1.0, 0.10, 0.0}, {0.10, 0.0, 0.82, 1.0}, {0.82, 1.0, 0.82, 0.0}}},
	'O': {adv: 0.92, segs: []ogSegment{{0.32, 0.0, 0.62, 0.0}, {0.62, 0.0, 0.86, 0.22}, {0.86, 0.22, 0.86, 0.78}, {0.86, 0.78, 0.62, 1.0}, {0.62, 1.0, 0.32, 1.0}, {0.32, 1.0, 0.10, 0.78}, {0.10, 0.78, 0.10, 0.22}, {0.10, 0.22, 0.32, 0.0}}},
	'P': {adv: 0.88, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.10, 0.0, 0.62, 0.0}, {0.62, 0.0, 0.82, 0.16}, {0.82, 0.16, 0.82, 0.38}, {0.82, 0.38, 0.62, 0.54}, {0.10, 0.54, 0.62, 0.54}}},
	'Q': {adv: 0.94, segs: []ogSegment{{0.32, 0.0, 0.62, 0.0}, {0.62, 0.0, 0.86, 0.22}, {0.86, 0.22, 0.86, 0.78}, {0.86, 0.78, 0.62, 1.0}, {0.62, 1.0, 0.32, 1.0}, {0.32, 1.0, 0.10, 0.78}, {0.10, 0.78, 0.10, 0.22}, {0.10, 0.22, 0.32, 0.0}, {0.56, 0.72, 0.90, 1.04}}},
	'R': {adv: 0.90, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.10, 0.0, 0.62, 0.0}, {0.62, 0.0, 0.82, 0.16}, {0.82, 0.16, 0.82, 0.36}, {0.82, 0.36, 0.62, 0.52}, {0.10, 0.52, 0.62, 0.52}, {0.50, 0.52, 0.84, 1.0}}},
	'S': {adv: 0.88, segs: []ogSegment{{0.80, 0.14, 0.62, 0.0}, {0.62, 0.0, 0.30, 0.0}, {0.30, 0.0, 0.12, 0.16}, {0.12, 0.16, 0.12, 0.36}, {0.12, 0.36, 0.32, 0.48}, {0.32, 0.48, 0.64, 0.52}, {0.64, 0.52, 0.82, 0.66}, {0.82, 0.66, 0.82, 0.84}, {0.82, 0.84, 0.64, 1.0}, {0.64, 1.0, 0.28, 1.0}, {0.28, 1.0, 0.10, 0.86}}},
	'T': {adv: 0.88, segs: []ogSegment{{0.06, 0.0, 0.82, 0.0}, {0.44, 0.0, 0.44, 1.0}}},
	'U': {adv: 0.90, segs: []ogSegment{{0.10, 0.0, 0.10, 0.76}, {0.10, 0.76, 0.30, 1.0}, {0.30, 1.0, 0.62, 1.0}, {0.62, 1.0, 0.82, 0.76}, {0.82, 0.76, 0.82, 0.0}}},
	'V': {adv: 0.90, segs: []ogSegment{{0.08, 0.0, 0.45, 1.0}, {0.45, 1.0, 0.82, 0.0}}},
	'W': {adv: 1.02, segs: []ogSegment{{0.06, 0.0, 0.28, 1.0}, {0.28, 1.0, 0.50, 0.36}, {0.50, 0.36, 0.72, 1.0}, {0.72, 1.0, 0.94, 0.0}}},
	'X': {adv: 0.88, segs: []ogSegment{{0.08, 0.0, 0.80, 1.0}, {0.80, 0.0, 0.08, 1.0}}},
	'Y': {adv: 0.88, segs: []ogSegment{{0.08, 0.0, 0.44, 0.52}, {0.80, 0.0, 0.44, 0.52}, {0.44, 0.52, 0.44, 1.0}}},
	'Z': {adv: 0.88, segs: []ogSegment{{0.08, 0.0, 0.80, 0.0}, {0.80, 0.0, 0.08, 1.0}, {0.08, 1.0, 0.80, 1.0}}},

	'a': {adv: 0.80, segs: []ogSegment{{0.14, 0.34, 0.30, 0.28}, {0.30, 0.28, 0.58, 0.28}, {0.58, 0.28, 0.72, 0.42}, {0.72, 0.42, 0.72, 1.0}, {0.72, 0.62, 0.24, 0.62}, {0.24, 0.62, 0.10, 0.76}, {0.10, 0.76, 0.10, 0.88}, {0.10, 0.88, 0.24, 1.0}, {0.24, 1.0, 0.56, 1.0}, {0.56, 1.0, 0.72, 0.84}}},
	'b': {adv: 0.82, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.10, 0.42, 0.28, 0.28}, {0.28, 0.28, 0.56, 0.28}, {0.56, 0.28, 0.74, 0.46}, {0.74, 0.46, 0.74, 0.82}, {0.74, 0.82, 0.56, 1.0}, {0.56, 1.0, 0.28, 1.0}, {0.28, 1.0, 0.10, 0.84}}},
	'c': {adv: 0.76, segs: []ogSegment{{0.68, 0.40, 0.54, 0.28}, {0.54, 0.28, 0.28, 0.28}, {0.28, 0.28, 0.10, 0.46}, {0.10, 0.46, 0.10, 0.82}, {0.10, 0.82, 0.28, 1.0}, {0.28, 1.0, 0.54, 1.0}, {0.54, 1.0, 0.68, 0.86}}},
	'd': {adv: 0.82, segs: []ogSegment{{0.74, 0.0, 0.74, 1.0}, {0.74, 0.42, 0.56, 0.28}, {0.56, 0.28, 0.28, 0.28}, {0.28, 0.28, 0.10, 0.46}, {0.10, 0.46, 0.10, 0.82}, {0.10, 0.82, 0.28, 1.0}, {0.28, 1.0, 0.56, 1.0}, {0.56, 1.0, 0.74, 0.84}}},
	'e': {adv: 0.80, segs: []ogSegment{{0.10, 0.62, 0.72, 0.62}, {0.72, 0.62, 0.72, 0.46}, {0.72, 0.46, 0.56, 0.28}, {0.56, 0.28, 0.28, 0.28}, {0.28, 0.28, 0.10, 0.46}, {0.10, 0.46, 0.10, 0.82}, {0.10, 0.82, 0.28, 1.0}, {0.28, 1.0, 0.64, 1.0}}},
	'f': {adv: 0.52, segs: []ogSegment{{0.50, 0.04, 0.34, 0.0}, {0.34, 0.0, 0.24, 0.16}, {0.24, 0.16, 0.24, 1.0}, {0.06, 0.34, 0.48, 0.34}}},
	'g': {adv: 0.82, segs: []ogSegment{{0.74, 0.28, 0.74, 1.06}, {0.74, 1.06, 0.56, 1.24}, {0.56, 1.24, 0.20, 1.24}, {0.74, 0.42, 0.56, 0.28}, {0.56, 0.28, 0.28, 0.28}, {0.28, 0.28, 0.10, 0.46}, {0.10, 0.46, 0.10, 0.80}, {0.10, 0.80, 0.28, 0.98}, {0.28, 0.98, 0.56, 0.98}, {0.56, 0.98, 0.74, 0.82}}},
	'h': {adv: 0.80, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.10, 0.46, 0.28, 0.28}, {0.28, 0.28, 0.56, 0.28}, {0.56, 0.28, 0.72, 0.46}, {0.72, 0.46, 0.72, 1.0}}},
	'i': {adv: 0.32, segs: []ogSegment{{0.16, 0.04, 0.16, 0.10}, {0.16, 0.30, 0.16, 1.0}}},
	'j': {adv: 0.42, segs: []ogSegment{{0.30, 0.04, 0.30, 0.10}, {0.30, 0.30, 0.30, 1.08}, {0.30, 1.08, 0.16, 1.24}, {0.16, 1.24, 0.04, 1.24}}},
	'k': {adv: 0.76, segs: []ogSegment{{0.10, 0.0, 0.10, 1.0}, {0.68, 0.28, 0.12, 0.68}, {0.32, 0.54, 0.70, 1.0}}},
	'l': {adv: 0.34, segs: []ogSegment{{0.16, 0.0, 0.16, 0.92}, {0.16, 0.92, 0.26, 1.0}}},
	'm': {adv: 1.02, segs: []ogSegment{{0.08, 0.28, 0.08, 1.0}, {0.08, 0.44, 0.26, 0.28}, {0.26, 0.28, 0.42, 0.28}, {0.42, 0.28, 0.50, 0.44}, {0.50, 0.44, 0.50, 1.0}, {0.50, 0.44, 0.68, 0.28}, {0.68, 0.28, 0.84, 0.28}, {0.84, 0.28, 0.94, 0.44}, {0.94, 0.44, 0.94, 1.0}}},
	'n': {adv: 0.80, segs: []ogSegment{{0.10, 0.28, 0.10, 1.0}, {0.10, 0.46, 0.28, 0.28}, {0.28, 0.28, 0.56, 0.28}, {0.56, 0.28, 0.72, 0.46}, {0.72, 0.46, 0.72, 1.0}}},
	'o': {adv: 0.82, segs: []ogSegment{{0.28, 0.28, 0.56, 0.28}, {0.56, 0.28, 0.74, 0.46}, {0.74, 0.46, 0.74, 0.82}, {0.74, 0.82, 0.56, 1.0}, {0.56, 1.0, 0.28, 1.0}, {0.28, 1.0, 0.10, 0.82}, {0.10, 0.82, 0.10, 0.46}, {0.10, 0.46, 0.28, 0.28}}},
	'p': {adv: 0.82, segs: []ogSegment{{0.10, 0.28, 0.10, 1.24}, {0.10, 0.42, 0.28, 0.28}, {0.28, 0.28, 0.56, 0.28}, {0.56, 0.28, 0.74, 0.46}, {0.74, 0.46, 0.74, 0.82}, {0.74, 0.82, 0.56, 1.0}, {0.56, 1.0, 0.28, 1.0}, {0.28, 1.0, 0.10, 0.84}}},
	'q': {adv: 0.82, segs: []ogSegment{{0.74, 0.28, 0.74, 1.24}, {0.74, 0.42, 0.56, 0.28}, {0.56, 0.28, 0.28, 0.28}, {0.28, 0.28, 0.10, 0.46}, {0.10, 0.46, 0.10, 0.82}, {0.10, 0.82, 0.28, 1.0}, {0.28, 1.0, 0.56, 1.0}, {0.56, 1.0, 0.74, 0.84}}},
	'r': {adv: 0.62, segs: []ogSegment{{0.12, 0.28, 0.12, 1.0}, {0.12, 0.48, 0.32, 0.28}, {0.32, 0.28, 0.56, 0.28}}},
	's': {adv: 0.76, segs: []ogSegment{{0.66, 0.36, 0.52, 0.28}, {0.52, 0.28, 0.26, 0.28}, {0.26, 0.28, 0.10, 0.40}, {0.10, 0.40, 0.10, 0.52}, {0.10, 0.52, 0.28, 0.60}, {0.28, 0.60, 0.54, 0.66}, {0.54, 0.66, 0.68, 0.76}, {0.68, 0.76, 0.68, 0.88}, {0.68, 0.88, 0.52, 1.0}, {0.52, 1.0, 0.24, 1.0}, {0.24, 1.0, 0.10, 0.90}}},
	't': {adv: 0.54, segs: []ogSegment{{0.24, 0.04, 0.24, 0.86}, {0.24, 0.86, 0.38, 1.0}, {0.38, 1.0, 0.50, 1.0}, {0.06, 0.32, 0.48, 0.32}}},
	'u': {adv: 0.80, segs: []ogSegment{{0.10, 0.28, 0.10, 0.82}, {0.10, 0.82, 0.26, 1.0}, {0.26, 1.0, 0.56, 1.0}, {0.56, 1.0, 0.72, 0.82}, {0.72, 0.28, 0.72, 1.0}}},
	'v': {adv: 0.78, segs: []ogSegment{{0.06, 0.28, 0.39, 1.0}, {0.39, 1.0, 0.72, 0.28}}},
	'w': {adv: 1.00, segs: []ogSegment{{0.06, 0.28, 0.28, 1.0}, {0.28, 1.0, 0.50, 0.52}, {0.50, 0.52, 0.72, 1.0}, {0.72, 1.0, 0.94, 0.28}}},
	'x': {adv: 0.76, segs: []ogSegment{{0.08, 0.28, 0.68, 1.0}, {0.68, 0.28, 0.08, 1.0}}},
	'y': {adv: 0.78, segs: []ogSegment{{0.08, 0.28, 0.40, 0.96}, {0.70, 0.28, 0.28, 1.24}}},
	'z': {adv: 0.74, segs: []ogSegment{{0.08, 0.28, 0.66, 0.28}, {0.66, 0.28, 0.08, 1.0}, {0.08, 1.0, 0.66, 1.0}}},

	'0': {adv: 0.84, segs: []ogSegment{{0.26, 0.0, 0.58, 0.0}, {0.58, 0.0, 0.76, 0.20}, {0.76, 0.20, 0.76, 0.80}, {0.76, 0.80, 0.58, 1.0}, {0.58, 1.0, 0.26, 1.0}, {0.26, 1.0, 0.08, 0.80}, {0.08, 0.80, 0.08, 0.20}, {0.08, 0.20, 0.26, 0.0}, {0.18, 0.82, 0.66, 0.18}}},
	'1': {adv: 0.62, segs: []ogSegment{{0.14, 0.20, 0.36, 0.0}, {0.36, 0.0, 0.36, 1.0}, {0.12, 1.0, 0.56, 1.0}}},
	'2': {adv: 0.82, segs: []ogSegment{{0.10, 0.20, 0.28, 0.0}, {0.28, 0.0, 0.58, 0.0}, {0.58, 0.0, 0.74, 0.18}, {0.74, 0.18, 0.74, 0.36}, {0.74, 0.36, 0.08, 1.0}, {0.08, 1.0, 0.76, 1.0}}},
	'3': {adv: 0.82, segs: []ogSegment{{0.10, 0.12, 0.28, 0.0}, {0.28, 0.0, 0.58, 0.0}, {0.58, 0.0, 0.74, 0.16}, {0.74, 0.16, 0.74, 0.34}, {0.74, 0.34, 0.54, 0.48}, {0.34, 0.48, 0.56, 0.48}, {0.56, 0.48, 0.76, 0.64}, {0.76, 0.64, 0.76, 0.84}, {0.76, 0.84, 0.58, 1.0}, {0.58, 1.0, 0.26, 1.0}, {0.26, 1.0, 0.08, 0.86}}},
	'4': {adv: 0.84, segs: []ogSegment{{0.58, 1.0, 0.58, 0.0}, {0.58, 0.0, 0.08, 0.68}, {0.08, 0.68, 0.76, 0.68}}},
	'5': {adv: 0.82, segs: []ogSegment{{0.72, 0.0, 0.14, 0.0}, {0.14, 0.0, 0.10, 0.44}, {0.10, 0.44, 0.56, 0.44}, {0.56, 0.44, 0.76, 0.60}, {0.76, 0.60, 0.76, 0.82}, {0.76, 0.82, 0.58, 1.0}, {0.58, 1.0, 0.26, 1.0}, {0.26, 1.0, 0.08, 0.86}}},
	'6': {adv: 0.82, segs: []ogSegment{{0.70, 0.10, 0.54, 0.0}, {0.54, 0.0, 0.28, 0.0}, {0.28, 0.0, 0.08, 0.22}, {0.08, 0.22, 0.08, 0.80}, {0.08, 0.80, 0.26, 1.0}, {0.26, 1.0, 0.58, 1.0}, {0.58, 1.0, 0.76, 0.82}, {0.76, 0.82, 0.76, 0.60}, {0.76, 0.60, 0.58, 0.44}, {0.58, 0.44, 0.08, 0.44}}},
	'7': {adv: 0.80, segs: []ogSegment{{0.08, 0.0, 0.74, 0.0}, {0.74, 0.0, 0.26, 1.0}}},
	'8': {adv: 0.84, segs: []ogSegment{{0.26, 0.0, 0.58, 0.0}, {0.58, 0.0, 0.74, 0.14}, {0.74, 0.14, 0.74, 0.34}, {0.74, 0.34, 0.58, 0.48}, {0.58, 0.48, 0.26, 0.48}, {0.26, 0.48, 0.10, 0.34}, {0.10, 0.34, 0.10, 0.14}, {0.10, 0.14, 0.26, 0.0}, {0.26, 0.48, 0.08, 0.64}, {0.08, 0.64, 0.08, 0.84}, {0.08, 0.84, 0.26, 1.0}, {0.26, 1.0, 0.58, 1.0}, {0.58, 1.0, 0.76, 0.84}, {0.76, 0.84, 0.76, 0.64}, {0.76, 0.64, 0.58, 0.48}}},
	'9': {adv: 0.82, segs: []ogSegment{{0.76, 0.56, 0.26, 0.56}, {0.26, 0.56, 0.08, 0.40}, {0.08, 0.40, 0.08, 0.18}, {0.08, 0.18, 0.26, 0.0}, {0.26, 0.0, 0.58, 0.0}, {0.58, 0.0, 0.76, 0.20}, {0.76, 0.20, 0.76, 0.78}, {0.76, 0.78, 0.56, 1.0}, {0.56, 1.0, 0.28, 1.0}, {0.28, 1.0, 0.14, 0.90}}},

	'.':  {adv: 0.32, segs: []ogSegment{{0.14, 0.92, 0.18, 0.96}}},
	',':  {adv: 0.34, segs: []ogSegment{{0.20, 0.88, 0.08, 1.12}}},
	':':  {adv: 0.32, segs: []ogSegment{{0.14, 0.38, 0.18, 0.42}, {0.14, 0.88, 0.18, 0.92}}},
	'-':  {adv: 0.64, segs: []ogSegment{{0.10, 0.54, 0.54, 0.54}}},
	'+':  {adv: 0.72, segs: []ogSegment{{0.10, 0.52, 0.62, 0.52}, {0.36, 0.24, 0.36, 0.80}}},
	'/':  {adv: 0.62, segs: []ogSegment{{0.54, 0.0, 0.08, 1.0}}},
	'&':  {adv: 0.88, segs: []ogSegment{{0.76, 1.0, 0.14, 0.34}, {0.14, 0.34, 0.14, 0.14}, {0.14, 0.14, 0.30, 0.0}, {0.30, 0.0, 0.52, 0.0}, {0.52, 0.0, 0.64, 0.16}, {0.64, 0.16, 0.12, 0.66}, {0.12, 0.66, 0.12, 0.86}, {0.12, 0.86, 0.30, 1.0}, {0.30, 1.0, 0.58, 1.0}, {0.58, 1.0, 0.78, 0.70}}},
	'$':  {adv: 0.80, segs: []ogSegment{{0.42, -0.06, 0.42, 1.06}, {0.72, 0.18, 0.56, 0.08}, {0.56, 0.08, 0.28, 0.08}, {0.28, 0.08, 0.12, 0.22}, {0.12, 0.22, 0.12, 0.38}, {0.12, 0.38, 0.72, 0.62}, {0.72, 0.62, 0.72, 0.80}, {0.72, 0.80, 0.56, 0.92}, {0.56, 0.92, 0.28, 0.92}, {0.28, 0.92, 0.12, 0.80}}},
	'!':  {adv: 0.34, segs: []ogSegment{{0.16, 0.0, 0.16, 0.70}, {0.16, 0.90, 0.16, 0.96}}},
	'?':  {adv: 0.74, segs: []ogSegment{{0.12, 0.18, 0.28, 0.0}, {0.28, 0.0, 0.54, 0.0}, {0.54, 0.0, 0.68, 0.16}, {0.68, 0.16, 0.68, 0.36}, {0.68, 0.36, 0.40, 0.56}, {0.40, 0.56, 0.40, 0.72}, {0.40, 0.90, 0.40, 0.96}}},
	'\'': {adv: 0.28, segs: []ogSegment{{0.16, 0.0, 0.10, 0.24}}},
	'|':  {adv: 0.32, segs: []ogSegment{{0.16, 0.0, 0.16, 1.0}}},
	'★':  {adv: 0.86, segs: []ogSegment{{0.42, 0.04, 0.18, 0.92}, {0.18, 0.92, 0.80, 0.38}, {0.80, 0.38, 0.04, 0.38}, {0.04, 0.38, 0.66, 0.92}, {0.66, 0.92, 0.42, 0.04}}},
	'✓':  {adv: 0.84, segs: []ogSegment{{0.08, 0.56, 0.32, 0.86}, {0.32, 0.86, 0.76, 0.18}}},
}

var (
	ogBackdropOnce sync.Once
	ogBackdropImg  *image.RGBA
)

func getOGBackdrop() *image.RGBA {
	ogBackdropOnce.Do(func() {
		ogBackdropImg = buildOGBackdrop()
	})
	return ogBackdropImg
}

func buildOGBackdrop() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, ogWidth, ogHeight))

	for y := 0; y < ogHeight; y++ {
		ty := float64(y) / float64(ogHeight-1)
		for x := 0; x < ogWidth; x++ {
			tx := float64(x) / float64(ogWidth-1)
			t := 0.55*tx + 0.45*ty

			// Base dark slate gradient (#0B1120 -> #162033)
			r := 11.0 + 11.0*t
			g := 17.0 + 15.0*t
			b := 32.0 + 19.0*t

			// Indigo top-left radial glow
			dx1 := float64(x - 160)
			dy1 := float64(y - 90)
			d1 := (dx1*dx1 + dy1*dy1) / (560.0 * 560.0)
			if d1 < 1.0 {
				glow := math.Pow(1.0-d1, 2.0) * 0.32
				r += (79.0 - r) * glow
				g += (70.0 - g) * glow
				b += (229.0 - b) * glow
			}

			// Cyan bottom-right radial glow
			dx2 := float64(x - 1040)
			dy2 := float64(y - 540)
			d2 := (dx2*dx2 + dy2*dy2) / (520.0 * 520.0)
			if d2 < 1.0 {
				glow := math.Pow(1.0-d2, 2.0) * 0.24
				r += (6.0 - r) * glow
				g += (182.0 - g) * glow
				b += (212.0 - b) * glow
			}

			// Subtle dot-grid texture
			gx := x % 28
			gy := y % 28
			if gx <= 2 && gy <= 2 {
				r += 10
				g += 13
				b += 20
			}

			img.SetRGBA(x, y, color.RGBA{
				R: clampByte(r),
				G: clampByte(g),
				B: clampByte(b),
				A: 255,
			})
		}
	}

	// Inner dark frame card
	drawRoundedRect(img, 54, 44, ogWidth-108, ogHeight-88, 28, color.RGBA{R: 15, G: 23, B: 42, A: 232})
	drawRoundedRectBorder(img, 54, 44, ogWidth-108, ogHeight-88, 28, 1.5, color.RGBA{R: 51, G: 65, B: 85, A: 255})

	// ToolVane logo icon (52x52 gradient box with white compass diamond)
	const iconX, iconY, iconSize = 104, 86, 52
	drawGradientRoundedRect(img, iconX, iconY, iconSize, iconSize, 14, color.RGBA{R: 79, G: 70, B: 229, A: 255}, color.RGBA{R: 6, G: 182, B: 212, A: 255})
	drawFilledQuad(img,
		float64(iconX)+38, float64(iconY)+14,
		float64(iconX)+30, float64(iconY)+30,
		float64(iconX)+14, float64(iconY)+38,
		float64(iconX)+22, float64(iconY)+22,
		color.RGBA{R: 255, G: 255, B: 255, A: 255},
	)
	drawFilledCircle(img, float64(iconX)+26, float64(iconY)+26, 3.6, color.RGBA{R: 79, G: 70, B: 229, A: 255})

	// Brand name next to icon
	drawVectorText(img, 174, 99, 24, 3.0, "ToolVane", color.RGBA{R: 248, G: 250, B: 252, A: 255})

	// Bottom divider and domain mark
	for x := 104; x < ogWidth-104; x++ {
		img.SetRGBA(x, 496, color.RGBA{R: 30, G: 41, B: 59, A: 255})
	}
	const siteLabel = "vane.toolsaid.com"
	siteW := measureVectorText(siteLabel, 17)
	drawVectorText(img, float64(ogWidth-104)-siteW, 524, 17, 2.0, siteLabel, color.RGBA{R: 56, G: 189, B: 248, A: 255})

	return img
}

func generateAllOGImages(outDir string, tools []Tool, comparisons []Comparison) error {
	type ogJob struct {
		fn func() error
	}
	jobs := make([]ogJob, 0, len(tools)+len(comparisons))
	for _, t := range tools {
		tool := t
		outPath := filepath.Join(outDir, "og", "tool", tool.Slug+".png")
		jobs = append(jobs, ogJob{fn: func() error { return generateToolOG(outPath, tool) }})
	}
	for _, c := range comparisons {
		cmp := c
		outPath := filepath.Join(outDir, "og", "compare", cmp.Slug+".png")
		jobs = append(jobs, ogJob{fn: func() error { return generateCompareOG(outPath, cmp) }})
	}

	if err := os.MkdirAll(filepath.Join(outDir, "og", "tool"), 0755); err != nil {
		return fmt.Errorf("create og/tool directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(outDir, "og", "compare"), 0755); err != nil {
		return fmt.Errorf("create og/compare directory: %w", err)
	}

	workers := runtime.NumCPU()
	if workers < 2 {
		workers = 2
	}
	if workers > len(jobs) && len(jobs) > 0 {
		workers = len(jobs)
	}

	jobCh := make(chan ogJob, len(jobs))
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)

	var firstErr error
	var errMu sync.Mutex
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				if err := j.fn(); err != nil {
					errMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					errMu.Unlock()
					return
				}
			}
		}()
	}
	wg.Wait()
	return firstErr
}

func cloneOGBackdrop() *image.RGBA {
	src := getOGBackdrop()
	dst := image.NewRGBA(src.Rect)
	copy(dst.Pix, src.Pix)
	return dst
}

func encodeOGPNG(outPath string, img *image.RGBA) error {
	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create og image %q: %w", outPath, err)
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("encode og image %q: %w", outPath, err)
	}
	return f.Close()
}

func generateToolOG(outPath string, tool Tool) error {
	img := cloneOGBackdrop()

	// Top-right pills (rendered right-to-left)
	pillX := float64(ogWidth - 104)
	if tool.Stars > 0 && tool.StarsFormatted != "" {
		pillX -= drawPill(img, pillX, 92, "★ "+tool.StarsFormatted, true, color.RGBA{R: 120, G: 53, B: 15, A: 170}, color.RGBA{R: 252, G: 211, B: 77, A: 255}, color.RGBA{R: 245, G: 158, B: 11, A: 160}) + 12
	}
	if tool.Verified {
		pillX -= drawPill(img, pillX, 92, "✓ Verified", true, color.RGBA{R: 6, G: 78, B: 59, A: 175}, color.RGBA{R: 110, G: 231, B: 183, A: 255}, color.RGBA{R: 16, G: 185, B: 129, A: 160}) + 12
	}
	drawPill(img, pillX, 92, tool.Category, true, color.RGBA{R: 49, G: 46, B: 129, A: 180}, color.RGBA{R: 199, G: 210, B: 254, A: 255}, color.RGBA{R: 99, G: 102, B: 241, A: 170})

	// Tool name headline (auto-sized 52px or 42px for long names)
	title := sanitizeOGText(tool.Name)
	titleHeight := 54.0
	if measureVectorText(title, titleHeight) > 980 {
		titleHeight = 42.0
	}
	titleLines := wrapVectorText(title, titleHeight, 980, 2)
	y := 204.0
	for _, line := range titleLines {
		drawVectorText(img, 104, y, titleHeight, titleHeight*0.105, line, color.RGBA{R: 248, G: 250, B: 252, A: 255})
		y += titleHeight * 1.38
	}

	// Tagline (24px, wrapped cleanly up to 2 lines)
	tagLines := wrapVectorText(sanitizeOGText(tool.Tagline), 24, 980, 2)
	y += 14
	for _, line := range tagLines {
		drawVectorText(img, 104, y, 24, 2.4, line, color.RGBA{R: 203, G: 213, B: 225, A: 255})
		y += 38
	}

	// Bottom-left metadata pills (avoid duplicate Open Source badges)
	bx := 104.0
	if tool.OpenSource {
		bx += drawPill(img, bx, 517, "Open Source", false, color.RGBA{R: 6, G: 78, B: 59, A: 160}, color.RGBA{R: 167, G: 243, B: 208, A: 255}, color.RGBA{R: 16, G: 185, B: 129, A: 140}) + 12
		if tool.Pricing != "" && tool.Pricing != "Open Source" {
			bx += drawPill(img, bx, 517, tool.Pricing, false, color.RGBA{R: 30, G: 41, B: 59, A: 220}, color.RGBA{R: 226, G: 232, B: 240, A: 255}, color.RGBA{R: 71, G: 85, B: 105, A: 190}) + 12
		} else if tool.License != "" {
			bx += drawPill(img, bx, 517, tool.License, false, color.RGBA{R: 30, G: 41, B: 59, A: 220}, color.RGBA{R: 226, G: 232, B: 240, A: 255}, color.RGBA{R: 71, G: 85, B: 105, A: 190}) + 12
		}
	} else {
		bx += drawPill(img, bx, 517, tool.Pricing, false, color.RGBA{R: 30, G: 41, B: 59, A: 220}, color.RGBA{R: 226, G: 232, B: 240, A: 255}, color.RGBA{R: 71, G: 85, B: 105, A: 190}) + 12
	}
	if tool.Domain != "" {
		drawVectorText(img, bx+8, 526, 17, 1.85, sanitizeOGText(tool.Domain), color.RGBA{R: 148, G: 163, B: 184, A: 255})
	}

	return encodeOGPNG(outPath, img)
}

func generateCompareOG(outPath string, cmp Comparison) error {
	img := cloneOGBackdrop()

	pillX := float64(ogWidth - 104)
	drawPill(img, pillX, 92, "HEAD-TO-HEAD COMPARISON", true, color.RGBA{R: 49, G: 46, B: 129, A: 180}, color.RGBA{R: 199, G: 210, B: 254, A: 255}, color.RGBA{R: 99, G: 102, B: 241, A: 170})

	title := sanitizeOGText(cmp.Title)
	titleHeight := 52.0
	if measureVectorText(title, titleHeight) > 980 {
		titleHeight = 40.0
	}
	titleLines := wrapVectorText(title, titleHeight, 980, 2)
	y := 206.0
	for _, line := range titleLines {
		drawVectorText(img, 104, y, titleHeight, titleHeight*0.105, line, color.RGBA{R: 248, G: 250, B: 252, A: 255})
		y += titleHeight * 1.38
	}

	sub := "Pricing, open-source status, GitHub stars, license & feature matrix"
	if len(cmp.SharedAlternatives) > 0 {
		sub = "Compare " + sanitizeOGText(strings.Join(cmp.SharedAlternatives, ", ")) + " alternatives side-by-side"
	}
	subLines := wrapVectorText(sub, 24, 980, 2)
	y += 14
	for _, line := range subLines {
		drawVectorText(img, 104, y, 24, 2.4, line, color.RGBA{R: 203, G: 213, B: 225, A: 255})
		y += 38
	}

	bx := 104.0
	bx += drawPill(img, bx, 517, sanitizeOGText(cmp.ToolA.Name)+": "+cmp.ToolA.Pricing, false, color.RGBA{R: 30, G: 41, B: 59, A: 220}, color.RGBA{R: 226, G: 232, B: 240, A: 255}, color.RGBA{R: 71, G: 85, B: 105, A: 190}) + 12
	drawPill(img, bx, 517, sanitizeOGText(cmp.ToolB.Name)+": "+cmp.ToolB.Pricing, false, color.RGBA{R: 30, G: 41, B: 59, A: 220}, color.RGBA{R: 226, G: 232, B: 240, A: 255}, color.RGBA{R: 71, G: 85, B: 105, A: 190})

	return encodeOGPNG(outPath, img)
}

func drawPill(img *image.RGBA, x, y float64, label string, alignRight bool, bg, fg, border color.RGBA) float64 {
	clean := sanitizeOGText(label)
	const fontSize = 15.0
	const padX = 18.0
	const pillH = 34.0
	textW := measureVectorText(clean, fontSize)
	pillW := textW + padX*2
	startX := x
	if alignRight {
		startX = x - pillW
	}
	drawRoundedRect(img, startX, y, pillW, pillH, pillH/2, bg)
	drawRoundedRectBorder(img, startX, y, pillW, pillH, pillH/2, 1.25, border)
	drawVectorText(img, startX+padX, y+(pillH-fontSize)/2, fontSize, 1.85, clean, fg)
	return pillW
}

func sanitizeOGText(s string) string {
	replacer := strings.NewReplacer(
		"\u2014", "-",
		"\u2013", "-",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "'",
		"\u201d", "'",
		"\u2026", "...",
	)
	s = replacer.Replace(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if _, ok := ogFont[r]; ok {
			b.WriteRune(r)
		} else if unicode.IsSpace(r) {
			b.WriteRune(' ')
		} else {
			upper := unicode.ToUpper(r)
			if _, ok := ogFont[upper]; ok {
				b.WriteRune(upper)
			}
		}
	}
	return b.String()
}

func measureVectorText(text string, size float64) float64 {
	if text == "" {
		return 0
	}
	total := 0.0
	runes := []rune(text)
	for i, r := range runes {
		g, ok := ogFont[r]
		if !ok {
			g = ogFont[' ']
		}
		total += g.adv * size
		if i < len(runes)-1 {
			total += 0.14 * size
		}
	}
	return total
}

func wrapVectorText(text string, size, maxWidth float64, maxLines int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for i := 1; i < len(words); i++ {
		candidate := cur + " " + words[i]
		if measureVectorText(candidate, size) <= maxWidth {
			cur = candidate
		} else {
			lines = append(lines, cur)
			if len(lines) == maxLines-1 {
				rest := strings.Join(words[i:], " ")
				for measureVectorText(rest+"...", size) > maxWidth && len(rest) > 4 {
					rest = strings.TrimSpace(rest[:len(rest)-1])
				}
				if measureVectorText(strings.Join(words[i:], " "), size) > maxWidth {
					rest += "..."
				}
				lines = append(lines, rest)
				return lines
			}
			cur = words[i]
		}
	}
	if len(lines) < maxLines {
		lines = append(lines, cur)
	}
	return lines
}

func drawVectorText(img *image.RGBA, x, y, size, thickness float64, text string, c color.RGBA) {
	cursor := x
	radius := thickness / 2.0
	for _, r := range text {
		g, ok := ogFont[r]
		if !ok {
			g = ogFont[' ']
		}
		for _, seg := range g.segs {
			drawCapsule(
				img,
				cursor+seg.x1*size,
				y+seg.y1*size,
				cursor+seg.x2*size,
				y+seg.y2*size,
				radius,
				c,
			)
		}
		cursor += (g.adv + 0.14) * size
	}
}

func drawCapsule(img *image.RGBA, x1, y1, x2, y2, radius float64, c color.RGBA) {
	minX := int(math.Floor(math.Min(x1, x2) - radius - 1.5))
	maxX := int(math.Ceil(math.Max(x1, x2) + radius + 1.5))
	minY := int(math.Floor(math.Min(y1, y2) - radius - 1.5))
	maxY := int(math.Ceil(math.Max(y1, y2) + radius + 1.5))

	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= ogWidth {
		maxX = ogWidth - 1
	}
	if maxY >= ogHeight {
		maxY = ogHeight - 1
	}

	dx := x2 - x1
	dy := y2 - y1
	lenSq := dx*dx + dy*dy

	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			var t float64
			if lenSq > 0 {
				t = ((fx-x1)*dx + (fy-y1)*dy) / lenSq
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
			}
			cx := x1 + t*dx
			cy := y1 + t*dy
			dist := math.Hypot(fx-cx, fy-cy)
			if dist <= radius+1.0 {
				cov := radius + 0.7 - dist
				if cov > 1.0 {
					cov = 1.0
				} else if cov < 0 {
					continue
				}
				blendPixel(img, px, py, c, cov)
			}
		}
	}
}

func roundedRectSignedDist(fx, fy, x, y, w, h, r float64) float64 {
	cx := x + w/2.0
	cy := y + h/2.0
	qx := math.Abs(fx-cx) - (w/2.0 - r)
	qy := math.Abs(fy-cy) - (h/2.0 - r)
	ox := math.Max(qx, 0)
	oy := math.Max(qy, 0)
	return math.Hypot(ox, oy) + math.Min(math.Max(qx, qy), 0) - r
}

func drawRoundedRect(img *image.RGBA, x, y, w, h, r float64, c color.RGBA) {
	minX := int(math.Floor(x)) - 1
	minY := int(math.Floor(y)) - 1
	maxX := int(math.Ceil(x+w)) + 1
	maxY := int(math.Ceil(y+h)) + 1
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= ogWidth {
		maxX = ogWidth - 1
	}
	if maxY >= ogHeight {
		maxY = ogHeight - 1
	}

	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			sd := roundedRectSignedDist(fx, fy, x, y, w, h, r)
			if sd <= 0.7 {
				cov := 0.7 - sd
				if cov > 1.0 {
					cov = 1.0
				}
				blendPixel(img, px, py, c, cov)
			}
		}
	}
}

func drawGradientRoundedRect(img *image.RGBA, x, y, w, h, r float64, c1, c2 color.RGBA) {
	minX := int(math.Floor(x)) - 1
	minY := int(math.Floor(y)) - 1
	maxX := int(math.Ceil(x+w)) + 1
	maxY := int(math.Ceil(y+h)) + 1

	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			sd := roundedRectSignedDist(fx, fy, x, y, w, h, r)
			if sd <= 0.7 {
				cov := 0.7 - sd
				if cov > 1.0 {
					cov = 1.0
				}
				t := ((fx - x) + (fy - y)) / (w + h)
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
				col := color.RGBA{
					R: clampByte(float64(c1.R) + (float64(c2.R)-float64(c1.R))*t),
					G: clampByte(float64(c1.G) + (float64(c2.G)-float64(c1.G))*t),
					B: clampByte(float64(c1.B) + (float64(c2.B)-float64(c1.B))*t),
					A: 255,
				}
				blendPixel(img, px, py, col, cov)
			}
		}
	}
}

func drawRoundedRectBorder(img *image.RGBA, x, y, w, h, r, strokeW float64, c color.RGBA) {
	minX := int(math.Floor(x - strokeW - 1))
	minY := int(math.Floor(y - strokeW - 1))
	maxX := int(math.Ceil(x + w + strokeW + 1))
	maxY := int(math.Ceil(y + h + strokeW + 1))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= ogWidth {
		maxX = ogWidth - 1
	}
	if maxY >= ogHeight {
		maxY = ogHeight - 1
	}

	half := strokeW / 2.0
	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			sd := math.Abs(roundedRectSignedDist(fx, fy, x, y, w, h, r))
			if sd <= half+0.7 {
				cov := half + 0.7 - sd
				if cov > 1.0 {
					cov = 1.0
				}
				blendPixel(img, px, py, c, cov)
			}
		}
	}
}

func drawFilledCircle(img *image.RGBA, cx, cy, r float64, c color.RGBA) {
	minX := int(math.Floor(cx - r - 1))
	maxX := int(math.Ceil(cx + r + 1))
	minY := int(math.Floor(cy - r - 1))
	maxY := int(math.Ceil(cy + r + 1))
	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			dist := math.Hypot(fx-cx, fy-cy)
			if dist <= r+0.7 {
				cov := r + 0.7 - dist
				if cov > 1.0 {
					cov = 1.0
				}
				blendPixel(img, px, py, c, cov)
			}
		}
	}
}

func drawFilledQuad(img *image.RGBA, x1, y1, x2, y2, x3, y3, x4, y4 float64, c color.RGBA) {
	pts := [4][2]float64{{x1, y1}, {x2, y2}, {x3, y3}, {x4, y4}}
	minX, minY := ogWidth, ogHeight
	maxX, maxY := 0, 0
	for _, p := range pts {
		if int(p[0])-1 < minX {
			minX = int(p[0]) - 1
		}
		if int(p[1])-1 < minY {
			minY = int(p[1]) - 1
		}
		if int(p[0])+2 > maxX {
			maxX = int(p[0]) + 2
		}
		if int(p[1])+2 > maxY {
			maxY = int(p[1]) + 2
		}
	}
	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			pos, neg := 0, 0
			for i := 0; i < 4; i++ {
				j := (i + 1) % 4
				cross := (pts[j][0]-pts[i][0])*(fy-pts[i][1]) - (pts[j][1]-pts[i][1])*(fx-pts[i][0])
				if cross > 0 {
					pos++
				} else if cross < 0 {
					neg++
				}
			}
			if pos == 0 || neg == 0 {
				blendPixel(img, px, py, c, 1.0)
			}
		}
	}
}

func blendPixel(img *image.RGBA, x, y int, c color.RGBA, cov float64) {
	if x < 0 || x >= ogWidth || y < 0 || y >= ogHeight || cov <= 0 {
		return
	}
	alpha := (float64(c.A) / 255.0) * cov
	if alpha <= 0 {
		return
	}
	idx := y*img.Stride + x*4
	inv := 1.0 - alpha
	img.Pix[idx] = clampByte(float64(c.R)*alpha + float64(img.Pix[idx])*inv)
	img.Pix[idx+1] = clampByte(float64(c.G)*alpha + float64(img.Pix[idx+1])*inv)
	img.Pix[idx+2] = clampByte(float64(c.B)*alpha + float64(img.Pix[idx+2])*inv)
	img.Pix[idx+3] = 255
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}
