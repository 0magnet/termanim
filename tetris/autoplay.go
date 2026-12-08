package tetris

// AutoplayMovesPlan chooses where the falling piece should land and returns
// the moves that take it there: the rotations, the steps sideways, then a drop.
//
// It plays the demo shown before anyone presses a key, and it makes long games
// for the tests. It looks one piece ahead and scores each landing with the
// usual four measures of a stack (rows cleared, total height, holes and
// bumpiness), in whole numbers so that it decides the same way everywhere.
//
// The plan ignores the row the piece falls with each turn. That only matters
// when the stack is near the top, where a plan can end up blocked; the drop at
// its end still locks the piece and the next plan starts fresh.
func AutoplayMovesPlan(g *Game) []byte {
	if g.Over {
		return nil
	}
	bestScore, bestRotation, bestColumn, found := 0, 0, 0, false
	for rotation := 0; rotation < 4; rotation++ {
		for column := -3; column < BoardColumnCount; column++ {
			if !g.pieceFits(rotation, column, g.pieceRow) {
				continue
			}
			row := g.pieceRow
			for g.pieceFits(rotation, column, row+1) {
				row++
			}
			score := g.autoplayLandingScore(rotation, column, row)
			if !found || score > bestScore {
				bestScore, bestRotation, bestColumn, found = score, rotation, column, true
			}
		}
	}
	if !found {
		return []byte{MoveDrop}
	}
	var moves []byte
	switch bestRotation {
	case 1:
		moves = append(moves, MoveRotateRight)
	case 2:
		moves = append(moves, MoveRotateRight, MoveRotateRight)
	case 3:
		moves = append(moves, MoveRotateLeft)
	}
	for column := g.pieceColumn; column < bestColumn; column++ {
		moves = append(moves, MoveRight)
	}
	for column := g.pieceColumn; column > bestColumn; column-- {
		moves = append(moves, MoveLeft)
	}
	return append(moves, MoveDrop)
}

// autoplayLandingScore scores the board the falling piece would leave if it
// locked at rotation, column and row. Higher is better.
func (g *Game) autoplayLandingScore(rotation, column, row int) int {
	board := g.board
	for _, cell := range g.pieceCells(rotation, column, row) {
		board[cell.row][cell.column] = 1
	}
	rowsCleared := 0
	for r := 0; r < BoardRowCount; r++ {
		full := true
		for c := 0; c < BoardColumnCount; c++ {
			if board[r][c] == 0 {
				full = false
				break
			}
		}
		if full {
			rowsCleared++
		}
	}
	heightTotal, holeCount, bumpiness, previousHeight := 0, 0, 0, -1
	for c := 0; c < BoardColumnCount; c++ {
		height := 0
		for r := 0; r < BoardRowCount; r++ {
			if board[r][c] != 0 {
				if height == 0 {
					height = BoardRowCount - r
				}
			} else if height != 0 {
				holeCount++
			}
		}
		heightTotal += height
		if previousHeight >= 0 {
			step := height - previousHeight
			if step < 0 {
				step = -step
			}
			bumpiness += step
		}
		previousHeight = height
	}
	return 76*rowsCleared - 51*heightTotal - 36*holeCount - 18*bumpiness
}
