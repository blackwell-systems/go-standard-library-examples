package main

import (
	"context"
	"sync"
)

// tag::condition[]
func waitReady(ctx context.Context, c *sync.Cond,
	ready func() bool) error {
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		c.L.Lock()
		defer c.L.Unlock()
		c.Broadcast()
	})
	defer func() {
		if !stop() {
			<-done
		}
	}()
	c.L.Lock()
	defer c.L.Unlock()
	for !ready() {
		if err := ctx.Err(); err != nil {
			return err
		}
		c.Wait()
	}
	return nil
}

// end::condition[]
