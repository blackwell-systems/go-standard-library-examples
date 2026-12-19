package main

import (
	"context"
	"fmt"
)

// tag::stopped[]
func stopped() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := context.AfterFunc(ctx, func() {})
	fmt.Println("stopped:", stop())
	cancel()
	fmt.Println("stopped again:", stop())
}

// end::stopped[]

// tag::running[]
func running() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		close(started)
		<-release
	})
	cancel()
	<-started
	fmt.Println("running stop:", stop())
	close(release)
	<-done
	fmt.Println("completed")
}

// end::running[]

// tag::late[]
func late() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	<-ctx.Done()
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { close(done) })
	<-done
	fmt.Println("late stop:", stop())
}

// end::late[]

func main() {
	stopped()
	running()
	late()
}
