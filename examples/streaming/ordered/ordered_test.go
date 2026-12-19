package ordered

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
)

var (
	errSink = errors.New("sink refused")
	errWork = errors.New("worker failed")
)

func TestWindow(t *testing.T) {
	first := make(chan struct{})
	var released bool
	var got []string
	var states []Snapshot
	err := Run(context.Background(), []string{"a", "b", "c", "d"},
		2, 2, 1, func(ctx context.Context, j Job) (string, error) {
			if j.Seq == 0 {
				select {
				case <-first:
				case <-ctx.Done():
					return "", ctx.Err()
				}
			}
			return j.Value, nil
		}, func(v string) error {
			got = append(got, v)
			return nil
		}, func(s Snapshot) {
			states = append(states, s)
			if s == (Snapshot{2, 0, 1}) && !released {
				released = true
				close(first)
			}
		})
	if err != nil || !released || !reflect.DeepEqual(got, []string{"a", "b", "c", "d"}) {
		t.Fatalf("ordered = %v, %v; released=%v", got, err, released)
	}
	for _, s := range states {
		if s.Admitted-s.Emitted > 2 || s.Pending > s.Admitted-s.Emitted {
			t.Fatalf("window exceeded: %+v", s)
		}
	}
	if states[len(states)-1] != (Snapshot{4, 4, 0}) {
		t.Fatal("incomplete final state")
	}
}

func TestRefusalJoins(t *testing.T) {
	var active atomic.Int32
	var got []string
	started := make(chan struct{})
	cleaned := make(chan struct{})
	work := func(ctx context.Context, j Job) (string, error) {
		active.Add(1)
		defer active.Add(-1)
		if j.Seq == 1 {
			close(started)
			defer close(cleaned)
			<-ctx.Done()
			return "", ctx.Err()
		}
		select {
		case <-started:
			return j.Value, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	err := Run(context.Background(), []string{"a", "b", "c"},
		2, 2, 1, work, func(v string) error {
			got = append(got, v)
			return errSink
		}, func(Snapshot) {})
	if !errors.Is(err, errSink) || active.Load() != 0 ||
		!reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("refusal = %v, %v, active=%d", got, err, active.Load())
	}
	select {
	case <-cleaned:
	default:
		t.Fatal("worker cleanup not observed")
	}
}

func TestTerminalPolicies(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		max         int
		cancel      bool
		work        Transform
		want        error
	}{
		{"oversize input", "aa", 1, false, nil, ErrPolicy},
		{"oversize result", "a", 1, false, func(context.Context, Job) (string, error) {
			return "aa", nil
		}, ErrPolicy},
		{"work error", "a", 1, false, func(context.Context, Job) (string, error) {
			return "", errWork
		}, errWork},
		{"pre-cancel", "a", 1, true, nil, context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancel {
				cancel()
			}
			var calls int
			err := Run(ctx, []string{tc.input}, 1, 1, tc.max,
				tc.work, func(string) error { calls++; return nil }, func(Snapshot) {})
			if !errors.Is(err, tc.want) || calls != 0 {
				t.Fatalf("error = %v, publication calls = %d", err, calls)
			}
		})
	}
}
