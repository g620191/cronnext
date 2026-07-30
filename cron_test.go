package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestNextQuarterHours(t *testing.T) {
	sched, err := parseCron("0,15,30,45 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2024, 1, 1, 8, 7, 0, 0, time.UTC)
	want := []time.Time{
		time.Date(2024, 1, 1, 8, 15, 0, 0, time.UTC),
		time.Date(2024, 1, 1, 8, 30, 0, 0, time.UTC),
		time.Date(2024, 1, 1, 8, 45, 0, 0, time.UTC),
	}
	cursor := start
	for _, expected := range want {
		got, ok := sched.Next(cursor)
		if !ok {
			t.Fatal("no next time")
		}
		if !got.Equal(expected) {
			t.Fatalf("got %s want %s", got, expected)
		}
		cursor = got
	}
}

func TestWeekdayAndHourRange(t *testing.T) {
	sched, err := parseCron("30 9 * * mon-fri")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2024, 1, 5, 10, 0, 0, 0, time.UTC)
	got, ok := sched.Next(start)
	if !ok {
		t.Fatal("no next time")
	}
	want := time.Date(2024, 1, 8, 9, 30, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestRunShorthand(t *testing.T) {
	var out bytes.Buffer
	start := time.Date(2024, 3, 4, 7, 59, 0, 0, time.UTC)
	if err := run([]string{"0,15,30,45", "--count", "2"}, start, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines", len(lines))
	}
	if lines[0] != "2024-03-04 08:00 UTC" {
		t.Fatalf("unexpected first line %q", lines[0])
	}
}

func TestRejectsOutOfRange(t *testing.T) {
	if _, err := parseCron("60 * * * *"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSundaySeven(t *testing.T) {
	sched, err := parseCron("0 12 * * 7")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	got, ok := sched.Next(start)
	if !ok {
		t.Fatal("no next time")
	}
	want := time.Date(2024, 1, 7, 12, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("got %s want %s", got, want)
	}
}
