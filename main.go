package main

import (
	"fmt"
	"sudoku/sudoku"
)

func main() {

	sudokuBoard := sudoku.GenerateBoard()

	if sudokuBoard == nil {
		return
	}

	if sudoku.SolveSudoku(sudokuBoard) {
		sudoku.PrintBoard(sudokuBoard)
		fmt.Println()
	} else {
		fmt.Println("❌ Error: No solution for this board")
	}

}
