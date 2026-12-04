package scheduler

import (
	"errors"
	"testing"
	"time"
)

func mustParse(t *testing.T, expression string) Schedule {
	t.Helper()
	schedule, err := Parse(expression)
	if err != nil {
		t.Fatalf("Parse(%q): %v", expression, err)
	}
	return schedule
}

func TestParseNormalizesExpression(t *testing.T) {
	schedule := mustParse(t, "  */15  9-17/2  1,15  1-6  1-5 ")
	if got := schedule.String(); got != "*/15 9-17/2 1,15 1-6 1-5" {
		t.Fatalf("String = %q", got)
	}
}

func TestParseStepFromValue(t *testing.T) {
	schedule := mustParse(t, "5/10 * * * *")
	for _, minute := range []int{5, 15, 25, 35, 45, 55} {
		if !schedule.Matches(time.Date(2024, 1, 1, 0, minute, 0, 0, time.UTC)) {
			t.Errorf("minute %d did not match", minute)
		}
	}
	for _, minute := range []int{4, 6, 14, 56} {
		if schedule.Matches(time.Date(2024, 1, 1, 0, minute, 0, 0, time.UTC)) {
			t.Errorf("minute %d matched", minute)
		}
	}
}

func TestParseHugeStep(t *testing.T) {
	schedule := mustParse(t, "1/100 * * * *")
	if !schedule.Matches(time.Date(2024, 1, 1, 0, 1, 0, 0, time.UTC)) {
		t.Error("minute 1 did not match")
	}
	if schedule.Matches(time.Date(2024, 1, 1, 0, 2, 0, 0, time.UTC)) {
		t.Error("minute 2 matched")
	}
}

func TestParseErrors(t *testing.T) {
	tests := []string{
		"",
		"* * * *",
		"* * * * * *",
		"60 * * * *",
		"* 24 * * *",
		"* * 0 * *",
		"* * * 13 *",
		"* * * * 8",
		"10-5 * * * *",
		"*/0 * * * *",
		"1,,2 * * * *",
		"a * * * *",
		"* * * * 1-2-3",
		"* * * * */+1",
	}
	for _, expression := range tests {
		t.Run(expression, func(t *testing.T) {
			if _, err := Parse(expression); err == nil {
				t.Fatal("Parse succeeded, want error")
			} else if !errors.Is(err, ErrInvalidCron) {
				t.Fatalf("error = %v, want ErrInvalidCron", err)
			}
		})
	}
}

func TestMatches(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		time       time.Time
		want       bool
	}{
		{"every minute", "* * * * *", time.Date(2024, 3, 4, 12, 34, 56, 0, time.UTC), true},
		{"exact minute", "15 9 * * *", time.Date(2024, 3, 4, 9, 15, 0, 0, time.UTC), true},
		{"wrong minute", "15 9 * * *", time.Date(2024, 3, 4, 9, 16, 0, 0, time.UTC), false},
		{"day of month", "0 0 15 * *", time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC), true},
		{"wrong day of month", "0 0 15 * *", time.Date(2024, 3, 16, 0, 0, 0, 0, time.UTC), false},
		{"month", "0 0 1 6 *", time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC), true},
		{"wrong month", "0 0 1 6 *", time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC), false},
		{"weekday monday", "0 0 * * 1", time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC), true},
		{"weekday sunday zero", "0 0 * * 0", time.Date(2024, 3, 3, 0, 0, 0, 0, time.UTC), true},
		{"weekday sunday seven", "0 0 * * 7", time.Date(2024, 3, 3, 0, 0, 0, 0, time.UTC), true},
		{"weekday range friday", "0 0 * * 5-7", time.Date(2024, 3, 8, 0, 0, 0, 0, time.UTC), true},
		{"weekday range monday", "0 0 * * 5-7", time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC), false},
		{"timezone local", "0 0 * * *", time.Date(2024, 3, 4, 0, 0, 0, 0, time.FixedZone("test", 3*3600)), true},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			schedule := mustParse(t, testCase.expression)
			if got := schedule.Matches(testCase.time); got != testCase.want {
				t.Fatalf("Matches(%s) = %v, want %v", testCase.time, got, testCase.want)
			}
		})
	}
}

func TestMatchesDayOfMonthOrDayOfWeek(t *testing.T) {
	schedule := mustParse(t, "0 0 1 * 1")
	tests := []struct {
		name string
		date time.Time
		want bool
	}{
		{"first and monday", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), true},
		{"monday", time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC), true},
		{"first", time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC), true},
		{"neither", time.Date(2024, 1, 9, 0, 0, 0, 0, time.UTC), false},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if got := schedule.Matches(testCase.date); got != testCase.want {
				t.Fatalf("Matches(%s) = %v, want %v", testCase.date, got, testCase.want)
			}
		})
	}
}

func TestNext(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		after      time.Time
		want       time.Time
		ok         bool
	}{
		{
			name:       "same hour",
			expression: "*/5 * * * *",
			after:      time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			want:       time.Date(2024, 1, 1, 10, 5, 0, 0, time.UTC),
			ok:         true,
		},
		{
			name:       "strictly after current minute",
			expression: "*/5 * * * *",
			after:      time.Date(2024, 1, 1, 10, 5, 30, 0, time.UTC),
			want:       time.Date(2024, 1, 1, 10, 10, 0, 0, time.UTC),
			ok:         true,
		},
		{
			name:       "next year",
			expression: "0 0 1 1 *",
			after:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			want:       time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			ok:         true,
		},
		{
			name:       "next sunday seven",
			expression: "0 0 * * 7",
			after:      time.Date(2024, 3, 3, 0, 0, 0, 0, time.UTC),
			want:       time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC),
			ok:         true,
		},
		{
			name:       "next monday",
			expression: "0 9 * * 1",
			after:      time.Date(2024, 3, 4, 9, 0, 0, 0, time.UTC),
			want:       time.Date(2024, 3, 11, 9, 0, 0, 0, time.UTC),
			ok:         true,
		},
		{
			name:       "leap day",
			expression: "0 0 29 2 *",
			after:      time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC),
			want:       time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
			ok:         true,
		},
		{
			name:       "impossible date",
			expression: "0 0 31 2 *",
			after:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			ok:         false,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			schedule := mustParse(t, testCase.expression)
			got, ok := schedule.Next(testCase.after)
			if ok != testCase.ok {
				t.Fatalf("ok = %v, want %v", ok, testCase.ok)
			}
			if testCase.ok && !got.Equal(testCase.want) {
				t.Fatalf("Next = %s, want %s", got, testCase.want)
			}
		})
	}
}
