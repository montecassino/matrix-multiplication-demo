package main

import "fmt"

// Function to add two matrices
func add(A, B [][]int) [][]int {
	n := len(A)
	C := make([][]int, n)
	for i := 0; i < n; i++ {
		C[i] = make([]int, n)
		for j := 0; j < n; j++ {
			C[i][j] = A[i][j] + B[i][j]
		}
	}
	return C
}

// Function to subtract two matrices
func subtract(A, B [][]int) [][]int {
	n := len(A)
	C := make([][]int, n)
	for i := 0; i < n; i++ {
		C[i] = make([]int, n)
		for j := 0; j < n; j++ {
			C[i][j] = A[i][j] - B[i][j]
		}
	}
	return C
}

// Strassen's algorithm for matrix multiplication
func strassen(A, B [][]int) [][]int {
	n := len(A)

	// Base case
	if n == 1 {
		C := make([][]int, 1)
		C[0] = make([]int, 1)
		C[0][0] = A[0][0] * B[0][0]
		return C
	}

	// New size for submatrices
	newSize := n / 2
	A11 := make([][]int, newSize)
	A12 := make([][]int, newSize)
	A21 := make([][]int, newSize)
	A22 := make([][]int, newSize)
	B11 := make([][]int, newSize)
	B12 := make([][]int, newSize)
	B21 := make([][]int, newSize)
	B22 := make([][]int, newSize)

	for i := 0; i < newSize; i++ {
		A11[i] = make([]int, newSize)
		A12[i] = make([]int, newSize)
		A21[i] = make([]int, newSize)
		A22[i] = make([]int, newSize)
		B11[i] = make([]int, newSize)
		B12[i] = make([]int, newSize)
		B21[i] = make([]int, newSize)
		B22[i] = make([]int, newSize)

		for j := 0; j < newSize; j++ {
			A11[i][j] = A[i][j]
			A12[i][j] = A[i][j+newSize]
			A21[i][j] = A[i+newSize][j]
			A22[i][j] = A[i+newSize][j+newSize]
			B11[i][j] = B[i][j]
			B12[i][j] = B[i][j+newSize]
			B21[i][j] = B[i+newSize][j]
			B22[i][j] = B[i+newSize][j+newSize]
		}
	}

	// Recursive calls for Strassen's formulas
	P1 := strassen(A11, subtract(B12, B22))
	P2 := strassen(add(A11, A12), B22)
	P3 := strassen(add(A21, A22), B11)
	P4 := strassen(A22, subtract(B21, B11))
	P5 := strassen(add(A11, A22), add(B11, B22))
	P6 := strassen(subtract(A12, A22), add(B21, B22))
	P7 := strassen(subtract(A11, A21), add(B11, B12))

	// Combining the results
	C11 := add(subtract(add(P5, P4), P2), P6)
	C12 := add(P1, P2)
	C21 := add(P3, P4)
	C22 := subtract(subtract(add(P5, P1), P3), P7)

	// Final result matrix
	C := make([][]int, n)
	for i := 0; i < newSize; i++ {
		C[i] = make([]int, n)
		C[i+newSize] = make([]int, n)
		for j := 0; j < newSize; j++ {
			C[i][j] = C11[i][j]
			C[i][j+newSize] = C12[i][j]
			C[i+newSize][j] = C21[i][j]
			C[i+newSize][j+newSize] = C22[i][j]
		}
	}
	return C
}

func main() {
	A := [][]int{{1, 2}, {3, 4}}
	B := [][]int{{5, 6}, {7, 8}}
	C := strassen(A, B)
	fmt.Println("Result:", C)
}