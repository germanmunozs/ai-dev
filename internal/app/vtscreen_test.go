package app

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// vtScreen is the part of a VT terminal ConPTY's output needs: printable
// text, carriage return, line feed with scrolling, backspace, tab, cursor
// position and moves, erase in display and line, erase characters. Colors,
// modes and OSC strings are skipped. Every character takes one cell.
type vtScreen struct {
	cols, rows int
	cells      [][]rune
	row, col   int
	pending    []byte
}

func newVTScreen(cols, rows int) *vtScreen {
	s := &vtScreen{}
	s.resize(cols, rows)
	return s
}

func (s *vtScreen) resize(cols, rows int) {
	cells := make([][]rune, rows)
	for r := range cells {
		cells[r] = make([]rune, cols)
		for c := range cells[r] {
			cells[r][c] = ' '
			if r < len(s.cells) && c < len(s.cells[r]) {
				cells[r][c] = s.cells[r][c]
			}
		}
	}
	s.cols, s.rows, s.cells = cols, rows, cells
	s.row, s.col = min(s.row, rows-1), min(s.col, cols-1)
}

func (s *vtScreen) text() string {
	lines := make([]string, s.rows)
	for r, line := range s.cells {
		lines[r] = strings.TrimRight(string(line), " ")
	}
	return strings.Join(lines, "\n")
}

func (s *vtScreen) newline() {
	if s.row < s.rows-1 {
		s.row++
		return
	}
	copy(s.cells, s.cells[1:])
	blank := make([]rune, s.cols)
	for c := range blank {
		blank[c] = ' '
	}
	s.cells[s.rows-1] = blank
}

func (s *vtScreen) clear(row, from, to int) {
	for c := max(from, 0); c < min(to, s.cols); c++ {
		s.cells[row][c] = ' '
	}
}

func (s *vtScreen) write(data []byte) {
	data = append(s.pending, data...)
	s.pending = nil
	for i := 0; i < len(data); {
		b := data[i]
		switch {
		case b == 0x1b:
			n, complete := s.escape(data[i:])
			if !complete {
				s.pending = append([]byte(nil), data[i:]...)
				return
			}
			i += n
			continue
		case b == '\r':
			s.col = 0
		case b == '\n':
			s.newline()
		case b == '\b':
			s.col = max(s.col-1, 0)
		case b == '\t':
			s.col = min((s.col/8+1)*8, s.cols-1)
		case b < 0x20 || b == 0x7f:
		default:
			if !utf8.FullRune(data[i:]) {
				s.pending = append([]byte(nil), data[i:]...)
				return
			}
			r, size := utf8.DecodeRune(data[i:])
			if s.col >= s.cols {
				s.col = 0
				s.newline()
			}
			s.cells[s.row][s.col] = r
			s.col++
			i += size
			continue
		}
		i++
	}
}

// escape interprets one escape sequence at the start of data and returns
// its length, or complete=false when data ends inside it.
func (s *vtScreen) escape(data []byte) (n int, complete bool) {
	if len(data) < 2 {
		return 0, false
	}
	switch data[1] {
	case '[':
		end := 2
		for end < len(data) && (data[end] < 0x40 || data[end] > 0x7e) {
			end++
		}
		if end == len(data) {
			return 0, false
		}
		s.csi(string(data[2:end]), data[end])
		return end + 1, true
	case ']', 'P', '_', '^':
		// A string, ended by BEL or ESC \.
		for end := 2; end < len(data); end++ {
			if data[end] == 0x07 {
				return end + 1, true
			}
			if data[end] == 0x1b && end+1 < len(data) && data[end+1] == '\\' {
				return end + 2, true
			}
		}
		return 0, false
	case '(', ')', '#':
		if len(data) < 3 {
			return 0, false
		}
		return 3, true
	default:
		return 2, true
	}
}

func (s *vtScreen) csi(params string, final byte) {
	if strings.HasPrefix(params, "?") || strings.HasPrefix(params, ">") {
		return // private modes
	}
	args := strings.Split(params, ";")
	arg := func(i, def int) int {
		if i >= len(args) || args[i] == "" {
			return def
		}
		v, err := strconv.Atoi(args[i])
		if err != nil {
			return def
		}
		return v
	}
	switch final {
	case 'H', 'f':
		s.row, s.col = min(max(arg(0, 1)-1, 0), s.rows-1), min(max(arg(1, 1)-1, 0), s.cols-1)
	case 'A':
		s.row = max(s.row-arg(0, 1), 0)
	case 'B':
		s.row = min(s.row+arg(0, 1), s.rows-1)
	case 'C':
		s.col = min(s.col+arg(0, 1), s.cols-1)
	case 'D':
		s.col = max(s.col-arg(0, 1), 0)
	case 'G':
		s.col = min(max(arg(0, 1)-1, 0), s.cols-1)
	case 'd':
		s.row = min(max(arg(0, 1)-1, 0), s.rows-1)
	case 'J':
		switch arg(0, 0) {
		case 0:
			s.clear(s.row, s.col, s.cols)
			for r := s.row + 1; r < s.rows; r++ {
				s.clear(r, 0, s.cols)
			}
		case 1:
			for r := 0; r < s.row; r++ {
				s.clear(r, 0, s.cols)
			}
			s.clear(s.row, 0, s.col+1)
		default:
			for r := range s.rows {
				s.clear(r, 0, s.cols)
			}
		}
	case 'K':
		switch arg(0, 0) {
		case 0:
			s.clear(s.row, s.col, s.cols)
		case 1:
			s.clear(s.row, 0, s.col+1)
		default:
			s.clear(s.row, 0, s.cols)
		}
	case 'X':
		s.clear(s.row, s.col, s.col+arg(0, 1))
	}
}
