
class Solution:
    def findPath(self, mat) :
        n = len(mat)
        result = [] 
        def solve(row, col, path) :
            if row == n - 1 and col == n - 1:
                result.append(path)
                return
            mat[row][col] = 0
            # Down
            if row + 1 < n and mat[row + 1][col] == 1 :
                solve(row + 1, col, path + 'D')
            # Left
            if col - 1 >= 0 and mat[row][col - 1] == 1 :
                solve(row, col - 1, path + 'L')
            # Right
            if col + 1 < n and mat[row][col + 1] == 1 :
                solve(row, col + 1, path + 'R')
            # Up
            if row - 1 >= 0 and mat[row - 1][col] == 1 :
                solve(row - 1, col, path + 'U')
            mat[row][col] = 1
        if mat[0][0] == 1 and mat[n - 1][n - 1] == 1:
            solve(0, 0, "")
        return sorted(result)