package main
func addOperators(num string, target int) []string {
    result := []string{}
    n := len(num)
    var dfs func(int, int, int, string)
    dfs = func(index, value, prev int, path string) {
        if index == n {
            if value == target {
                result = append(result, path)
            }
            return
        }
        curr := 0
        for i := index; i < n; i ++ {
            if i > index && num[index] == '0' {
                break
            }
            curr = curr * 10 + int(num[i] - '0')
            s := num[index:i+1]
            if index == 0 {
                dfs(i+1, curr, curr, s)
            } else {
                dfs(i+1, value+curr, curr, path+"+"+s)
                dfs(i+1, value-curr, -curr, path+"-"+s)
                dfs(i+1, value-prev+prev*curr, prev*curr, path+"*"+s)
            }
        }
    }
    dfs(0, 0, 0, "")
    return result
}