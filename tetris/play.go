package tetris

import (
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// Live play timing. The fall step comes on a timer so a piece keeps moving
// when no key is pressed, and the demo plays at a pace that can be followed.
const (
	playFallInterval     = 600 * time.Millisecond
	autoplayMoveInterval = 120 * time.Millisecond
	autoplayRestartDelay = 3 * time.Second
)

// pieceColors color the blocks by the piece they came from, I O T S Z J L.
var pieceColors = [PieceKindCount]color.Color{
	color.Aqua, color.Yellow, color.Fuchsia, color.Lime,
	color.Red, color.Blue, color.Orange,
}

// Run plays the game on the given screen until the user presses Escape or
// Ctrl-C, or the screen goes away. Q is a move here, so it does not quit.
//
// Until the first key the game plays itself. Like the animations, it never
// calls Init or Fini: the screen belongs to the caller.
func Run(screen tcell.Screen, seed int64) error {
	return Play(screen, seed, nil)
}

// Play is Run with a recorder. When the user quits, record, if it is not nil,
// is given the seed and the moves of the last game the user played, live keys
// and timed falls alike, ready for MoveRecordText.
func Play(screen tcell.Screen, seed int64, record func(seed int64, moves []byte)) error {
	screen.HideCursor()
	events := screen.EventQ()

	gameSeed := seed
	game := New(gameSeed)
	autoplay := true
	var autoplayMoves, playedMoves []byte
	var overSince time.Time

	fallTicker := time.NewTicker(playFallInterval)
	defer fallTicker.Stop()
	autoplayTicker := time.NewTicker(autoplayMoveInterval)
	defer autoplayTicker.Stop()

	quit := func() error {
		soundMusicStop()
		if record != nil && !autoplay {
			record(gameSeed, playedMoves)
		}
		return nil
	}
	turn := func(move byte) {
		if game.Over {
			return
		}
		before := game.Score
		game.Turn(move)
		switch {
		case game.Over:
			soundMusicStop()
			soundEffectPlay(SoundEffectGameOver)
		case game.Score.RowsClearedCount != before.RowsClearedCount:
			soundEffectPlay(SoundEffectRowsClear)
		case game.Score.BlocksPlacedCount != before.BlocksPlacedCount:
			soundEffectPlay(SoundEffectLock)
		}
		playedMoves = append(playedMoves, move)
	}
	humanGameStart := func() {
		if !autoplay {
			gameSeed++
		}
		autoplay = false
		game = New(gameSeed)
		playedMoves = playedMoves[:0]
		fallTicker.Reset(playFallInterval)
		soundMusicStart()
	}

	soundMusicStart()
	screenDraw(screen, game, autoplay)
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return quit()
			}
			switch ev := ev.(type) {
			case *tcell.EventKey:
				if !ev.Pressed() {
					continue
				}
				if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC {
					return quit()
				}
				if strings.EqualFold(ev.Str(), "m") {
					soundMuteToggle(autoplay || !game.Over)
					break
				}
				switch {
				case autoplay:
					humanGameStart()
				case game.Over:
					if ev.Key() == tcell.KeyEnter {
						humanGameStart()
					}
				default:
					if move, found := keyMove(ev); found {
						turn(move)
					}
				}
			case *tcell.EventResize:
				screen.Sync()
			}
		case <-fallTicker.C:
			if autoplay || game.Over {
				continue
			}
			turn(MoveFall)
		case now := <-autoplayTicker.C:
			if !autoplay {
				continue
			}
			if game.Over {
				if overSince.IsZero() {
					overSince = now
				} else if now.Sub(overSince) >= autoplayRestartDelay {
					gameSeed++
					game = New(gameSeed)
					overSince = time.Time{}
				}
				break
			}
			if len(autoplayMoves) == 0 {
				autoplayMoves = AutoplayMovesPlan(game)
			}
			blocksBefore := game.Score.BlocksPlacedCount
			game.Turn(autoplayMoves[0])
			autoplayMoves = autoplayMoves[1:]
			if game.Score.BlocksPlacedCount != blocksBefore {
				autoplayMoves = nil
			}
		}
		screenDraw(screen, game, autoplay)
		// Under js/wasm the page only gets the thread back when every
		// goroutine blocks; see the same sleep in canvas.run.
		time.Sleep(time.Millisecond)
	}
}

// keyMove maps a key to a move: the letters of the move file, Space for a
// fall, and the arrows, with Up rotating right and Down dropping.
func keyMove(ev *tcell.EventKey) (byte, bool) {
	switch ev.Key() {
	case tcell.KeyLeft:
		return MoveLeft, true
	case tcell.KeyRight:
		return MoveRight, true
	case tcell.KeyUp:
		return MoveRotateRight, true
	case tcell.KeyDown:
		return MoveDrop, true
	}
	switch strings.ToUpper(ev.Str()) {
	case "A":
		return MoveLeft, true
	case "D":
		return MoveRight, true
	case "Q":
		return MoveRotateLeft, true
	case "E":
		return MoveRotateRight, true
	case "S":
		return MoveDrop, true
	case " ":
		return MoveFall, true
	}
	return 0, false
}

// screenDraw draws the board centered, each cell two columns wide so the
// blocks come out square, with the score and a line of help below.
func screenDraw(screen tcell.Screen, game *Game, autoplay bool) {
	screen.Clear()
	cols, rows := screen.Size()
	width := (BoardColumnCount + 2) * 2
	height := BoardRowCount + 2 + 2
	left := (cols - width) / 2
	top := (rows - height) / 2
	if left < 0 {
		left = 0
	}
	if top < 0 {
		top = 0
	}
	borderStyle := tcell.StyleDefault.Foreground(color.Gray).Background(color.Gray)
	cellDraw := func(column, row int, style tcell.Style) {
		x, y := left+column*2, top+row
		screen.SetContent(x, y, ' ', nil, style)
		screen.SetContent(x+1, y, ' ', nil, style)
	}
	for row := 0; row < BoardRowCount+2; row++ {
		for column := 0; column < BoardColumnCount+2; column++ {
			if row == 0 || row == BoardRowCount+1 || column == 0 || column == BoardColumnCount+1 {
				cellDraw(column, row, borderStyle)
				continue
			}
			if kind := game.CellKind(column-1, row-1); kind != 0 {
				cellDraw(column, row, tcell.StyleDefault.Background(pieceColors[kind-1]))
			}
		}
	}
	score := game.Score
	textDraw(screen, left, top+BoardRowCount+2, tcell.StyleDefault,
		"rows "+strconv.Itoa(score.RowsClearedCount)+"  blocks "+strconv.Itoa(score.BlocksPlacedCount)+"  turns "+strconv.Itoa(score.TurnsSurvivedCount))
	help := "A D move  Q E rotate  Space fall  S drop  M mute  Esc quit"
	switch {
	case autoplay:
		help = "demo: press any key to play, M to mute"
	case game.Over:
		help = "game over: Enter for a new game, Esc to quit"
	}
	textDraw(screen, left, top+BoardRowCount+3, tcell.StyleDefault.Foreground(color.Gray), help)
	screen.Show()
}

func textDraw(screen tcell.Screen, x, y int, style tcell.Style, text string) {
	for i, r := range text {
		screen.SetContent(x+i, y, r, nil, style)
	}
}
