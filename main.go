package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)


func power4(num int32) int32 {
	return num * num * num * num
}


func processNumbers(numbers []int32, index int, sum int32) int32 {
	
	if index >= len(numbers) {
		return sum
	}
	
	currentNum := numbers[index]
	

	if currentNum <= 0 {
		sum += power4(currentNum)
	}
	
	
	return processNumbers(numbers, index+1, sum)
}


func convertToInt32(parts []string, numbers []int32, index int) {
	
	if index >= len(parts) {
		return
	}
	

	num, _ := strconv.ParseInt(parts[index], 10, 32)
	numbers[index] = int32(num)
	
	
	convertToInt32(parts, numbers, index+1)
}


func processTestCases(scanner *bufio.Scanner, caseNum int, totalCases int, results []int32) {

	if caseNum > totalCases {
		return
	}
	
	
	scanner.Scan()
	X, _ := strconv.Atoi(scanner.Text())
	
	
	scanner.Scan()
	line := scanner.Text()
	
	
	parts := strings.Fields(line)
	
	
	if len(parts) != X {
		results[caseNum-1] = -1
	} else {
		numbers := make([]int32, len(parts))
		
		
		convertToInt32(parts, numbers, 0)
		
	
		result := processNumbers(numbers, 0, 0)
		results[caseNum-1] = result
	}
	
	
	processTestCases(scanner, caseNum+1, totalCases, results)
}


func printResults(results []int32, index int) {
	
	if index >= len(results) {
		return
	}
	

	if index == 0 {
		print(results[index])
	} else {
		print("\n", results[index])
	}
	
	
	printResults(results, index+1)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	
	// Read number of test cases
	scanner.Scan()
	N, _ := strconv.Atoi(scanner.Text())
	
	// Create array to store results
	results := make([]int32, N)
	
	// Process all test cases recursively and store results
	processTestCases(scanner, 1, N, results)
	
	// Print all results at once (no output until all input received)
	printResults(results, 0)
	print("\n")
}

