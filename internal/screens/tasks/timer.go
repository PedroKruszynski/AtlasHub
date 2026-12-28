package tasks

import (
	"fmt"
	"time"
)

type timerMode int

const (
	stopwatchMode timerMode = iota
	countdownMode
)

type timerState struct {
	mode          timerMode
	duration      time.Duration
	elapsedBefore time.Duration
	startedAt     time.Time
	running       bool
}

type timeUnit int

const (
	hoursUnit timeUnit = iota
	minutesUnit
	secondsUnit
	maxTimerHours = 99
)

type timerDuration struct {
	hours   int
	minutes int
	seconds int
}

func (d *timerDuration) adjust(unit timeUnit, delta int) {
	switch unit {
	case hoursUnit:
		d.hours = clamp(d.hours+delta, 0, maxTimerHours)
	case minutesUnit:
		d.minutes = clamp(d.minutes+delta, 0, 59)
	case secondsUnit:
		d.seconds = clamp(d.seconds+delta, 0, 59)
	}
}

func (d timerDuration) duration() time.Duration {
	return time.Duration(d.hours)*time.Hour +
		time.Duration(d.minutes)*time.Minute +
		time.Duration(d.seconds)*time.Second
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func (t *timerState) elapsed(now time.Time) time.Duration {
	elapsed := t.elapsedBefore
	if t.running {
		elapsed += now.Sub(t.startedAt)
	}
	if t.mode == countdownMode && elapsed > t.duration {
		return t.duration
	}
	return elapsed
}

func (t *timerState) start(now time.Time) bool {
	if t.running || (t.mode == countdownMode && (t.duration <= 0 || t.elapsed(now) >= t.duration)) {
		return false
	}

	t.startedAt = now
	t.running = true
	return true
}

func timerModeForDuration(duration time.Duration) timerMode {
	if duration > 0 {
		return countdownMode
	}
	return stopwatchMode
}

func formatAccumulatedTime(totalSeconds int64) string {
	hours := totalSeconds / 3600
	minutes := (totalSeconds / 60) % 60
	seconds := totalSeconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

func (t *timerState) pause(now time.Time) {
	if !t.running {
		return
	}

	t.elapsedBefore = t.elapsed(now)
	t.running = false
}

func (t *timerState) reset(mode timerMode, duration time.Duration) {
	t.mode = mode
	t.duration = duration
	t.elapsedBefore = 0
	t.startedAt = time.Time{}
	t.running = false
}

func (t *timerState) remaining(now time.Time) time.Duration {
	if t.mode != countdownMode {
		return 0
	}

	remaining := t.duration - t.elapsed(now)
	if remaining < 0 {
		return 0
	}
	return remaining
}
