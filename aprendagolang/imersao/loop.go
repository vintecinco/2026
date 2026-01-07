package main

func main() {
	m := map[string]string{
		"nome":      "tonho",
		"idade":     "88",
		"documento": "000.000.000-00",
	}

	for k, v := range m {
		println(k, v)
	}
}
