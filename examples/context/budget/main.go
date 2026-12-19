package main

import (
	"context"
	"fmt"
	"time"
)

// tag::inherit[]
func inherit() {
	deadline := time.Now().Add(time.Hour)
	parent, cancel := context.WithDeadline(
		context.Background(), deadline)
	defer cancel()
	later, cancelLater := context.WithDeadline(
		parent, deadline.Add(time.Hour))
	defer cancelLater()
	earlier, cancelEarlier := context.WithDeadline(
		parent, deadline.Add(-time.Minute))
	defer cancelEarlier()
	d1, ok1 := later.Deadline()
	d2, ok2 := earlier.Deadline()
	fmt.Println("inherited:", ok1 && d1.Equal(deadline))
	fmt.Println("shortened:",
		ok2 && d2.Equal(deadline.Add(-time.Minute)))
}

// end::inherit[]

// tag::expiry[]
func expiry() {
	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	<-ctx.Done()
	fmt.Println("expired:", ctx.Err())
}

// end::expiry[]

// tag::early[]
func early() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	cancel()
	<-ctx.Done()
	fmt.Println("early:", ctx.Err())
}

// end::early[]

func main() {
	inherit()
	expiry()
	early()
}
