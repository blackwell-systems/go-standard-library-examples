package main

import (
	"context"
	"fmt"
	"time"
)

// tag::keys[]
type requestKey struct{}

func withRequest(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey{}, id)
}

func requestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestKey{}).(string)
	return id, ok
}

// end::keys[]

// tag::shadow[]
func shadow() {
	root := withRequest(context.Background(), "original")
	child := withRequest(root, "child")
	id1, _ := requestID(root)
	id2, _ := requestID(child)
	fmt.Println("root:", id1)
	fmt.Println("child:", id2)
}

// end::shadow[]

// tag::detach[]
func detach() {
	parent, cancel := context.WithTimeout(
		withRequest(context.Background(), "audit-42"), time.Hour)
	defer cancel()
	detached := context.WithoutCancel(parent)
	cancel()
	<-parent.Done()
	id, ok := requestID(detached)
	_, hasDeadline := detached.Deadline()
	fmt.Println("metadata:", id, ok)
	fmt.Println("detached:", detached.Done() == nil, hasDeadline,
		detached.Err() == nil, context.Cause(detached) == nil)
	bounded, stop := context.WithTimeout(detached, 0)
	defer stop()
	<-bounded.Done()
	fmt.Println("new lifetime:", bounded.Err())
}

// end::detach[]

func main() {
	shadow()
	detach()
}
