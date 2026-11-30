func isValidSudoku(board [][]byte) bool {
	rows := make(map[int]map[byte]bool)
	cols := make(map[int]map[byte]bool)
	boxes := make(map[[2]int]map[byte]bool)

	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {

			val := board[r][c]

			if val == '.' {
				continue
			}

			if rows[r] == nil {
				rows[r] = make(map[byte]bool)
			}

			if cols[c] == nil {
				cols[c] = make(map[byte]bool)
			}

			box := [2]int{r / 3, c / 3}

			if boxes[box] == nil {
				boxes[box] = make(map[byte]bool)
			}

			if rows[r][val] ||
				cols[c][val] ||
				boxes[box][val] {
				return false
			}

			rows[r][val] = true
			cols[c][val] = true
			boxes[box][val] = true
		}
	}

	return true
}