package tasks

import (
	"testing"
	"time"
)

func TestStopwatchPauseAndResume(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	timer := timerState{mode: stopwatchMode}

	if !timer.start(start) {
		t.Fatal("start() = false, want true")
	}
	timer.pause(start.Add(10 * time.Second))
	if got := timer.elapsed(start.Add(20 * time.Second)); got != 10*time.Second {
		t.Fatalf("elapsed while paused = %v, want 10s", got)
	}

	if !timer.start(start.Add(20 * time.Second)) {
		t.Fatal("resume start() = false, want true")
	}
	if got := timer.elapsed(start.Add(25 * time.Second)); got != 15*time.Second {
		t.Fatalf("elapsed after resume = %v, want 15s", got)
	}
}

func TestCountdownStopsAtZero(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	timer := timerState{mode: countdownMode, duration: 10 * time.Minute}

	if !timer.start(start) {
		t.Fatal("start() = false, want true")
	}
	if got := timer.remaining(start.Add(3 * time.Minute)); got != 7*time.Minute {
		t.Fatalf("remaining = %v, want 7m", got)
	}
	if got := timer.remaining(start.Add(11 * time.Minute)); got != 0 {
		t.Fatalf("remaining after expiration = %v, want 0", got)
	}
	if timer.start(start.Add(11 * time.Minute)) {
		t.Fatal("start() after expiration = true, want false")
	}
}

func TestCountdownPauseAndResume(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	timer := timerState{mode: countdownMode, duration: 10 * time.Minute}

	timer.start(start)
	timer.pause(start.Add(2 * time.Minute))
	if got := timer.remaining(start.Add(5 * time.Minute)); got != 8*time.Minute {
		t.Fatalf("remaining while paused = %v, want 8m", got)
	}

	timer.start(start.Add(5 * time.Minute))
	if got := timer.remaining(start.Add(7 * time.Minute)); got != 6*time.Minute {
		t.Fatalf("remaining after resume = %v, want 6m", got)
	}
}

func TestTimerDurationAdjust(t *testing.T) {
	tests := []struct {
		name    string
		initial timerDuration
		unit    timeUnit
		delta   int
		want    timerDuration
	}{
		{name: "increment hours", unit: hoursUnit, delta: 1, want: timerDuration{hours: 1}},
		{name: "decrement hours", initial: timerDuration{hours: 1}, unit: hoursUnit, delta: -1},
		{name: "hours lower bound", unit: hoursUnit, delta: -1},
		{name: "hours upper bound", initial: timerDuration{hours: maxTimerHours}, unit: hoursUnit, delta: 1, want: timerDuration{hours: maxTimerHours}},
		{name: "increment minutes", unit: minutesUnit, delta: 1, want: timerDuration{minutes: 1}},
		{name: "minutes upper bound", initial: timerDuration{minutes: 59}, unit: minutesUnit, delta: 1, want: timerDuration{minutes: 59}},
		{name: "decrement minutes", initial: timerDuration{minutes: 1}, unit: minutesUnit, delta: -1},
		{name: "increment seconds", unit: secondsUnit, delta: 1, want: timerDuration{seconds: 1}},
		{name: "seconds upper bound", initial: timerDuration{seconds: 59}, unit: secondsUnit, delta: 1, want: timerDuration{seconds: 59}},
		{name: "decrement seconds", initial: timerDuration{seconds: 1}, unit: secondsUnit, delta: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.initial
			got.adjust(tt.unit, tt.delta)
			if got != tt.want {
				t.Fatalf("adjust() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestTimerDuration(t *testing.T) {
	duration := timerDuration{hours: 1, minutes: 2, seconds: 3}.duration()
	want := time.Hour + 2*time.Minute + 3*time.Second
	if duration != want {
		t.Fatalf("duration() = %v, want %v", duration, want)
	}
}

func TestTimerModeForDuration(t *testing.T) {
	if got := timerModeForDuration(0); got != stopwatchMode {
		t.Fatalf("timerModeForDuration(0) = %v, want stopwatchMode", got)
	}
	if got := timerModeForDuration(time.Second); got != countdownMode {
		t.Fatalf("timerModeForDuration(1s) = %v, want countdownMode", got)
	}
}

func TestFormatAccumulatedTime(t *testing.T) {
	tests := []struct {
		name    string
		seconds int64
		want    string
	}{
		{name: "zero", seconds: 0, want: "00:00:00"},
		{name: "over one day", seconds: 25*60*60 + 2*60 + 3, want: "25:02:03"},
		{name: "ten thousand hours", seconds: 10_000 * 60 * 60, want: "10000:00:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatAccumulatedTime(tt.seconds); got != tt.want {
				t.Fatalf("formatAccumulatedTime(%d) = %q, want %q", tt.seconds, got, tt.want)
			}
		})
	}
}
