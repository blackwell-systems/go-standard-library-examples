package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestKeys(t *testing.T) {
	type otherKey struct{}
	root := withRequest(context.Background(), "root")
	child := withRequest(root, "child")
	sibling := context.WithValue(root, otherKey{}, "other")
	for _, tc := range []struct {
		ctx  context.Context
		want string
	}{{root, "root"}, {child, "child"}, {sibling, "root"}} {
		if id, ok := requestID(tc.ctx); !ok || id != tc.want {
			t.Error(id, ok)
		}
	}
	if _, ok := requestID(context.Background()); ok {
		t.Fatal("missing key reported present")
	}
	if _, ok := requestID(context.WithValue(root, requestKey{}, 7)); ok {
		t.Fatal("wrong type accepted")
	}
	if sibling.Value(otherKey{}) != "other" || root.Value(otherKey{}) != nil {
		t.Fatal("key collision")
	}
}

func TestInvalidKeys(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  any
	}{{"nil", nil}, {"slice", []int{1}}} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			_ = context.WithValue(context.Background(), tc.key, "value")
		})
	}
}

func TestDetach(t *testing.T) {
	root, stop := context.WithTimeout(withRequest(context.Background(), "id"), time.Hour)
	defer stop()
	parent, cancel := context.WithCancelCause(root)
	defer cancel(nil)
	detached := context.WithoutCancel(parent)
	cancel(errors.New("request failed"))
	<-parent.Done()
	if _, ok := detached.Deadline(); ok || detached.Done() != nil ||
		detached.Err() != nil || context.Cause(detached) != nil {
		t.Fatal("inherited cancellation")
	}
	if id, ok := requestID(detached); !ok || id != "id" {
		t.Fatal(id, ok)
	}
	child, end := context.WithTimeout(detached, 0)
	defer end()
	<-child.Done()
	if child.Err() != context.DeadlineExceeded || context.Cause(child) != context.DeadlineExceeded {
		t.Fatal("new lifetime did not expire")
	}
}
