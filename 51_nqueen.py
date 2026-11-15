
class Solution:
    def solveNQueens(self, n: int) -> list[list[str]]:
        result = []
        def isSafe(board, row, col, n):
            for i in range(row):
                if board[i][col] == 'Q':
                    return False
            i, j = row - 1, col - 1
            while i >= 0 and j >= 0:
                if board[i][j] == 'Q':
                    return False
                i -= 1
                j -= 1
            i, j = row - 1, col + 1
            while i >= 0 and j < n:
                if board[i][j] == 'Q':
                    return False
                i -= 1
                j += 1
            return True
        def solve(board, row, n):
            if row == n:
                result.append(["".join(r) for r in board])
                return
            for col in range(n):
                if isSafe(board, row, col, n):
                    board[row][col] = 'Q'
                    solve(board, row + 1, n)
                    board[row][col] = '.'
        board = [['.'] * n for _ in range(n)]
        solve(board, 0, n)
        return result