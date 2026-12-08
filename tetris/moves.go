package tetris

import (
	"fmt"
	"strconv"
	"strings"
)

// MoveRecordText is a recorded game as a move file: the seed in decimal on the
// first line, then the moves, one character per turn, on the second.
func MoveRecordText(seed int64, moves []byte) string {
	return strconv.FormatInt(seed, 10) + "\n" + string(moves) + "\n"
}

// MoveRecordParse reads a move file. Line breaks and spaces among the moves
// are ignored, so a long game can be wrapped; any other byte that is not a
// move is an error.
func MoveRecordParse(text string) (seed int64, moves []byte, err error) {
	seedLine, rest, _ := strings.Cut(text, "\n")
	seed, err = strconv.ParseInt(strings.TrimSpace(seedLine), 10, 64)
	if err != nil {
		return 0, nil, fmt.Errorf("move file: the first line is not a seed: %w", err)
	}
	for i := 0; i < len(rest); i++ {
		move := rest[i]
		switch {
		case move == '\n' || move == '\r' || move == ' ':
		case MoveValid(move):
			moves = append(moves, move)
		default:
			return 0, nil, fmt.Errorf("move file: byte %q at %d is not a move", move, len(seedLine)+1+i)
		}
	}
	return seed, moves, nil
}

// ReplayFramesText plays moves on a new game from seed and returns the frame
// before the first move and after every move, each followed by an empty line.
// It stops after the frame that shows the game over.
func ReplayFramesText(seed int64, moves []byte) string {
	g := New(seed)
	var b strings.Builder
	b.WriteString(g.FrameText())
	b.WriteByte('\n')
	for _, move := range moves {
		if g.Over {
			break
		}
		g.Turn(move)
		b.WriteString(g.FrameText())
		b.WriteByte('\n')
	}
	return b.String()
}
