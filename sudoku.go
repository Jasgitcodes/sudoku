package main

import (
	"fmt"
	"os"
)

func main() {

	sudokuboard := generateBoard()

	if sudokuboard == nil { // handle no or incomplete arguments
		return
	}

	if solveSudoku(sudokuboard) {
		fmt.Println("solved board")
		PrintBoard(sudokuboard)
		fmt.Println()
	} else {
		fmt.Println("no solution exists for this board")
	}
}

func solveSudoku(board [][]rune) bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			// '.' represents an empty cell
			if board[r][c] == '.' {
				for val := '1'; val <= '9'; val++ {
					if isValid(board, r, c, val) {
						board[r][c] = val // place the numbered

						// recursively try to solve the rest of the board
						if solveSudoku(board) {
							return true
						}

						// backtrack if choice did'nt lead to a solution
						board[r][c] = '.'
					}
				}
				// if no number 1-9 works in this cell, the puzzle is unsolvable from this state
				return false
			}
		}
	}
	return true
}

// GenerateBoard is a function that takes the argument from the command line and return a slice
func generateBoard() [][]rune {

	// takes command line argument
	boardinput := os.Args[1:]

	if len(boardinput) != 9 { // checks for incomplete arguments
		fmt.Println("Error: Incomplete or no arguments")
		return nil
	}

	board := [][]rune{}

	// input the default values at each row and col
	for row, rowval := range boardinput {

		if len(rowval) < 9 { // checks for incomplete rows arguments
			fmt.Println("Incomplete row values @ ", boardinput[row])
			return nil
		}

		board = append(board, []rune{})
		for id, colval := range rowval {

			if (colval < '1' || colval > '9') && colval != '.' { // checks for missing arguments

				fmt.Printf("Error: cann only take values 1- 9 & 0!!! CHECK ---> (%v)\n", boardinput[id])
				return nil
			}

			board[row] = append(board[row], colval)
		}
	}
	// PrintBoard(board)
	return board
}

// isValid checks if placing 'val' at board[row][col] violates sudoku road
func isValid(board [][]rune, row, col int, val rune) bool {
	for i := 0; i < 9; i++ {
		// check the row
		if board[row][i] == val {
			return false
		}
		// check the column
		if board[i][col] == val {
			return false
		}
		// check the 3 * 3 grid
		subGridRow := 3*(row/3) + i/3
		subGridCol := 3*(col/3) + i%3
		if board[subGridRow][subGridCol] == val {
			return false
		}
	}
	return true

}

// PrintBoard is a function that prints the board to match the given output
func PrintBoard(board [][]rune) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			fmt.Printf("%c ", board[r][c])
		}
		fmt.Println()
	}
}
