package config

import (
	"strings"
	"testing"
	"time"
)

func TestReporterScoreAndEventDLQConfig(t *testing.T) {
	setBase(t)
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.ReporterScoreInterval != time.Hour || got.ReporterScoreGrace != 720*time.Hour || got.ReporterScoreDecayPerDay != 100 {
		t.Errorf("score decay defaults = %+v", got)
	}
	if got.EventDLQInterval != time.Minute || got.EventDLQMaxAttempts != 5 || got.EventDLQRetryBase != 30*time.Second {
		t.Errorf("event DLQ defaults = %+v", got)
	}

	t.Setenv("REPORTER_SCORE_INTERVAL", "15m")
	t.Setenv("REPORTER_SCORE_GRACE", "0")
	t.Setenv("REPORTER_SCORE_DECAY_PER_DAY", "25")
	t.Setenv("EVENT_DLQ_INTERVAL", "2m")
	t.Setenv("EVENT_DLQ_MAX_ATTEMPTS", "3")
	t.Setenv("EVENT_DLQ_RETRY_BASE", "5s")
	got, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.ReporterScoreInterval != 15*time.Minute || got.ReporterScoreGrace != 0 || got.ReporterScoreDecayPerDay != 25 {
		t.Errorf("score decay overrides = %+v", got)
	}
	if got.EventDLQInterval != 2*time.Minute || got.EventDLQMaxAttempts != 3 || got.EventDLQRetryBase != 5*time.Second {
		t.Errorf("event DLQ overrides = %+v", got)
	}

	for _, tc := range []struct{ key, value, want string }{
		{"REPORTER_SCORE_DECAY_PER_DAY", "-1", "REPORTER_SCORE_DECAY_PER_DAY"},
		{"EVENT_DLQ_MAX_ATTEMPTS", "0", "EVENT_DLQ_MAX_ATTEMPTS"},
		{"REPORTER_SCORE_INTERVAL", "0s", "REPORTER_SCORE_INTERVAL"},
		{"EVENT_DLQ_RETRY_BASE", "-1s", "EVENT_DLQ_RETRY_BASE"},
	} {
		setBase(t)
		t.Setenv(tc.key, tc.value)
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s=%s: err = %v, want mention of %s", tc.key, tc.value, err, tc.want)
		}
	}
}
