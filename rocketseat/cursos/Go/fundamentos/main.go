package main

import "fmt"

func main() {
	x := doDefer()
	println(x)
}

func doDefer() int {
	defer fmt.Println("world")
	defer fmt.Println("hello")
	return 0
}
