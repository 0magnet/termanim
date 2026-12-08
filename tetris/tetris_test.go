package tetris

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"

	"github.com/0magnet/termanim/internal/simscreen"
)

func TestFourRotationsReturnEveryPieceToItsStart(t *testing.T) {
	for kind := 0; kind < PieceKindCount; kind++ {
		g := &Game{pieceKind: kind}
		if g.pieceCells(0, 3, 0) != g.pieceCells(4, 3, 0) {
			t.Errorf("piece %d: four turns moved it", kind)
		}
		if kind != 1 && g.pieceCells(0, 3, 0) == g.pieceCells(1, 3, 0) {
			t.Errorf("piece %d: one turn did not move it", kind)
		}
	}
}

func TestAFullRowIsRemovedAndTheRowsAboveComeDown(t *testing.T) {
	g := New(1)
	bottom := BoardRowCount - 1
	for column := 0; column < BoardColumnCount; column++ {
		g.board[bottom][column] = 1
	}
	g.board[bottom-1][4] = 2
	removed := g.rowsFullRemove()
	if removed != 1 {
		t.Fatalf("removed %d rows, want 1", removed)
	}
	if g.board[bottom][4] != 2 {
		t.Errorf("the block above the full row did not come down")
	}
	for column := 0; column < BoardColumnCount; column++ {
		if column != 4 && g.board[bottom][column] != 0 {
			t.Errorf("column %d of the bottom row is still filled", column)
		}
	}
}

func TestEveryGameEndsWithoutAnyMoveButFalling(t *testing.T) {
	g := New(42)
	limit := BoardRowCount * BoardRowCount * BoardColumnCount
	for turn := 0; turn < limit && !g.Over; turn++ {
		g.Turn(MoveFall)
	}
	if !g.Over {
		t.Fatalf("still playing after %d falls", limit)
	}
	if g.Score.TurnsSurvivedCount == 0 || g.Score.BlocksPlacedCount == 0 {
		t.Errorf("score %+v", g.Score)
	}
	before := g.Score
	g.Turn(MoveDrop)
	if g.Score != before {
		t.Errorf("a move changed a game that is over")
	}
}

func TestEveryTurnCountsAndAMoveThatDoesNotFitStillFalls(t *testing.T) {
	g := New(3)
	for i := 0; i < BoardColumnCount; i++ {
		g.Turn(MoveLeft)
	}
	if g.Score.TurnsSurvivedCount != BoardColumnCount {
		t.Errorf("turns %d, want %d", g.Score.TurnsSurvivedCount, BoardColumnCount)
	}
	if g.pieceColumn > 0 && g.pieceCells(g.pieceRotation, g.pieceColumn-1, g.pieceRow)[0].column >= 0 {
		t.Errorf("the piece did not reach the left wall")
	}
}

// autoplayGameMoves plays a whole game with the autoplay and returns its moves.
func autoplayGameMoves(seed int64, limit int) []byte {
	g := New(seed)
	var moves []byte
	for len(moves) < limit && !g.Over {
		blocksBefore := g.Score.BlocksPlacedCount
		for _, move := range AutoplayMovesPlan(g) {
			g.Turn(move)
			moves = append(moves, move)
			if g.Score.BlocksPlacedCount != blocksBefore {
				break
			}
		}
	}
	return moves
}

func TestTheAutoplayClearsRows(t *testing.T) {
	moves := autoplayGameMoves(7, 3000)
	g := New(7)
	for _, move := range moves {
		g.Turn(move)
	}
	if g.Score.RowsClearedCount < 10 {
		t.Errorf("the autoplay cleared %d rows in %d turns", g.Score.RowsClearedCount, len(moves))
	}
}

func TestTheSameMovesGiveTheSameFrames(t *testing.T) {
	moves := autoplayGameMoves(11, 2000)
	first := ReplayFramesText(11, moves)
	second := ReplayFramesText(11, moves)
	if first != second {
		t.Fatal("two replays of the same moves differ")
	}
	if ReplayFramesText(12, moves) == first {
		t.Error("a different seed gave the same game")
	}
	if frames := strings.Count(first, "\n\n"); frames != len(moves)+1 && !strings.Contains(first, "game over") {
		t.Errorf("%d frames for %d moves", frames, len(moves))
	}
}

