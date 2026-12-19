package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
)

func run(out io.Writer) error {
	// tag::permutation-prefix[]
	r := rand.New(rand.NewPCG(7, 11))
	order := r.Perm(5)
	if _, err := fmt.Fprintf(out, "order=%v sample=%v\n",
		order, order[:3]); err != nil {
		return err
	}
	// end::permutation-prefix[]
	// tag::paired-shuffle[]
	ids := []string{"a", "b", "c", "d", "e"}
	values := []int{7, 7, 9, 3, 4}
	r = rand.New(rand.NewPCG(7, 11))
	r.Shuffle(len(ids), func(i, j int) {
		ids[i], ids[j] = ids[j], ids[i]
		values[i], values[j] = values[j], values[i]
	})
	_, err := fmt.Fprintf(out, "%v %v\n", ids, values)
	// end::paired-shuffle[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
