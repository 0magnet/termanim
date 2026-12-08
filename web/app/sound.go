//go:build js && wasm

package app

import (
	"math"
	"sync"
	"syscall/js"
	"time"

	"github.com/0magnet/termanim/tetris"
)

// musicStepSeconds is one sixteenth note at 150 beats a minute.
const musicStepSeconds = 0.1

// musicLoopSteps is the length of the tune in sixteenth notes.
const musicLoopSteps = 424

// musicLeadOctaveShift raises the lead an octave, where a square wave
// sounds brighter.
const musicLeadOctaveShift = 12

// musicNote is a pitch as a MIDI number held for a number of sixteenths.
type musicNote struct {
	pitch int
	steps int
}

// musicBassNote is a bass pitch from a sixteenth for a number of them.
type musicBassNote struct {
	pitch int
	start int
	steps int
}

// musicLead is the melody of Hava Nagila, a traditional song in the public
// domain, in D freygish, read from the free 8notes.com score
// (https://www.8notes.com/scores/519.asp).
var musicLead = []musicNote{
	// Hava nagila, hava nagila, hava nagila ve-nismecha, twice.
	{62, 4}, {62, 6}, {66, 2}, {63, 2}, {62, 2}, {66, 4}, {66, 6}, {69, 2}, {67, 2}, {66, 2},
	{67, 4}, {67, 6}, {70, 2}, {69, 2}, {67, 2}, {66, 4}, {63, 4}, {62, 8},
	{62, 4}, {62, 6}, {66, 2}, {63, 2}, {62, 2}, {66, 4}, {66, 6}, {69, 2}, {67, 2}, {66, 2},
	{67, 4}, {67, 6}, {70, 2}, {69, 2}, {67, 2}, {66, 4}, {63, 4}, {62, 8},
	// Hava neranena, twice.
	{66, 2}, {66, 4}, {63, 2}, {62, 2}, {62, 2}, {62, 4}, {63, 2}, {63, 4}, {62, 2}, {60, 2}, {60, 2}, {60, 4},
	{60, 4}, {63, 2}, {62, 2}, {60, 4}, {67, 4}, {66, 4}, {63, 4}, {62, 8},
	{66, 2}, {66, 4}, {63, 2}, {62, 2}, {62, 2}, {62, 4}, {63, 2}, {63, 4}, {62, 2}, {60, 2}, {60, 2}, {60, 4},
	{60, 4}, {63, 2}, {62, 2}, {60, 4}, {67, 4}, {66, 4}, {63, 4}, {62, 8},
	// Uru, uru achim, b'lev sameach.
	{67, 8}, {67, 8}, {67, 4}, {67, 4}, {67, 4}, {67, 4},
	{67, 2}, {67, 2}, {70, 2}, {69, 2}, {67, 2}, {70, 2}, {69, 2}, {67, 2},
	{67, 2}, {67, 2}, {70, 2}, {69, 2}, {67, 2}, {70, 2}, {69, 2}, {67, 2},
	{69, 2}, {69, 2}, {72, 2}, {70, 2}, {69, 2}, {72, 2}, {70, 2}, {69, 2},
	{69, 2}, {69, 2}, {72, 2}, {70, 2}, {69, 2}, {72, 2}, {70, 2}, {69, 2},
	{69, 2}, {69, 2}, {74, 12}, {69, 2}, {69, 2}, {74, 12},
	{62, 4}, {62, 4}, {70, 2}, {69, 2}, {67, 2}, {66, 2}, {67, 24},
}

// musicBass is the bass of the same score. The synth plays each note as
// eighth note pulses alternating with the octave above.
var musicBass = []musicBassNote{
	{50, 0, 16}, {50, 16, 16}, {50, 32, 16}, {50, 48, 16},
	{50, 64, 4}, {45, 68, 4}, {50, 72, 4}, {45, 76, 4}, {50, 80, 4}, {45, 84, 4}, {50, 88, 4}, {45, 92, 4},
	{51, 96, 4}, {46, 100, 4}, {51, 104, 4}, {46, 108, 4}, {50, 112, 4}, {45, 116, 4}, {50, 120, 4}, {45, 124, 4},
	{50, 128, 16}, {48, 144, 16}, {48, 160, 16}, {50, 176, 4}, {45, 180, 4}, {50, 184, 4}, {45, 188, 4},
	{50, 192, 16}, {48, 208, 16}, {48, 224, 4}, {43, 228, 4}, {48, 232, 4}, {43, 236, 4},
	{50, 240, 4}, {45, 244, 4}, {50, 248, 8},
	{55, 256, 8}, {55, 264, 8}, {55, 272, 4}, {55, 276, 4}, {55, 280, 4}, {55, 284, 4},
	{55, 288, 4}, {50, 292, 4}, {55, 296, 4}, {50, 300, 4}, {55, 304, 4}, {50, 308, 4}, {55, 312, 4}, {50, 316, 4},
	{57, 320, 4}, {50, 324, 4}, {57, 328, 4}, {50, 332, 4}, {57, 336, 4}, {50, 340, 4}, {57, 344, 4}, {50, 348, 4},
	{50, 352, 16}, {50, 368, 16}, {50, 384, 16}, {55, 400, 24},
}

