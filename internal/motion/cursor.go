package motion

import "unicode"

type Cursor struct {
	Row, Col int
}

func (c *Cursor) ClampToLines(lines []string) {
	if c.Row < 0 {
		c.Row = 0
	}
	if c.Row >= len(lines) {
		c.Row = len(lines) - 1
	}
	line := lines[c.Row]
	maxCol := len([]rune(line)) - 1
	if maxCol < 0 {
		maxCol = 0
	}
	if c.Col < 0 {
		c.Col = 0
	}
	if c.Col > maxCol {
		c.Col = maxCol
	}
}

func (c *Cursor) MoveH(lines []string, delta int) {
	c.Col += delta
	c.ClampToLines(lines)
}

func (c *Cursor) MoveJ(lines []string) {
	c.Row++
	c.ClampToLines(lines)
}

func (c *Cursor) MoveK(lines []string) {
	c.Row--
	c.ClampToLines(lines)
}

func (c *Cursor) MoveW(lines []string) {
	runes := []rune(lines[c.Row])
	col := c.Col
	// skip current word chars
	for col < len(runes) && !isWordBoundary(runes, col) {
		col++
	}
	// skip spaces
	for col < len(runes) && unicode.IsSpace(runes[col]) {
		col++
	}
	if col >= len(runes) && c.Row < len(lines)-1 {
		c.Row++
		c.Col = 0
		return
	}
	c.Col = col
	c.ClampToLines(lines)
}

func (c *Cursor) MoveB(lines []string) {
	runes := []rune(lines[c.Row])
	col := c.Col - 1
	if col < 0 {
		if c.Row > 0 {
			c.Row--
			runes = []rune(lines[c.Row])
			c.Col = len(runes) - 1
			if c.Col < 0 {
				c.Col = 0
			}
		}
		return
	}
	// skip spaces backward
	for col > 0 && unicode.IsSpace(runes[col]) {
		col--
	}
	// skip word chars backward
	for col > 0 && !unicode.IsSpace(runes[col-1]) {
		col--
	}
	c.Col = col
}

func (c *Cursor) MoveE(lines []string) {
	runes := []rune(lines[c.Row])
	col := c.Col + 1
	if col >= len(runes) {
		return
	}
	// skip spaces
	for col < len(runes)-1 && unicode.IsSpace(runes[col]) {
		col++
	}
	// move to end of word
	for col < len(runes)-1 && !unicode.IsSpace(runes[col+1]) {
		col++
	}
	c.Col = col
}

func (c *Cursor) MoveLineStart() {
	c.Col = 0
}

func (c *Cursor) MoveLineEnd(lines []string) {
	runes := []rune(lines[c.Row])
	if len(runes) == 0 {
		c.Col = 0
	} else {
		c.Col = len(runes) - 1
	}
}

func (c *Cursor) MoveFileStart() {
	c.Row = 0
	c.Col = 0
}

func (c *Cursor) MoveFileEnd(lines []string) {
	c.Row = len(lines) - 1
	c.Col = 0
}

func (c *Cursor) FindChar(lines []string, ch rune) bool {
	runes := []rune(lines[c.Row])
	for i := c.Col + 1; i < len(runes); i++ {
		if runes[i] == ch {
			c.Col = i
			return true
		}
	}
	return false
}

func isWordBoundary(runes []rune, col int) bool {
	if col >= len(runes) {
		return true
	}
	if unicode.IsSpace(runes[col]) {
		return true
	}
	if col+1 < len(runes) && unicode.IsSpace(runes[col+1]) {
		return true
	}
	return false
}
