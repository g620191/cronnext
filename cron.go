package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	fullMinute uint64 = (1 << 60) - 1
	fullHour   uint64 = (1 << 24) - 1
	fullDOM    uint64 = (1 << 32) - 2
	fullMonth  uint64 = (1 << 13) - 2
	fullDOW    uint64 = (1 << 7) - 1
)

type schedule struct {
	minute uint64
	hour   uint64
	dom    uint64
	month  uint64
	dow    uint64
}

var monthNames = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
}

var dowNames = map[string]int{
	"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
}

func parseCron(expr string) (*schedule, error) {
	fields := strings.Fields(strings.TrimSpace(expr))
	switch len(fields) {
	case 1:
		fields = []string{fields[0], "*", "*", "*", "*"}
	case 5:
	default:
		return nil, fmt.Errorf("cron expression must have one or five fields")
	}

	minute, err := parseField(fields[0], 0, 59, nil)
	if err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	hour, err := parseField(fields[1], 0, 23, nil)
	if err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	dom, err := parseField(fields[2], 1, 31, nil)
	if err != nil {
		return nil, fmt.Errorf("day of month: %w", err)
	}
	month, err := parseField(fields[3], 1, 12, monthNames)
	if err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	dow, err := parseField(fields[4], 0, 7, dowNames)
	if err != nil {
		return nil, fmt.Errorf("day of week: %w", err)
	}
	if minute == 0 || hour == 0 || dom == 0 || month == 0 || dow == 0 {
		return nil, fmt.Errorf("cron field has no values")
	}
	return &schedule{minute: minute, hour: hour, dom: dom, month: month, dow: dow}, nil
}

func parseField(expr string, min, max int, names map[string]int) (uint64, error) {
	var bits uint64
	for _, part := range strings.Split(expr, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return 0, fmt.Errorf("empty list item")
		}
		step := 1
		base := part
		if idx := strings.Index(part, "/"); idx >= 0 {
			if strings.Count(part, "/") != 1 {
				return 0, fmt.Errorf("invalid step in %q", part)
			}
			base = part[:idx]
			stepText := part[idx+1:]
			if base == "" || stepText == "" {
				return 0, fmt.Errorf("invalid step in %q", part)
			}
			n, err := strconv.Atoi(stepText)
			if err != nil || n <= 0 {
				return 0, fmt.Errorf("invalid step %q", stepText)
			}
			step = n
		}
		var start, end int
		switch {
		case base == "*":
			start, end = min, max
		case strings.Contains(base, "-"):
			pieces := strings.Split(base, "-")
			if len(pieces) != 2 {
				return 0, fmt.Errorf("invalid range %q", base)
			}
			var err error
			start, err = parseValue(pieces[0], names)
			if err != nil {
				return 0, err
			}
			end, err = parseValue(pieces[1], names)
			if err != nil {
				return 0, err
			}
		default:
			var err error
			start, err = parseValue(base, names)
			if err != nil {
				return 0, err
			}
			end = start
			if step > 1 {
				end = max
			}
		}
		if start < min || end > max || start > end {
			return 0, fmt.Errorf("value out of range in %q", part)
		}
		for v := start; v <= end; v += step {
			if max == 7 && v == 7 {
				bits |= 1
			} else {
				bits |= 1 << uint(v)
			}
		}
	}
	return bits, nil
}

func parseValue(token string, names map[string]int) (int, error) {
	if names != nil {
		if v, ok := names[strings.ToLower(token)]; ok {
			return v, nil
		}
	}
	n, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf("invalid value %q", token)
	}
	return n, nil
}

func (s *schedule) Next(after time.Time) (time.Time, bool) {
	t := after.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)
	for t.Before(limit) {
		if !hasBit(s.month, int(t.Month())) {
			t = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location()).AddDate(0, 1, 0)
			continue
		}
		if !s.dayMatches(t) {
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).AddDate(0, 0, 1)
			continue
		}
		if !hasBit(s.hour, t.Hour()) {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location()).Add(time.Hour)
			continue
		}
		if !hasBit(s.minute, t.Minute()) {
			t = t.Add(time.Minute)
			continue
		}
		return t, true
	}
	return time.Time{}, false
}

func (s *schedule) dayMatches(t time.Time) bool {
	domMatch := hasBit(s.dom, t.Day())
	dowMatch := hasBit(s.dow, int(t.Weekday()))
	domAny := s.dom == fullDOM
	dowAny := s.dow == fullDOW
	switch {
	case domAny && dowAny:
		return true
	case domAny:
		return dowMatch
	case dowAny:
		return domMatch
	default:
		return domMatch || dowMatch
	}
}

func hasBit(bits uint64, n int) bool {
	if n < 0 || n >= 64 {
		return false
	}
	return bits&(1<<uint(n)) != 0
}
