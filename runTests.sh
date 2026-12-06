#!/usr/bin/env bash
# run_tests.sh
# Runs every test case from the assignment through the program and saves
# the combined output to test_runs.txt (use it as your test evidence).
# Windows: run it in Git Bash, or type the commands from the README by hand.

run_case() {
  local title="$1"
  local input="$2"
  echo "=== ${title} ==="
  echo "Input: ${input}"
  echo "---"
  # %b turns "\n" inside the text into a real new line.
  printf '%b\n' "${input}" | go run .
  echo "(exit code: $?)"
  echo
}

{
  run_case "1. Sample"                          "85 92 78 96 89"
  run_case "2. Five zeros"                      "0 0 0 0 0"
  run_case "3. Five hundreds"                   "100 100 100 100 100"
  run_case "4. Boundary: average exactly 90"    "88 90 92 85 95"
  run_case "5. Negative grade"                  "85 92 -5 96 89"
  run_case "6. Grade above 100"                 "85 92 101 96 89"
  run_case "7. Nonnumeric input"                "85 abc 78 96 89"
  run_case "8. Too few grades"                  "85 92 78"
  run_case "9. Invalid line, then a valid line" "85 abc 78 96 89\n85 92 78 96 89"
} 2>&1 | tee test_runs.txt
