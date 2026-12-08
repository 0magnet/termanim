// Package tetris is a falling-block game on a fixed 10 by 16 grid, played one
// atomic move per turn.
//
// # WHY TURNS AND NOT TIME
//
// Every other package here advances by elapsed time. This one advances by
// moves, and only by moves, so a game is a pure function of its seed and the
// moves played. The same moves always give the same frames, byte for byte.
// That is what lets a game be recorded and replayed, and what lets a port of
// it to another language (skycoin-cx-agents#79, in CX) be checked against
// this one by comparing text.
//
// Live play keeps the feel of a real game by putting a fall into the move
// stream on a timer. The timer is outside the rules: the fall it adds is an
// ordinary move and lands in the recording like any key.
//
// # THE RULES
//
// A turn is one move followed by a fall of one row:
//
//	A      left, then fall
//	D      right, then fall
//	Q      rotate left, then fall
//	E      rotate right, then fall
//	_      no move, fall (the Space key)
//	S      drop: fall until the piece locks
//
// A move that does not fit is skipped and the fall still happens. A piece
// that cannot fall locks: its cells join the board, full rows are removed and
// the rows above come down, and the next piece appears at the top. If it does
// not fit there, the game is over. Because every turn falls, every piece locks
// within BoardRowCount turns and every game ends.
package tetris

import (
	"fmt"
	"strings"
)

// The board, in cells.
const (
	BoardColumnCount = 10
	BoardRowCount    = 16
)

// The moves, as they are written in a move file.
const (
	MoveLeft        = 'A'
	MoveRight       = 'D'
	MoveRotateLeft  = 'Q'
	MoveRotateRight = 'E'
	MoveFall        = '_'
	MoveDrop        = 'S'
)

// MoveValid reports whether move is one of the six moves.
func MoveValid(move byte) bool {
	switch move {
	case MoveLeft, MoveRight, MoveRotateLeft, MoveRotateRight, MoveFall, MoveDrop:
		return true
	}
	return false
}

// pieceCell is one cell of a piece, column then row, inside its box.
type pieceCell struct{ column, row int }

// pieceShape is a piece in its spawn rotation: the side of the square box it
// rotates in, and its four cells.
type pieceShape struct {
	boxSize int
	cells   [4]pieceCell
}

// pieceShapes are the seven pieces, I O T S Z J L, in the order the random
// number picks them.
var pieceShapes = [7]pieceShape{
	{4, [4]pieceCell{{0, 1}, {1, 1}, {2, 1}, {3, 1}}},
	{2, [4]pieceCell{{0, 0}, {1, 0}, {0, 1}, {1, 1}}},
	{3, [4]pieceCell{{1, 0}, {0, 1}, {1, 1}, {2, 1}}},
	{3, [4]pieceCell{{1, 0}, {2, 0}, {0, 1}, {1, 1}}},
	{3, [4]pieceCell{{0, 0}, {1, 0}, {1, 1}, {2, 1}}},
	{3, [4]pieceCell{{0, 0}, {0, 1}, {1, 1}, {2, 1}}},
	{3, [4]pieceCell{{2, 0}, {0, 1}, {1, 1}, {2, 1}}},
}

// PieceKindCount is the number of pieces.
const PieceKindCount = len(pieceShapes)

// Score is the three counts a game is measured by.
type Score struct {
	// RowsClearedCount is the full rows removed.
	RowsClearedCount int
	// BlocksPlacedCount is the pieces locked into the board.
	BlocksPlacedCount int
	// TurnsSurvivedCount is the moves played before the game ended.
	TurnsSurvivedCount int
}

// Game is one game. The zero value is not usable; call New.
type Game struct {
	// board holds 0 for an empty cell and the piece kind plus one for a
	// filled one, so a screen can color a block by the piece it came from.
	board [BoardRowCount][BoardColumnCount]int

	pieceKind     int
	pieceRotation int // 0 to 3, clockwise turns from the spawn rotation
	pieceColumn   int // column of the left side of the piece box
	pieceRow      int // row of the top of the piece box

	randomState uint32

	Score Score
	// Over is set when a new piece does not fit. No move changes the game
	// after that.
	Over bool
}

// New starts a game. The seed alone decides the order of the pieces.
func New(seed int64) *Game {
	// The low 32 bits are the generator state; a port truncates the same way.
	g := &Game{randomState: uint32(seed)} //nolint:gosec
	g.pieceSpawn()
	return g
}

// randomNext advances the generator and returns the next piece kind.
//
// A linear congruential generator, the constants of the C standard's example
// rand (ISO/IEC 9899, 7.22.2.2), on 32-bit unsigned arithmetic that wraps. It
// is chosen for being a few lines that come out the same in any language,
// which matters more here than the quality of its numbers.
func (g *Game) randomNext() int {
	g.randomState = g.randomState*1103515245 + 12345
	return int((g.randomState >> 16) % uint32(PieceKindCount))
}

