package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// Global I/O wrappers for speed and ease of use
var (
	reader *bufio.Reader
	writer *bufio.Writer
)

// ------------------- I/O UTILITIES -------------------

// readString reads the next space-separated token.
// Safe for massive inputs; avoids bufio.Scanner's 64KB limit.
func readString() string {
	var token []byte
	for {
		b, err := reader.ReadByte()
		if err != nil {
			break
		}
		if b <= ' ' { // Catches space, tab, newline, carriage return
			if len(token) > 0 {
				break
			}
			continue
		}
		token = append(token, b)
	}
	return string(token)
}

// readInt reads the next token as a standard int.
func readInt() int {
	i, _ := strconv.Atoi(readString())
	return i
}

// readInt64 reads the next token as an int64 (crucial for sums that exceed 2*10^9).
func readInt64() int64 {
	i, _ := strconv.ParseInt(readString(), 10, 64)
	return i
}

// readFloat reads the next token as a float64.
func readFloat() float64 {
	f, _ := strconv.ParseFloat(readString(), 64)
	return f
}

// readIntSlice reads a 1D array of n integers.
func readIntSlice(n int) []int {
	a := make([]int, n)
	for i := 0; i < n; i++ {
		a[i] = readInt()
	}
	return a
}

// read2DIntSlice reads an R x C matrix of integers.
func read2DIntSlice(r, c int) [][]int {
	matrix := make([][]int, r)
	for i := 0; i < r; i++ {
		matrix[i] = readIntSlice(c)
	}
	return matrix
}

// read2DStringSlice reads R lines, each containing a string of length C,
// and returns it as a 2D slice of individual characters.
func read2DStringSlice(r, c int) [][]string {
	grid := make([][]string, r)
	for i := 0; i < r; i++ {
		rowStr := readString()
		grid[i] = make([]string, c)
		for j := 0; j < c; j++ {
			grid[i][j] = string(rowStr[j])
		}
	}
	return grid
}

// printf is a faster wrapper for fmt.Fprintf using our buffered writer.
func printf(format string, a ...interface{}) {
	fmt.Fprintf(writer, format, a...)
}

// println is a faster wrapper for fmt.Fprintln using our buffered writer.
func println(a ...interface{}) {
	fmt.Fprintln(writer, a...)
}

// ------------------- MAIN LOGIC -------------------

func main() {
	// Initialize buffered I/O
	reader = bufio.NewReaderSize(os.Stdin, 32768)
	writer = bufio.NewWriterSize(os.Stdout, 32768)
	defer writer.Flush() // DO NOT FORGET THIS: Flushes remaining data to stdout

	// Read number of test cases
	// Change this if the problem only has a single testcase (common in Div. 3 Divs A/B)
	t := 1
	if tStr := readString(); tStr != "" {
		t, _ = strconv.Atoi(tStr)
	} else {
		return
	}

	for i := 0; i < t; i++ {
		solve()
	}
}

func solve() {
	x := readInt()
	for y := 2; y <= 1e9; y++ {
		if isGood(y) && isGood(x*y) {
			fmt.Println(y)
			return
		}
	}
}

func isGood(x int) bool {
	str := strconv.Itoa(x)
	seen := map[rune]bool{}
	for _, r := range str {
		if _, ok := seen[r]; !ok {
			if len(seen) >= 2 {
				return false
			}
			seen[r] = true
		}
	}

	return true
}
