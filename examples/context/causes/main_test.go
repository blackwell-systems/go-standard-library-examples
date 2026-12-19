package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestFirstCause(t *testing.T) {
	for _, childFirst := range []bool{false, true} {
		parent, cancelParent := context.WithCancelCause(context.Background())
		child, cancelChild := context.WithCancelCause(parent)
		sibling, cancelSibling := context.WithCancel(parent)
		want := parentFailure
		if childFirst {
			cancelChild(childFailure)
			<-child.Done()
			want = childFailure
		}
		cancelParent(parentFailure)
		<-child.Done()
		<-sibling.Done()
		cancelChild(errors.New("late failure"))
		if context.Cause(child) != want || child.Err() != context.Canceled ||
			context.Cause(sibling) != parentFailure || context.Cause(parent) != parentFailure {
			t.Error("first cause lost")
		}
		cancelSibling()
		cancelChild(nil)
		cancelParent(nil)
	}
}

func TestNilAndWrappedCause(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	if context.Cause(ctx) != nil {
		t.Fatal("cause before cancellation")
	}
	cancel(nil)
	<-ctx.Done()
	if context.Cause(ctx) != context.Canceled {
		t.Fatal(context.Cause(ctx))
	}
	other, stop := context.WithCancelCause(context.Background())
	defer stop(nil)
	stop(fmt.Errorf("lookup: %w", childFailure))
	<-other.Done()
	if !errors.Is(context.Cause(other), childFailure) || other.Err() != context.Canceled {
		t.Fatal("lost wrapped cause")
	}
}

func TestDeadlineCauses(t *testing.T) {
	for _, derive := range []func(time.Duration) (context.Context, context.CancelFunc){
		func(d time.Duration) (context.Context, context.CancelFunc) {
			return context.WithTimeoutCause(context.Background(), d, budgetFailure)
		},
		func(d time.Duration) (context.Context, context.CancelFunc) {
			return context.WithDeadlineCause(context.Background(), time.Now().Add(d), budgetFailure)
		},
	} {
		ctx, cancel := derive(-time.Second)
		<-ctx.Done()
		cancel()
		if ctx.Err() != context.DeadlineExceeded || context.Cause(ctx) != budgetFailure {
			t.Error("expiry cause lost")
		}
		ctx, cancel = derive(time.Hour)
		cancel()
		<-ctx.Done()
		if ctx.Err() != context.Canceled || context.Cause(ctx) != context.Canceled {
			t.Error("manual cancel used deadline cause")
		}
	}
}
