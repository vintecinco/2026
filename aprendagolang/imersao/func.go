package main

import (
	"fmt"
	"strconv"
)

type Person struct {
	Name string
}

func main() {
	total, err := convertAndSum("1", "2", "5", "B")
	fmt.Println(total, err)
}

func convertAndSum(s ...string) (total int, err error) {
	for _, v := range s {
		n, e := strconv.Atoi(v)
		if e != nil {
			total = 0
			e = fmt.Errorf("\nvalor '%s' é inválido", v)
			break
		}
		total += n
	}
	return
}