func musicLoopSeconds() float64 {
	return musicLoopSteps * musicStepSeconds
}

func pitchFrequency(pitch int) float64 {
	return 440 * math.Pow(2, float64(pitch-69)/12)
}

// webSound is the Web Audio sound output of the tetris game. The context
// is made on the first sound, which comes after a key press, as browsers
// allow audio only after the user interacts with the page.
type webSound struct {
	mu         sync.Mutex
	context    js.Value
	master     js.Value
	musicBus   js.Value
	musicRound int
}

func (s *webSound) contextReady() bool {
	if s.context.Truthy() {
		s.context.Call("resume")
		return true
	}
	constructor := js.Global().Get("AudioContext")
	if !constructor.Truthy() {
		constructor = js.Global().Get("webkitAudioContext")
	}
	if !constructor.Truthy() {
		return false
	}
	s.context = constructor.New()
	s.master = s.context.Call("createGain")
	s.master.Get("gain").Set("value", 0.18)
	s.master.Call("connect", s.context.Get("destination"))
	return true
}

// toneSchedule plays one note on the given bus with a short attack and a
// decay, so notes in a row stay separate.
func (s *webSound) toneSchedule(bus js.Value, wave string, frequency, start, duration, volume float64) {
	oscillator := s.context.Call("createOscillator")
	oscillator.Set("type", wave)
	oscillator.Get("frequency").Set("value", frequency)
	envelope := s.context.Call("createGain")
	gain := envelope.Get("gain")
	gain.Call("setValueAtTime", 0.0001, start)
	gain.Call("exponentialRampToValueAtTime", volume, start+0.01)
	gain.Call("exponentialRampToValueAtTime", 0.0001, start+duration)
	oscillator.Call("connect", envelope)
	envelope.Call("connect", bus)
	oscillator.Call("start", start)
	oscillator.Call("stop", start+duration+0.02)
}

// musicLoopSchedule schedules one pass of the tune from start, and a timer
// that schedules the next pass shortly before this one ends.
func (s *webSound) musicLoopSchedule(round int, start float64) {
	at := start
	for _, note := range musicLead {
		length := float64(note.steps) * musicStepSeconds
		if note.pitch != 0 {
			s.toneSchedule(s.musicBus, "square", pitchFrequency(note.pitch+musicLeadOctaveShift), at, length*0.9, 0.3)
		}
		at += length
	}
	for _, note := range musicBass {
		for step := 0; step < note.steps; step += 2 {
			pitch := note.pitch
			if (step/2)%2 == 1 {
				pitch += 12
			}
			stepStart := start + float64(note.start+step)*musicStepSeconds
			s.toneSchedule(s.musicBus, "triangle", pitchFrequency(pitch), stepStart, musicStepSeconds*1.6, 0.55)
		}
	}
	next := start + musicLoopSeconds()
	wait := next - s.context.Get("currentTime").Float() - 1
	time.AfterFunc(time.Duration(wait*float64(time.Second)), func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.musicRound == round {
			s.musicLoopSchedule(round, next)
		}
	})
}

// MusicStart starts the tune from the top, looping until MusicStop.
func (s *webSound) MusicStart() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.contextReady() {
		return
	}
	s.musicStopLocked()
	s.musicRound++
	s.musicBus = s.context.Call("createGain")
	s.musicBus.Call("connect", s.master)
	s.musicLoopSchedule(s.musicRound, s.context.Get("currentTime").Float()+0.05)
}

// MusicStop silences the tune at once by cutting off the bus its notes are
// scheduled on.
func (s *webSound) MusicStop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.musicStopLocked()
}

func (s *webSound) musicStopLocked() {
	s.musicRound++
	if s.musicBus.Truthy() {
		s.musicBus.Call("disconnect")
		s.musicBus = js.Undefined()
	}
}

// EffectPlay plays a short sound over the music.
func (s *webSound) EffectPlay(effect tetris.SoundEffect) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.contextReady() {
		return
	}
	now := s.context.Get("currentTime").Float()
	switch effect {
	case tetris.SoundEffectLock:
		s.toneSchedule(s.master, "square", pitchFrequency(40), now, 0.07, 0.4)
	case tetris.SoundEffectRowsClear:
		for i, pitch := range []int{81, 84, 88, 93} {
			s.toneSchedule(s.master, "square", pitchFrequency(pitch), now+float64(i)*0.05, 0.08, 0.3)
		}
	case tetris.SoundEffectGameOver:
		for i, pitch := range []int{64, 62, 60, 59, 57} {
			s.toneSchedule(s.master, "triangle", pitchFrequency(pitch), now+float64(i)*0.16, 0.2, 0.6)
		}
	}
}
