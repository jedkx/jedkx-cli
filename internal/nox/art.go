// Package nox holds the original block art shared by the launcher and Claude.
package nox

import "strings"

const (
	Width  = 34
	height = 12
)

type Sprite []string

var (
	EyeOpen   = Sprite{" ▄████▄ ", "███  ███", "███  ███", " ▀████▀ "}
	EyeLeft   = Sprite{" ▄████▄ ", "██  ████", "██  ████", " ▀████▀ "}
	EyeRight  = Sprite{" ▄████▄ ", "████  ██", "████  ██", " ▀████▀ "}
	EyeHalf   = Sprite{"        ", "▄▄▄▄▄▄▄▄", "▀██  ██▀", "        "}
	EyeClosed = Sprite{"        ", "        ", "▄▄▄▄▄▄▄▄", "        "}
	EyeHappy  = Sprite{"        ", " ▄████▄ ", "██▀  ▀██", "        "}
	EyeWide   = Sprite{" ▄████▄ ", "██    ██", "██    ██", " ▀████▀ "}

	MouthSmile = Sprite{"▄      ▄", " ▀▄▄▄▄▀ "}
	MouthSmall = Sprite{"        ", "  ▄▄▄▄  "}
	MouthOpen  = Sprite{" ▄████▄ ", "████████", " ▀████▀ "}
	MouthChew  = Sprite{"        ", " ▄▄▄▄▄▄ "}
)

func Pose(left, right, mouth Sprite) []string {
	grid := make([][]rune, height)
	for y := range grid {
		grid[y] = []rune(strings.Repeat(" ", Width))
	}
	stamp := func(s Sprite, x, y int) {
		for row, line := range s {
			for col, r := range []rune(line) {
				if r != ' ' {
					grid[y+row][x+col] = r
				}
			}
		}
	}
	stamp(left, 3, 3)
	stamp(right, 23, 3)
	stamp(mouth, 13, 8)
	out := make([]string, height)
	for i, r := range grid {
		out[i] = strings.TrimRight(string(r), " ")
	}
	// top rows are empty in the original canvas; keep only rows 2..10 to save space
	return out[2:11]
}

const CompactWidth = 14
const CompactHeight = 4

// Compact scales the original two-pixel block canvas into quadrant characters.
func Compact(pose []string) []string {
	const firstColumn = 3
	const quadrants = " ▘▝▀▖▌▞▛▗▚▐▜▄▙▟█"
	glyphs := []rune(quadrants)
	grid := make([][]rune, len(pose))
	for i, row := range pose {
		grid[i] = []rune(row)
	}
	lit := func(x, y int) bool {
		if y/2 >= len(grid) || x >= len(grid[y/2]) {
			return false
		}
		switch grid[y/2][x] {
		case '█':
			return true
		case '▀':
			return y%2 == 0
		case '▄':
			return y%2 == 1
		}
		return false
	}
	rows := make([]string, CompactHeight)
	for row := range rows {
		line := make([]rune, CompactWidth)
		for column := range line {
			mask := 0
			for bit := range 4 {
				x := firstColumn + column*2 + bit%2
				y := 2 + row*4 + (bit/2)*2
				if lit(x, y) || lit(x, y+1) {
					mask |= 1 << bit
				}
			}
			line[column] = glyphs[mask]
		}
		rows[row] = strings.TrimRight(string(line), " ")
	}
	return rows
}
