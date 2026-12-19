package main

import "fmt"

// tag::example[]
type Record struct{ Count int }

func main() {
	records := []Record{{Count: 1}, {Count: 2}}
	var saved []*Record
	for _, r := range records {
		r.Count++
		saved = append(saved, &r)
	}
	fmt.Println("copies:", saved[0].Count, saved[1].Count)
	fmt.Println("elements:", records[0].Count, records[1].Count)
	for i := range records {
		records[i].Count++
	}
	fmt.Println("updated:", records[0].Count, records[1].Count)
}

// end::example[]