func TestAMoveFileReadsBackAsWritten(t *testing.T) {
	moves := []byte("ADQE_SAD_")
	seed, parsed, err := MoveRecordParse(MoveRecordText(-5, moves))
	if err != nil || seed != -5 || string(parsed) != string(moves) {
		t.Fatalf("got %d %q %v", seed, parsed, err)
	}
	if _, parsed, err = MoveRecordParse("9\nAD\nQE\n"); err != nil || string(parsed) != "ADQE" {
		t.Errorf("a wrapped move line: %q %v", parsed, err)
	}
	if _, _, err = MoveRecordParse("9\nAX\n"); err == nil {
		t.Error("X was taken as a move")
	}
	if _, _, err = MoveRecordParse("nine\nAD\n"); err == nil {
		t.Error("a first line that is not a seed was taken")
	}
}

// The frame of a known game, which pins the rules: the board, the piece order
// of the generator and the score line. A port is checked against
// ReplayFramesText, and this is a fixed point of it.
func TestAKnownGameGivesItsKnownFrame(t *testing.T) {
	g := New(1)
	for _, move := range []byte("SSAAAASDDDDS") {
		g.Turn(move)
	}
	want := "" +
		"############\n" +
		"#          #\n" +
		"#   XXXX   #\n" +
		strings.Repeat("#          #\n", 10) +
		"#   X      #\n" +
		"#   XXX    #\n" +
		"#X   XX  X #\n" +
		"#XXXXX  XXX#\n" +
		"############\n" +
		"rows 0  blocks 4  turns 12\n"
	if got := g.FrameText(); got != want {
		t.Fatalf("frame:\n%s", got)
	}
	if g.Score != (Score{RowsClearedCount: 0, BlocksPlacedCount: 4, TurnsSurvivedCount: 12}) {
		t.Errorf("score %+v", g.Score)
	}
}

// A game played live on a screen, recorded, and replayed twice: the three
// must agree, and the recording must hold the keys that were pressed.
func TestALiveGameRecordsAndReplaysTheSame(t *testing.T) {
	screen := simscreen.NewScreen()
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()

	var recordedSeed int64
	var recordedMoves []byte
	done := make(chan error, 1)
	go func() {
		done <- Play(screen, 5, func(seed int64, moves []byte) {
			recordedSeed, recordedMoves = seed, append([]byte(nil), moves...)
		})
	}()

	keys := []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, "x", tcell.ModNone), // leaves the demo
		tcell.NewEventKey(tcell.KeyRune, "a", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, "q", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, "e", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, "d", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, "s", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyEscape, "", tcell.ModNone),
	}
	for _, key := range keys {
		screen.EventQ() <- key
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Play did not return on Escape")
	}

	var pressed []byte
	for _, move := range recordedMoves {
		if move != MoveFall {
			pressed = append(pressed, move)
		}
	}
	if string(pressed) != "AQEDSAS" {
		t.Errorf("recorded moves %q, want the keys AQEDSAS among the falls", recordedMoves)
	}
	if !strings.Contains(string(recordedMoves), "_") {
		t.Errorf("the Space key was not recorded as a fall: %q", recordedMoves)
	}

	live := New(recordedSeed)
	for _, move := range recordedMoves {
		live.Turn(move)
	}
	first := ReplayFramesText(recordedSeed, recordedMoves)
	second := ReplayFramesText(recordedSeed, recordedMoves)
	if first != second {
		t.Fatal("two replays of the recording differ")
	}
	if !strings.HasSuffix(first, live.FrameText()+"\n") {
		t.Error("the replay does not end on the frame of the live game")
	}
}

func TestTheScreenShowsTheBoardTheScoreAndTheDemoPrompt(t *testing.T) {
	screen := simscreen.NewScreen()
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 25)
	screenDraw(screen, New(1), true)

	cells, cols, rows := simscreen.Contents(screen)
	var lines []string
	for y := 0; y < rows; y++ {
		var line strings.Builder
		for x := 0; x < cols; x++ {
			if r := cells[y*cols+x].Runes; len(r) > 0 {
				line.WriteRune(r[0])
			} else {
				line.WriteByte(' ')
			}
		}
		lines = append(lines, line.String())
	}
	text := strings.Join(lines, "\n")
	for _, want := range []string{"rows 0  blocks 0  turns 0", "demo: press any key to play"} {
		if !strings.Contains(text, want) {
			t.Errorf("the screen lacks %q:\n%s", want, text)
		}
	}
	borderCells, blockCells := 0, 0
	for _, cell := range cells {
		background := cell.Style.GetBackground()
		switch background {
		case color.Gray:
			borderCells++
		case pieceColors[New(1).pieceKind]:
			blockCells++
		}
	}
	if want := ((BoardColumnCount+2)*2 + BoardRowCount*2) * 2; borderCells != want {
		t.Errorf("%d border cells, want %d", borderCells, want)
	}
	if blockCells != 4*2 {
		t.Errorf("%d cells of the falling piece, want 8", blockCells)
	}
}
