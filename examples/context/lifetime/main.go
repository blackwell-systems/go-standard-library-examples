package main

import (
	"context"
	"fmt"
)

// tag::roots[]
func roots() {
	for _, ctx := range []context.Context{
		context.Background(), context.TODO(),
	} {
		_, hasDeadline := ctx.Deadline()
		fmt.Println("root:", hasDeadline, ctx.Done() == nil,
			ctx.Err() == nil)
	}
}

// end::roots[]

// tag::tree[]
func tree() {
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()
	left, cancelLeft := context.WithCancel(parent)
	defer cancelLeft()
	right, cancelRight := context.WithCancel(parent)
	defer cancelRight()
	leaf, cancelLeaf := context.WithCancel(left)
	defer cancelLeaf()
	cancelLeft()
	<-left.Done()
	<-leaf.Done()
	fmt.Println("child:", left.Err(), leaf.Err())
	fmt.Println("parent and sibling active:", parent.Err() == nil,
		right.Err() == nil)
	cancelParent()
	<-right.Done()
	fmt.Println("sibling:", right.Err())
}

// end::tree[]

// tag::worker[]
func worker(ctx context.Context, out chan<- int) error {
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case out <- i:
		}
	}
}

// end::worker[]

// tag::join[]
func join() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan int)
	result := make(chan error, 1)
	go func() {
		defer close(result)
		result <- worker(ctx, out)
	}()
	fmt.Println("first:", <-out)
	cancel()
	fmt.Println("worker:", <-result)
	<-result // completion signal after result publication
}

// end::join[]

func main() {
	roots()
	tree()
	join()
}
