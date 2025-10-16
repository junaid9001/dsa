package main

import "fmt"

func transform(n *int) {
	*n += 10
}

func swap(n, m *int) {
	frst := *n
	scnd := *m
	*n, *m = scnd, frst
}

func main() {
	x := 10
	y := 100
	z := 200
	swap(&y, &z)
	fmt.Printf("y is 200 %v ,z is 100 %v\n", y, z)
	transform(&x)
	fmt.Println(x)
}
