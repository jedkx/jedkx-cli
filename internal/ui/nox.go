package ui

import (
	"github.com/jedkx/jedkx-cli/internal/nox"
	"math/rand"
	"time"
)

// Nox — the hidden resident. Ported 1:1 from J-Portfolio
// (src/assets/residentBlockFrames.ts) so the character stays one design.

type frame struct {
	d     time.Duration
	lines []string
}

func f(ms int, l, r, m nox.Sprite) frame {
	return frame{time.Duration(ms) * time.Millisecond, nox.Pose(l, r, m)}
}

// idle is the original 14-frame expression sheet.
var idle = []frame{
	f(1400, nox.EyeOpen, nox.EyeOpen, nox.MouthSmile),
	f(55, nox.EyeHalf, nox.EyeOpen, nox.MouthSmile),
	f(85, nox.EyeClosed, nox.EyeClosed, nox.MouthSmile),
	f(65, nox.EyeOpen, nox.EyeHalf, nox.MouthSmile),
	f(1100, nox.EyeOpen, nox.EyeOpen, nox.MouthSmile),
	f(420, nox.EyeLeft, nox.EyeLeft, nox.MouthSmall),
	f(420, nox.EyeRight, nox.EyeRight, nox.MouthSmall),
	f(240, nox.EyeWide, nox.EyeWide, nox.MouthSmall),
	f(450, nox.EyeHappy, nox.EyeHappy, nox.MouthSmall),
	f(180, nox.EyeWide, nox.EyeWide, nox.MouthOpen),
	f(115, nox.EyeHappy, nox.EyeHappy, nox.MouthChew),
	f(200, nox.EyeClosed, nox.EyeClosed, nox.MouthSmall),
	f(650, nox.EyeHappy, nox.EyeHappy, nox.MouthSmile),
	f(130, nox.EyeOpen, nox.EyeClosed, nox.MouthSmile),
}

// Moods are short reactions; Nox returns to idle afterwards.
var (
	moodLookLeft  = nox.Pose(nox.EyeLeft, nox.EyeLeft, nox.MouthSmall)
	moodLookRight = nox.Pose(nox.EyeRight, nox.EyeRight, nox.MouthSmall)
	moodHappy     = nox.Pose(nox.EyeHappy, nox.EyeHappy, nox.MouthSmile)
	moodSurprised = nox.Pose(nox.EyeWide, nox.EyeWide, nox.MouthOpen)
	moodSleep     = nox.Pose(nox.EyeClosed, nox.EyeClosed, nox.MouthSmall)
	moodStill     = nox.Pose(nox.EyeOpen, nox.EyeOpen, nox.MouthSmile)
)

// Ambient life — the portfolio's own scheduler (J-Portfolio
// src/components/game/HiddenResident.tsx + src/assets/residentAnimation.ts):
// Nox rests 2.2–4.6 s, then blinks; after a quiet spell without input it
// searches for you (≥6.5 s) or dozes off (≥22 s), at most one such cue every
// 14 s. Asleep it stays asleep until a key wakes it. Durations are the exported
// per-frame ones (art/resident/sheet.json); faces are the block sprites above.

// gesture is a short run of faces played once, then Nox rests again.
type gesture struct {
	steps  []frame
	sleeps bool // ends asleep (eyes stay shut until a key)
}

func (g gesture) length() time.Duration {
	var d time.Duration
	for _, s := range g.steps {
		d += s.d
	}
	return d
}

// blink is residentBlink: a frog-like stagger, the left lid leads and the right
// one starts before the left has opened — never both fully shut together.
var blink = gesture{steps: []frame{
	f(65, nox.EyeHalf, nox.EyeOpen, nox.MouthSmile),
	f(85, nox.EyeClosed, nox.EyeOpen, nox.MouthSmile),
	f(55, nox.EyeClosed, nox.EyeHalf, nox.MouthSmile),
	f(75, nox.EyeHalf, nox.EyeClosed, nox.MouthSmile),
	f(115, nox.EyeOpen, nox.EyeClosed, nox.MouthSmile),
	f(85, nox.EyeOpen, nox.EyeHalf, nox.MouthSmile),
	f(80, nox.EyeOpen, nox.EyeOpen, nox.MouthSmile),
}}

