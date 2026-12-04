package scheduler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrInvalidCron is returned for malformed or out-of-range cron expressions.
var ErrInvalidCron = errors.New("scheduler: invalid cron expression")

const maxSearchDays = 366 * 10

// Schedule is a parsed, five-field cron expression. Alanlar dakika, saat,
// ayın günü, ay ve haftanın günüdür; haftanın günü 0 veya 7 pazar, 1
// pazartesidir.
type Schedule struct {
	expr          string
	minute        uint64
	hour          uint64
	dayOfMonth    uint64
	month         uint64
	dayOfWeek     uint64
	domRestricted bool
	dowRestricted bool
}

// Parse parses a standard five-field cron expression. Fields support *, a
// single value, lists, ranges and /step. Month and weekday names are not
// accepted.
func Parse(expression string) (Schedule, error) {
	fields := strings.Fields(expression)
	if len(fields) != 5 {
		return Schedule{}, fmt.Errorf("%w: expected 5 fields, got %d", ErrInvalidCron, len(fields))
	}

	minute, err := parseField(fields[0], 0, 59)
	if err != nil {
		return Schedule{}, fieldError("minute", err)
	}
	hour, err := parseField(fields[1], 0, 23)
	if err != nil {
		return Schedule{}, fieldError("hour", err)
	}
	dayOfMonth, err := parseField(fields[2], 1, 31)
	if err != nil {
		return Schedule{}, fieldError("day of month", err)
	}
	month, err := parseField(fields[3], 1, 12)
	if err != nil {
		return Schedule{}, fieldError("month", err)
	}
	dayOfWeek, err := parseField(fields[4], 0, 7)
	if err != nil {
		return Schedule{}, fieldError("day of week", err)
	}
	if dayOfWeek&(1<<7) != 0 {
		dayOfWeek |= 1 << 0
		dayOfWeek &^= 1 << 7
	}

	return Schedule{
		expr:          strings.Join(fields, " "),
		minute:        minute,
		hour:          hour,
		dayOfMonth:    dayOfMonth,
		month:         month,
		dayOfWeek:     dayOfWeek,
		domRestricted: fields[2] != "*",
		dowRestricted: fields[4] != "*",
	}, nil
}

// String returns the normalized cron expression.
func (s Schedule) String() string { return s.expr }

// Matches reports whether t falls on a scheduled minute. Saniye ve salise
// dikkate alınmaz.
func (s Schedule) Matches(t time.Time) bool {
	if !hasBit(s.minute, t.Minute()) || !hasBit(s.hour, t.Hour()) {
		return false
	}
	if !hasBit(s.month, int(t.Month())) {
		return false
	}
	return s.matchesDate(t)
}

// Next returns the first scheduled minute strictly after after. Eşleşme on yıl
// içinde bulunamazsa sıfır zaman ve false döner.
func (s Schedule) Next(after time.Time) (time.Time, bool) {
	start := after.Truncate(time.Minute).Add(time.Minute)
	location := start.Location()
	year, month, day := start.Date()

	for offset := 0; offset < maxSearchDays; offset++ {
		date := time.Date(year, month, day+offset, 0, 0, 0, 0, location)
		if !hasBit(s.month, int(date.Month())) || !s.matchesDate(date) {
			continue
		}
		for hour := 0; hour < 24; hour++ {
			if !hasBit(s.hour, hour) {
				continue
			}
			for minute := 0; minute < 60; minute++ {
				if !hasBit(s.minute, minute) {
					continue
				}
				candidate := time.Date(date.Year(), date.Month(), date.Day(), hour, minute, 0, 0, location)
				if candidate.Before(start) ||
					candidate.Day() != date.Day() || candidate.Month() != date.Month() || candidate.Year() != date.Year() ||
					!hasBit(s.hour, candidate.Hour()) || !hasBit(s.minute, candidate.Minute()) {
					continue
				}
				return candidate, true
			}
		}
	}
	return time.Time{}, false
}

// matchesDate applies the standard cron day rule: when both day-of-month and
// day-of-week are restricted, either may match; otherwise both must match.
func (s Schedule) matchesDate(t time.Time) bool {
	day := hasBit(s.dayOfMonth, t.Day())
	weekday := hasBit(s.dayOfWeek, int(t.Weekday()))
	if s.domRestricted && s.dowRestricted {
		return day || weekday
	}
	return day && weekday
}

func parseField(value string, minimum, maximum int) (uint64, error) {
	if value == "" {
		return 0, errors.New("empty field")
	}
	var bits uint64
	for _, part := range strings.Split(value, ",") {
		if part == "" {
			return 0, errors.New("empty list item")
		}
		base := part
		step := 1
		stepped := false
		if strings.Contains(part, "/") {
			if strings.Count(part, "/") != 1 {
				return 0, fmt.Errorf("invalid step %q", part)
			}
			pieces := strings.SplitN(part, "/", 2)
			base = pieces[0]
			parsed, err := parsePositive(pieces[1])
			if err != nil {
				return 0, fmt.Errorf("invalid step in %q: %v", part, err)
			}
			step = parsed
			stepped = true
		}

		first, last, err := parseRange(base, minimum, maximum)
		if err != nil {
			return 0, err
		}
		if stepped && base != "*" && !strings.Contains(base, "-") {
			last = maximum
		}
		for number := first; number <= last; number += step {
			bits |= 1 << uint(number)
			if step > last-number {
				break
			}
		}
	}
	return bits, nil
}

func parseRange(base string, minimum, maximum int) (int, int, error) {
	if base == "*" {
		return minimum, maximum, nil
	}
	if strings.Count(base, "-") > 1 {
		return 0, 0, fmt.Errorf("invalid range %q", base)
	}
	if strings.Contains(base, "-") {
		pieces := strings.SplitN(base, "-", 2)
		first, err := parseNumber(pieces[0], minimum, maximum)
		if err != nil {
			return 0, 0, err
		}
		last, err := parseNumber(pieces[1], minimum, maximum)
		if err != nil {
			return 0, 0, err
		}
		if first > last {
			return 0, 0, fmt.Errorf("range %q is reversed", base)
		}
		return first, last, nil
	}
	number, err := parseNumber(base, minimum, maximum)
	if err != nil {
		return 0, 0, err
	}
	return number, number, nil
}

func parseNumber(value string, minimum, maximum int) (int, error) {
	if value == "" {
		return 0, errors.New("empty number")
	}
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return 0, fmt.Errorf("%q is not a number", value)
		}
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", value)
	}
	if number < minimum || number > maximum {
		return 0, fmt.Errorf("%d is outside %d-%d", number, minimum, maximum)
	}
	return number, nil
}

func parsePositive(value string) (int, error) {
	if value == "" {
		return 0, errors.New("step must be a positive integer")
	}
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return 0, errors.New("step must be a positive integer")
		}
	}
	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		return 0, errors.New("step must be a positive integer")
	}
	return number, nil
}

func hasBit(bits uint64, number int) bool {
	if number < 0 || number > 63 {
		return false
	}
	return bits&(1<<uint(number)) != 0
}

func fieldError(name string, err error) error {
	return fmt.Errorf("%w: %s: %v", ErrInvalidCron, name, err)
}
