// main.go
//
// Grade Report: asks the user for five grades between 0 and 100, then
// prints the average, the highest grade, the lowest grade, and a letter
// grade.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// The number of grades the program asks for.
const gradeCount = 5

// The lowest and highest grades that are accepted.
const minGrade = 0.0
const maxGrade = 100.0

// A tiny tolerance for the letter-grade cutoffs. Decimal grades such as
// 89.9 cannot be stored exactly in a float64, so an average that should
// be exactly 90 might come out as 89.99999999999999. The tolerance makes
// sure those values are still treated as 90.
const gradeEpsilon = 1e-9

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		// Fatal problems go to standard error, and the exit code 1 tells
		// the terminal that the program did not finish normally.
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// run holds the program's main steps. It takes the input and output as
// parameters (instead of using os.Stdin and os.Stdout directly) so the
// tests can feed it fake input and capture what it prints.
func run(in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)

	grades, err := readGrades(reader, out)
	if err != nil {
		return err
	}

	average := calculateAverage(grades)
	highest := findHighest(grades)
	lowest := findLowest(grades)
	letter := letterGrade(average)

	printReport(out, average, highest, lowest, letter)
	return nil
}

// readGrades prompts for a line containing five grades and keeps asking
// until it gets a valid one. It returns an error only if the input ends
// (for example, the user presses Ctrl+D) before valid grades arrive.
func readGrades(reader *bufio.Reader, out io.Writer) ([]float64, error) {
	fmt.Fprintln(out, "Enter five grades (0-100):")

	for {
		line, readErr := reader.ReadString('\n')

		// Skip blank lines quietly; check everything else.
		if strings.TrimSpace(line) != "" {
			grades, parseErr := parseGrades(line)
			if parseErr == nil {
				return grades, nil
			}

			// Explain what was wrong and ask again.
			fmt.Fprintf(out, "Invalid input: %v\n", parseErr)
			if readErr == nil {
				fmt.Fprintf(out, "Please try again (%d grades separated by spaces):\n", gradeCount)
			}
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return nil, errors.New("input ended before five valid grades were entered")
			}
			return nil, fmt.Errorf("could not read input: %w", readErr)
		}
	}
}

// parseGrades turns one line of text into a slice of grades. It returns
// an error describing the first problem it finds: the wrong number of
// grades, text that is not a number, or a number outside 0-100.
func parseGrades(line string) ([]float64, error) {
	fields := strings.Fields(line)
	if len(fields) != gradeCount {
		return nil, fmt.Errorf("expected %d grades but found %d", gradeCount, len(fields))
	}

	grades := make([]float64, 0, gradeCount)
	for position, field := range fields {
		value, err := strconv.ParseFloat(field, 64)
		if err != nil || math.IsNaN(value) {
			return nil, fmt.Errorf("grade %d (%q) is not a valid number", position+1, field)
		}

		// Written as "not (in range)" so that infinity is rejected too.
		if !(value >= minGrade && value <= maxGrade) {
			return nil, fmt.Errorf("grade %d (%s) is out of range; grades must be between 0 and 100", position+1, field)
		}

		// Turn a negative zero ("-0") into a plain zero so it prints as 0.
		if value == 0 {
			value = 0
		}

		grades = append(grades, value)
	}

	return grades, nil
}

// calculateAverage adds up every grade in a loop and divides by how many
// grades there are.
func calculateAverage(grades []float64) float64 {
	if len(grades) == 0 {
		return 0
	}

	sum := 0.0
	for _, grade := range grades {
		sum += grade
	}
	return sum / float64(len(grades))
}

// findHighest loops through the grades and keeps the largest one.
func findHighest(grades []float64) float64 {
	if len(grades) == 0 {
		return 0
	}

	highest := grades[0]
	for _, grade := range grades {
		if grade > highest {
			highest = grade
		}
	}
	return highest
}

// findLowest loops through the grades and keeps the smallest one.
func findLowest(grades []float64) float64 {
	if len(grades) == 0 {
		return 0
	}

	lowest := grades[0]
	for _, grade := range grades {
		if grade < lowest {
			lowest = grade
		}
	}
	return lowest
}

// letterGrade converts an average into a letter:
// A >= 90, B >= 80, C >= 70, D >= 60, otherwise F.
func letterGrade(average float64) string {
	switch {
	case average+gradeEpsilon >= 90:
		return "A"
	case average+gradeEpsilon >= 80:
		return "B"
	case average+gradeEpsilon >= 70:
		return "C"
	case average+gradeEpsilon >= 60:
		return "D"
	default:
		return "F"
	}
}

// formatGrade prints a grade without trailing zeros: 96 instead of
// 96.000000, and 87.5 stays 87.5.
func formatGrade(grade float64) string {
	return strconv.FormatFloat(grade, 'f', -1, 64)
}

// printReport writes the final summary. The average always shows two
// decimal places.
func printReport(out io.Writer, average, highest, lowest float64, letter string) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Student Grade Report")
	fmt.Fprintf(out, "Average: %.2f\n", average)
	fmt.Fprintf(out, "Highest: %s\n", formatGrade(highest))
	fmt.Fprintf(out, "Lowest: %s\n", formatGrade(lowest))
	fmt.Fprintf(out, "Letter Grade: %s\n", letter)
}
