package main
func solveSudoku(board [][]byte)  {
    var solve func() bool
    solve = func() bool {
        for i := 0; i < 9; i ++ {
            for j := 0; j < 9; j ++ {
                if board[i][j] == byte('.') {
                    for c := byte('1'); c <= byte('9'); c ++ {
                        if isValid(board, i, j, c) {
                            board[i][j] = c
                            if solve() {
                                return true
                            }
                            board[i][j] = byte('.')
                        }
                    }
                    return false
                }
            }
        }
        return true
    }
    solve()
}
func isValid(board [][]byte, row int, col int, c byte) bool {
    for i := 0; i < 9; i++ {
        if board[row][i] == c {
            return false
        }
        if board[i][col] == c {
            return false
        }
        boxrow := 3 * (row/3) + i/3
        boxcol := 3 * (col/3) + i%3
        if board[boxrow][boxcol] == c {
            return false
        }
    }
    return true
}