// pieceCells returns the board positions of the falling piece if it were at
// rotation, column and row.
func (g *Game) pieceCells(rotation, column, row int) [4]pieceCell {
	shape := pieceShapes[g.pieceKind]
	var cells [4]pieceCell
	for i, cell := range shape.cells {
		c, r := cell.column, cell.row
		for turn := 0; turn < rotation; turn++ {
			c, r = shape.boxSize-1-r, c
		}
		cells[i] = pieceCell{column + c, row + r}
	}
	return cells
}

// pieceFits reports whether the falling piece fits at rotation, column and
// row: every cell inside the board and on an empty cell.
func (g *Game) pieceFits(rotation, column, row int) bool {
	for _, cell := range g.pieceCells(rotation, column, row) {
		if cell.column < 0 || cell.column >= BoardColumnCount || cell.row < 0 || cell.row >= BoardRowCount {
			return false
		}
		if g.board[cell.row][cell.column] != 0 {
			return false
		}
	}
	return true
}

// pieceSpawn puts the next piece at the top, centered, and ends the game if it
// does not fit.
func (g *Game) pieceSpawn() {
	g.pieceKind = g.randomNext()
	g.pieceRotation = 0
	g.pieceColumn = (BoardColumnCount - pieceShapes[g.pieceKind].boxSize) / 2
	g.pieceRow = 0
	if !g.pieceFits(g.pieceRotation, g.pieceColumn, g.pieceRow) {
		g.Over = true
	}
}

// pieceLock writes the falling piece into the board, removes the full rows and
// spawns the next piece.
func (g *Game) pieceLock() {
	for _, cell := range g.pieceCells(g.pieceRotation, g.pieceColumn, g.pieceRow) {
		g.board[cell.row][cell.column] = g.pieceKind + 1
	}
	g.Score.BlocksPlacedCount++
	g.Score.RowsClearedCount += g.rowsFullRemove()
	g.pieceSpawn()
}

// rowsFullRemove removes every full row, moves the rows above it down, and
// returns how many it removed.
func (g *Game) rowsFullRemove() int {
	removed := 0
	target := BoardRowCount - 1
	for source := BoardRowCount - 1; source >= 0; source-- {
		full := true
		for column := 0; column < BoardColumnCount; column++ {
			if g.board[source][column] == 0 {
				full = false
				break
			}
		}
		if full {
			removed++
			continue
		}
		g.board[target] = g.board[source]
		target--
	}
	for ; target >= 0; target-- {
		g.board[target] = [BoardColumnCount]int{}
	}
	return removed
}

// pieceFall moves the piece down one row, or locks it where it is when it
// cannot fall.
func (g *Game) pieceFall() {
	if g.pieceFits(g.pieceRotation, g.pieceColumn, g.pieceRow+1) {
		g.pieceRow++
		return
	}
	g.pieceLock()
}

// Turn plays one move. A game that is over ignores every move, and so does a
// byte that is not a move.
func (g *Game) Turn(move byte) {
	if g.Over || !MoveValid(move) {
		return
	}
	g.Score.TurnsSurvivedCount++
	rotation, column := g.pieceRotation, g.pieceColumn
	switch move {
	case MoveLeft:
		column--
	case MoveRight:
		column++
	case MoveRotateLeft:
		rotation = (rotation + 3) % 4
	case MoveRotateRight:
		rotation = (rotation + 1) % 4
	case MoveDrop:
		for g.pieceFits(g.pieceRotation, g.pieceColumn, g.pieceRow+1) {
			g.pieceRow++
		}
		g.pieceLock()
		return
	}
	if g.pieceFits(rotation, column, g.pieceRow) {
		g.pieceRotation, g.pieceColumn = rotation, column
	}
	g.pieceFall()
}

// CellKind returns what is drawn at a cell: 0 for empty, or the kind plus one
// of the piece the block belongs to, the falling piece included.
func (g *Game) CellKind(column, row int) int {
	if !g.Over {
		for _, cell := range g.pieceCells(g.pieceRotation, g.pieceColumn, g.pieceRow) {
			if cell.column == column && cell.row == row {
				return g.pieceKind + 1
			}
		}
	}
	return g.board[row][column]
}

// FrameText is the game as text: the board in a border of '#', 'X' for a
// block and a space for an empty cell, then the score, then "game over" once
// it is. Every line ends in a newline.
//
// This is the output a port must reproduce byte for byte.
func (g *Game) FrameText() string {
	var b strings.Builder
	border := strings.Repeat("#", BoardColumnCount+2) + "\n"
	b.WriteString(border)
	for row := 0; row < BoardRowCount; row++ {
		b.WriteByte('#')
		for column := 0; column < BoardColumnCount; column++ {
			if g.CellKind(column, row) != 0 {
				b.WriteByte('X')
			} else {
				b.WriteByte(' ')
			}
		}
		b.WriteString("#\n")
	}
	b.WriteString(border)
	fmt.Fprintf(&b, "rows %d  blocks %d  turns %d\n",
		g.Score.RowsClearedCount, g.Score.BlocksPlacedCount, g.Score.TurnsSurvivedCount)
	if g.Over {
		b.WriteString("game over\n")
	}
	return b.String()
}
