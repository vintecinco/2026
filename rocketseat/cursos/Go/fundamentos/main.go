package main

import "fmt"

func main() {
	doDefer()
}

func doDefer() {
	x := 10
	defer func(y int) {
		fmt.Println("Deferred:", y)
	}(x)
	x = 20
	fmt.Println("Main:", x)
}
