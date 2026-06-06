package sudoku

import (
	"fmt"
	"os"
)

func GenerateBoard() [][]rune {

	boardInput := os.Args[1:]

	if len(boardInput) != 9 {

		fmt.Println("❌ Error: Incomplete no of Arguments! Add ", 9-len(boardInput), "more Argument(s)")
		return nil
	}

	board := [][]rune{}

	for row, rowVal := range boardInput {
		if len(rowVal) < 9 {
			fmt.Println("⚠️  Warn: Incomplete Row value @", boardInput[row], "more")

			return nil
		}

		board = append(board, []rune{})

		for id, colVal := range rowVal {
			if (colVal < '1' || colVal > '9') && colVal != '.' {

				fmt.Println("⚠️  Error: can only take value 1-9 & '.' check -->", rowVal[id])
				return nil
			}

			board[row] = append(board[row], colVal)
		}
	}

	return board

}

func SolveSudoku(board [][]rune) bool {

	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col] == '.' {
				for value := '1'; value <= '9'; value++ {
					if isValid(board, row, col, value) {
						board[row][col] = value

						if SolveSudoku(board) {
							return true
						}

						board[row][col] = '.'

					}
				}
				return false
			}
		}
	}

	return true
}

func isValid(board [][]rune, row, col int, value rune) bool {

	for i := 0; i < 9; i++ {
		if (board[row][i] == value) || (board[i][col] == value) {
			return false
		}

		subGridRow := 3*(row/3) + i/3
		subGridCol := 3*(col/3) + i%3

		if board[subGridRow][subGridCol] == value {
			return false
		}

	}
	return true
}

func PrintBoard(board [][]rune) {

	row := 0 // rows
	col := 0 //columns

	for row = 0; row < 9; row++ {
		for col = 0; col < 9; col++ {
			fmt.Printf("%c ", board[row][col])
		}
		fmt.Println()
	}
}
