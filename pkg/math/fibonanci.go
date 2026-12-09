package math

// CalculateFibonacciWithNumberOfNth calculate Fibonacci with number of nth
func CalculateFibonacciWithNumberOfNth(n int) []int {
	if n <= 0 {
		return []int{}
	}
	result := make([]int, n)

	for i := range n {
		if i <= 1 {
			result[i] = i
		} else {
			result[i] = result[i-1] + result[i-2]
		}
	}
	return result
}