// notice (clip "notice", frames 72–75): played once when the list opens.
var notice = gesture{steps: []frame{
	f(350, nox.EyeWide, nox.EyeWide, nox.MouthSmall),
	f(110, nox.EyeOpen, nox.EyeOpen, nox.MouthSmall),
	f(220, nox.EyeHappy, nox.EyeHappy, nox.MouthSmile),
	f(450, nox.EyeOpen, nox.EyeOpen, nox.MouthSmile),
}}

// search (frames 76–80): looks for you after a quiet spell.
var search = gesture{steps: []frame{
	f(600, nox.EyeLeft, nox.EyeLeft, nox.MouthSmall),
	f(130, nox.EyeOpen, nox.EyeOpen, nox.MouthSmall),
	f(700, nox.EyeRight, nox.EyeRight, nox.MouthSmall),
	f(130, nox.EyeOpen, nox.EyeOpen, nox.MouthSmall),
	f(400, nox.EyeOpen, nox.EyeOpen, nox.MouthSmile),
}}

// sleepy (frames 61–65): droops, fights it once, then sleeps and holds.
var sleepy = gesture{sleeps: true, steps: []frame{
	f(700, nox.EyeHalf, nox.EyeHalf, nox.MouthSmile),
	f(220, nox.EyeOpen, nox.EyeOpen, nox.MouthSmile),
	f(900, nox.EyeHalf, nox.EyeHalf, nox.MouthSmall),
	f(200, nox.EyeClosed, nox.EyeHalf, nox.MouthSmall),
	f(1200, nox.EyeClosed, nox.EyeClosed, nox.MouthSmall),
}}

// asleep is the face held until a key.
var asleep = nox.Pose(nox.EyeClosed, nox.EyeClosed, nox.MouthSmall)

// wake (frames 68–71, "notice" after sleep): a key wakes Nox up.
var wake = gesture{steps: []frame{
	f(150, nox.EyeHalf, nox.EyeHalf, nox.MouthSmall),
	f(220, nox.EyeWide, nox.EyeWide, nox.MouthSmall),
	f(180, nox.EyeOpen, nox.EyeOpen, nox.MouthSmall),
	f(500, nox.EyeOpen, nox.EyeOpen, nox.MouthSmile),
}}

// surprised (frames 20–25): errors and "delete for good?".
var surprised = gesture{steps: []frame{
	f(140, nox.EyeWide, nox.EyeWide, nox.MouthSmall),
	f(100, nox.EyeWide, nox.EyeWide, nox.MouthOpen),
	f(420, nox.EyeWide, nox.EyeWide, nox.MouthOpen),
	f(160, nox.EyeWide, nox.EyeWide, nox.MouthSmall),
	f(180, nox.EyeOpen, nox.EyeOpen, nox.MouthSmall),
	f(350, nox.EyeOpen, nox.EyeOpen, nox.MouthSmile),
}}

// idleWait is the rest before the next blink or cue: 2200 + rand·2400 ms.
func idleWait() time.Duration {
	return 2200*time.Millisecond + time.Duration(rand.Int63n(int64(2400*time.Millisecond)))
}

// Thresholds from residentIdleCue.
const (
	cueCooldown = 14 * time.Second
	searchAfter = 6500 * time.Millisecond
	sleepAfter  = 22 * time.Second
)

// nextGesture is residentIdleCue: quiet = time since the last key, cool = time
// since the last cue. It reports whether a cue (not a plain blink) was chosen.
func nextGesture(quiet, cool time.Duration) (gesture, bool) {
	switch {
	case cool < cueCooldown:
		return blink, false
	case quiet >= sleepAfter:
		return sleepy, true
	case quiet >= searchAfter:
		return search, true
	}
	return blink, false
}
