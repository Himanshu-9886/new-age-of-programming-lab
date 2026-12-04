package main

import "fmt"

func main() {
	var n int
	fmt.Print("Enter number of elements: ")
	fmt.Scan(&n)

	if n <= 0 {
		fmt.Println("Please enter a valid size greater than 0")
		return
	}

	nums := make([]int, n)
	fmt.Printf("Enter %d numbers separated by space: ", n)
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Println("Original slice:", nums)

	sum := 0
	for _, num := range nums {
		sum += num
	}

	avg := float64(sum) / float64(n)
	fmt.Printf("Sum: %d, Average: %.2f\n", sum, avg)

	counts := map[string]int{
		"even": 0,
		"odd":  0,
	}

	for _, num := range nums {
		if num%2 == 0 {
			counts["even"]++
		} else {
			counts["odd"]++
		}
	}

	fmt.Println("Even count:", counts["even"])
	fmt.Println("Odd count:", counts["odd"])
}
