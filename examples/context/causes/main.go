package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var parentFailure = errors.New("parent failed")
var childFailure = errors.New("child failed")
var budgetFailure = errors.New("query budget exhausted")

// tag::precedence[]
func precedence(childFirst bool) {
	parent, cancelParent := context.WithCancelCause(
		context.Background())
	defer cancelParent(nil)
	child, cancelChild := context.WithCancelCause(parent)
	defer cancelChild(nil)
	if childFirst {
		cancelChild(childFailure)
		<-child.Done()
		cancelParent(parentFailure)
	} else {
		cancelParent(parentFailure)
		<-child.Done()
		cancelChild(childFailure)
	}
	fmt.Println("parent:", context.Cause(parent))
	fmt.Println("child:", child.Err(), context.Cause(child))
}

// end::precedence[]

// tag::expiry[]
func expiry() {
	ctx, cancel := context.WithTimeoutCause(
		context.Background(), 0, budgetFailure)
	defer cancel()
	<-ctx.Done()
	fmt.Println("expiry:", ctx.Err(), context.Cause(ctx))
}

// end::expiry[]

// tag::early[]
func early() {
	ctx, cancel := context.WithDeadlineCause(
		context.Background(), time.Now().Add(time.Hour), budgetFailure)
	defer cancel()
	cancel()
	<-ctx.Done()
	fmt.Println("early:", ctx.Err(), context.Cause(ctx))
}

// end::early[]

func main() {
	precedence(false)
	precedence(true)
	expiry()
	early()
}
