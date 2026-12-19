package main

import "fmt"

// tag::example[]
func main() {
search:
	for row := range 3 {
		for col := range 4 {
			if col == 0 {
				continue
			}
			if row == 1 && col == 2 {
				fmt.Println("found:", row, col)
				break search
			}
			fmt.Println("visit:", row, col)
		}
	}
	fmt.Println("done")
}

// end::example[]
