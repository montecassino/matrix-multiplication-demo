package main

import (
    "fmt"
    "log"
)

func multiplyMatrices(A, B [][]int) ([][]int, error) {
    // Validation: number of columns in A must equal number of rows in B
    if len(A) == 0 || len(B) == 0 || len(A[0]) != len(B) {
        return nil, fmt.Errorf(
            "cannot multiply: columns of A (%d) != rows of B (%d)",
            len(A[0]), len(B),
        )
    }

    n, m, p := len(A), len(B[0]), len(B)
    C := make([][]int, n)
    for i := range C {
        C[i] = make([]int, m)
    }

    for i := 0; i < n; i++ {
        for j := 0; j < m; j++ {
            for k := 0; k < p; k++ {
                C[i][j] += A[i][k] * B[k][j]
            }
        }
    }
    return C, nil
}

func main() {
    A := [][]int{{1, 2}, {3, 4}}
    B := [][]int{{5, 6}, {7, 8}}

    C, err := multiplyMatrices(A, B)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Result:", C)
}