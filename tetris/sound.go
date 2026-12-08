package tetris

// SoundEffect names a short sound the game asks for.
type SoundEffect int

// The sound effects: a piece locked, rows cleared, the game ended.
const (
	SoundEffectLock SoundEffect = iota + 1
	SoundEffectRowsClear
	SoundEffectGameOver
)

// SoundOutput plays the music and the effects of the game. A terminal has
// no sound, so it is nil there and the game is silent; the browser build
// sets one that uses Web Audio.
type SoundOutput interface {
	MusicStart()
	MusicStop()
	EffectPlay(effect SoundEffect)
}

// Sound is the sound output of Play, nil for none.
var Sound SoundOutput

// soundMuted is toggled by M and lasts until the program exits.
var soundMuted bool

// soundMusicPlaying keeps the tune going, rather than restarting it, when
// the user takes over from the demo.
var soundMusicPlaying bool

func soundMusicStart() {
	if Sound != nil && !soundMuted && !soundMusicPlaying {
		Sound.MusicStart()
		soundMusicPlaying = true
	}
}

func soundMusicStop() {
	if Sound != nil && soundMusicPlaying {
		Sound.MusicStop()
		soundMusicPlaying = false
	}
}

func soundEffectPlay(effect SoundEffect) {
	if Sound != nil && !soundMuted {
		Sound.EffectPlay(effect)
	}
}

// soundMuteToggle mutes or unmutes, restarting the music on unmute when it
// should be playing.
func soundMuteToggle(musicWanted bool) {
	soundMuted = !soundMuted
	switch {
	case soundMuted:
		soundMusicStop()
	case musicWanted:
		soundMusicStart()
	}
}
