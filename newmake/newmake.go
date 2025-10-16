package main

import "fmt"

func modify(s [2]int) {
	s[0] = 999
}

func main() {
	slice := [2]int{99, 99}
	modify(slice)
	fmt.Println(slice)

}
