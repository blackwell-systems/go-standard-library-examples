package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(w io.Writer) error {
	// tag::random[]
	key := make([]byte, 32)
	rand.Read(key) // It fills key or ends the program.

	token := rand.Text()

	limit := big.NewInt(17)
	n, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return err
	}

	fmt.Fprintln(w, "key bytes:", len(key))
	fmt.Fprintln(w, "token has 26 or more characters:", len(token) >= 26)
	fmt.Fprintln(w, "number is below 17:", n.Cmp(limit) < 0)
	// end::random[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
