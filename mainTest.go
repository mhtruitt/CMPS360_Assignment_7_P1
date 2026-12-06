// main_test.go
// Automated tests. Run them with: go test

package main

import (
	"bytes"
	"strings"
	"testing"
)

// Checks every letter-grade cutoff, including the exact boundaries.
func TestLetterGrade(t *testing.T) {
	tests := []struct {
		average float64
		want    string
	}{
		{100, "A"},
		{90, "A"},
		{89.99, "B"},
		{80, "B"},
		{79.99, "C"},
		{70, "C"},
		{69.99, "D"},
		{60, "D"},
		{59.99, "F"},
		{0, "F"},
	}

	for _, test := range tests {
		got := letterGrade(test.average)
		if got != test.want {
			t.Errorf("letterGrade(%v) = %q, want %q", test.average, got, test.want)
		}
	}
}

// Checks the average, highest, and lowest for the sample grades.
func TestCalculations(t *testing.T) {
	grades := []float64{85, 92, 78, 96, 89}

	if got := calculateAverage(grades); got != 88 {
		t.Errorf("calculateAverage = %v, want 88", got)
	}
	if got := findHighest(grades); got != 96 {
		t.Errorf("findHighest = %v, want 96", got)
	}
	if got := findLowest(grades); got != 78 {
		t.Errorf("findLowest = %v, want 78", got)
	}
}

// Checks that every kind of bad input is rejected with an error.
func TestParseGradesRejectsBadInput(t *testing.T) {
	badLines := []string{
		"85 92 78 96",        // too few grades
		"85 92 78 96 89 70",  // too many grades
		"85 92 -5 96 89",     // negative grade
		"85 92 101 96 89",    // above 100
		"85 abc 78 96 89",    // not a number
		"85 92 NaN 96 89",    // "not a number" value
		"85 92 Inf 96 89",    // infinity
		"",                   // empty line
	}

	for _, line := range badLines {
		if _, err := parseGrades(line); err == nil {
			t.Errorf("parseGrades(%q) returned no error, want an error", line)
		}
	}
}

// Checks that valid lines are accepted, including decimals and the
// lowest and highest allowed values.
func TestParseGradesAcceptsGoodInput(t *testing.T) {
	goodLines := []string{
		"85 92 78 96 89",
		"0 0 0 0 0",
		"100 100 100 100 100",
		"87.5 92.25 78 96 89",
		"  85   92 78 96 89  ",
	}

	for _, line := range goodLines {
		grades, err := parseGrades(line)
		if err != nil {
			t.Errorf("parseGrades(%q) returned error: %v", line, err)
		}
		if len(grades) != gradeCount {
			t.Errorf("parseGrades(%q) returned %d grades, want %d", line, len(grades), gradeCount)
		}
	}
}

// Runs the whole program with the sample input and checks the report.
func TestRunSample(t *testing.T) {
	var out bytes.Buffer

	err := run(strings.NewReader("85 92 78 96 89\n"), &out)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	for _, want := range []string{
		"Student Grade Report",
		"Average: 88.00",
		"Highest: 96",
		"Lowest: 78",
		"Letter Grade: B",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output is missing %q\nfull output:\n%s", want, out.String())
		}
	}
}

// An average of exactly 90 must give an A (boundary test).
func TestRunBoundaryAverage(t *testing.T) {
	var out bytes.Buffer

	if err := run(strings.NewReader("88 90 92 85 95\n"), &out); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if !strings.Contains(out.String(), "Average: 90.00") || !strings.Contains(out.String(), "Letter Grade: A") {
		t.Errorf("expected an average of 90.00 and an A\nfull output:\n%s", out.String())
	}
}

// After a bad line, the program should explain the problem and accept the
// next, valid line instead of crashing.
func TestRunRecoversFromInvalidInput(t *testing.T) {
	var out bytes.Buffer

	err := run(strings.NewReader("85 abc 78 96 89\n85 92 78 96 89\n"), &out)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if !strings.Contains(out.String(), "Invalid input") || !strings.Contains(out.String(), "Letter Grade: B") {
		t.Errorf("expected an error message followed by a report\nfull output:\n%s", out.String())
	}
}

// If the input ends without any valid grades, run must return an error.
func TestRunWithNoValidInput(t *testing.T) {
	var out bytes.Buffer

	if err := run(strings.NewReader("abc\n"), &out); err == nil {
		t.Error("run returned no error, want an error when input ends without valid grades")
	}
}
