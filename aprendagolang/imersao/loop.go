package main

func main() {
	m := map[int]string{
		0: "tonho",
		1: "88",
		2: "000.000.000-00",
	}

	for i := 0; i < len(m); i++ {
		println(m[i])
	}
}
