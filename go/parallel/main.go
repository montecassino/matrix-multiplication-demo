package main

import (
	"fmt"
	"log"
	"sync"
)

func multiplyMatricesParallel(A, B [][]int) ([][]int, error) {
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

 var wg sync.WaitGroup
 wg.Add(n)

 for i := 0; i < n; i++ {
  go func(row int) {
  	defer wg.Done()
  	for j := 0; j < m; j++ {
  		for k := 0; k < p; k++ {
  			C[row][j] += A[row][k] * B[k][j]
  		}
  	}
  }(i)
 }

 wg.Wait()
 return C, nil
}

func main() {
    A := [][]int{{1, 2}, {3, 4}}
    B := [][]int{{5, 6}, {7, 8}}

    C, err := multiplyMatricesParallel(A, B)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Result:", C)
}