# Sudoku Solver

A small Go Sudoku solver that parses a 9x9 board from command-line arguments and solves it using backtracking.

## Project structure

- `go.mod` - Go module file.
- `main.go` - Main entry point that uses the `sudoku` package to build and solve the board.
- `sudoku.go` - Alternate root implementation of the solver logic.
- `sudoku/solver.go` - Solver package implementation with board generation, validation, solving, and printing logic.

## Requirements

- Go 1.18 or newer

## Build and run

From the project root:

```bash
go run main.go "53..7...." "6..195..." ".98....6." "8...6...3" "4..8.3..1" "7...2...6" ".6....28." "...419..5" "....8..79"
```

Each argument represents one row of the Sudoku board.
Use digits `1`-`9` for given values and `.` for empty cells.

## Example output

```text
5 3 4 6 7 8 9 1 2
6 7 2 1 9 5 3 4 8
1 9 8 3 4 2 5 6 7
8 5 9 7 6 1 4 2 3
4 2 6 8 5 3 7 9 1
7 1 3 9 2 4 8 5 6
9 6 1 5 3 7 2 8 4
2 8 7 4 1 9 6 3 5
3 4 5 2 8 6 1 7 9
```

## Notes

- The project currently has two root-level implementations (`main.go` and `sudoku.go`).
- Use `main.go` when running the solver with the `sudoku` package.
