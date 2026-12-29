package actions

import "bytes"

const (
	BoxCount = 1_000_000
	Waves    = "waves"
	Tiles    = "tiles"
	Diamonds = "diamonds"
)

// The first checkbox occupies the least significant bit of the first byte.
func GenerateBoard(pattern string, columns int) []byte {
	// Repeat two periods so even a 10-column pattern ends on a byte boundary.
	rows := 20
	if pattern == Tiles {
		rows = 12
	}
	tile := make([]byte, rows*columns/8)
	wave := [...]int{3, 2, 1, 1, 0, 0, 0, 1, 1, 2, 3, 4, 5, 5, 6, 6, 6, 5, 5, 4}

	for row := range rows {
		for x := range columns {
			var checked bool
			switch pattern {
			case Waves:
				checked = (row+wave[x%len(wave)])%10 < 3
			case Tiles:
				checked = (x/3+row/3)%2 == 0
			case Diamonds:
				checked = distance(x)+distance(row) <= 3
			}
			if checked {
				i := row*columns + x
				tile[i/8] |= 1 << (i % 8)
			}
		}
	}

	const length = BoxCount / 8
	return bytes.Repeat(tile, (length+len(tile)-1)/len(tile))[:length]
}

func distance(n int) int {
	offset := n%10 - 4
	return max(offset, -offset)
}
