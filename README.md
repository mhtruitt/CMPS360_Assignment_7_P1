# Grade Report (Go)

A command-line program that asks for five grades between 0 and 100 and prints the average, the highest grade, the lowest grade, and a letter grade.

## Requirements

- [Go](https://go.dev/dl/) 1.20 or newer. Check with `go version`.
- No external packages, so there is no `go.sum` file.

## Setup

The module is already initialized (`go.mod`). To create the same setup from scratch:

```bash
mkdir gradereport
cd gradereport
go mod init gradereport
# add main.go, then format it:
go fmt ./...
```

## How to run

```bash
go run .
```

Type the five grades on one line, separated by spaces, and press Enter:

```
Enter five grades (0-100):
85 92 78 96 89

Student Grade Report
Average: 88.00
Highest: 96
Lowest: 78
Letter Grade: B
```

You can also feed the grades in without typing:

```bash
echo "85 92 78 96 89" | go run .          # macOS / Linux / Git Bash
"85 92 78 96 89" | go run .               # Windows PowerShell
```

Decimals such as `87.5` are accepted.

## Input rules

The program re-asks, with a clear message, when a line has:

- **the wrong number of grades** (`expected 5 grades but found 3`)
- **something that is not a number** (`grade 2 ("abc") is not a valid number`)
- **a number below 0 or above 100** (`grade 3 (-5) is out of range; grades must be between 0 and 100`)

If the input ends (Ctrl+D, or piped input runs out) before valid grades are entered, the program prints `Error: input ended before five valid grades were entered` and exits with code 1.

## Letter grades

| Average | Letter |
|---|---|
| 90 or higher | A |
| 80 to below 90 | B |
| 70 to below 80 | C |
| 60 to below 70 | D |
| below 60 | F |

The letter is based on the exact average, not the rounded number on screen. A tiny tolerance (`1e-9`) keeps decimal grades from missing a cutoff because of floating-point rounding.

## Testing

### Automated tests

```bash
go test
```

The tests cover every letter-grade cutoff, the average/highest/lowest calculations, each kind of bad input, and complete runs of the program (the sample, a boundary average, recovery after bad input, and input that ends too early).

### Manual test cases

Run each one with `go run .` (or run them all with `./run_tests.sh`, which saves everything to `test_runs.txt`). Expected results:

| Test | Input | Expected result |
|---|---|---|
| Sample | `85 92 78 96 89` | Average 88.00, highest 96, lowest 78, letter B |
| Five zeros | `0 0 0 0 0` | Average 0.00, highest 0, lowest 0, letter F |
| Five hundreds | `100 100 100 100 100` | Average 100.00, highest 100, lowest 100, letter A |
| Boundary | `88 90 92 85 95` | Average 90.00 (exactly), highest 95, lowest 85, letter A |
| Negative grade | `85 92 -5 96 89` | `Invalid input: grade 3 (-5) is out of range...`, then asks again |
| Above 100 | `85 92 101 96 89` | `Invalid input: grade 3 (101) is out of range...`, then asks again |
| Nonnumeric | `85 abc 78 96 89` | `Invalid input: grade 2 ("abc") is not a valid number`, then asks again |
| Too few grades | `85 92 78` | `Invalid input: expected 5 grades but found 3`, then asks again |

Example of an invalid-input run where the user then fixes the mistake:

```
Enter five grades (0-100):
85 92 -5 96 89
Invalid input: grade 3 (-5) is out of range; grades must be between 0 and 100
Please try again (5 grades separated by spaces):
85 92 78 96 89

Student Grade Report
Average: 88.00
Highest: 96
Lowest: 78
Letter Grade: B
```

## Files

| File | Purpose |
|---|---|
| `main.go` | The program |
| `main_test.go` | Automated tests (`go test`) |
| `go.mod` | Module definition |
| `run_tests.sh` | Runs all manual test cases and saves `test_runs.txt` |

## How the code is organized

- `main` calls `run` and turns any error into a message and an exit code.
- `readGrades` and `parseGrades` read and validate the input.
- `calculateAverage`, `findHighest`, and `findLowest` each use a loop over the slice of grades.
- `letterGrade` converts the average to a letter.
- `printReport` prints the formatted report.
- `run` takes its input and output as parameters, so the tests can feed it fake input and check what it prints.
