package lua

import (
	"testing"
	"time"
)

func TestOSTimeDateTable(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  time.Time
	}{
		{"return os.time{year=1970, month=1, day=1, hour=0}", time.Date(1970, time.January, 1, 0, 0, 0, 0, time.Local)},
		{"return os.time{year=2024, month=2, day=29}", time.Date(2024, time.February, 29, 12, 0, 0, 0, time.Local)},
	} {
		l := NewState()
		OpenLibraries(l)
		if err := DoString(l, tc.input); err != nil {
			t.Fatal(err)
		}
		if got, ok := l.ToNumber(-1); !ok || got != float64(tc.want.Unix()) {
			t.Errorf("%s: got %v, want %d", tc.input, got, tc.want.Unix())
		}
	}
}
