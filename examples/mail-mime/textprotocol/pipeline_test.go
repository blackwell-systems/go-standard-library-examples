package textprotocol

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPipelineOrder(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	deadline := time.Now().Add(3 * time.Second)
	client.SetDeadline(deadline)
	server.SetDeadline(deadline)
	done := make(chan error, 1)
	go func() {
		defer server.Close()
		r := bufio.NewReader(server)
		for i := 0; i < 3; i++ {
			got, err := r.ReadString('\n')
			if err != nil || got != fmt.Sprintf("GET %d\r\n", i) {
				done <- fmt.Errorf("request %q: %v", got, err)
				return
			}
		}
		for i := 0; i < 3; i++ {
			if _, err := fmt.Fprintf(server, "250 result-%d\r\n", i); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	c := textproto.NewConn(client)
	ids := []uint{c.Next(), c.Next(), c.Next()}
	var wg sync.WaitGroup
	for j := len(ids) - 1; j >= 0; j-- {
		id := ids[j]
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.StartRequest(id)
			err := c.PrintfLine("GET %d", id)
			c.EndRequest(id)
			if err != nil {
				t.Error(err)
			}
			c.StartResponse(id)
			_, msg, err := c.ReadCodeLine(250)
			c.EndResponse(id)
			if err != nil || msg != fmt.Sprintf("result-%d", id) {
				t.Error(id, msg, err)
			}
		}()
	}
	wg.Wait()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestBoundedIsolatedHeader(t *testing.T) {
	const input = "X-Tag: oak\r\n\r\nbody"
	// tag::isolated-admission[]
	admit := func(r io.Reader, max int64) ([]byte, error) {
		b, err := io.ReadAll(io.LimitReader(r, max+1))
		if err != nil {
			return nil, err
		}
		if int64(len(b)) > max {
			return nil, fmt.Errorf("input limit")
		}
		return b, nil
	}
	// end::isolated-admission[]
	b, err := admit(strings.NewReader(input), int64(len(input)))
	if err != nil {
		t.Fatal(err)
	}
	r := textproto.NewReader(bufio.NewReader(strings.NewReader(string(b))))
	h, err := r.ReadMIMEHeader()
	if err != nil || h.Get("X-Tag") != "oak" {
		t.Fatal(h, err)
	}
	body, err := io.ReadAll(r.R)
	if err != nil || string(body) != "body" {
		t.Fatal(string(body), err)
	}
	if b, err = admit(strings.NewReader(input), int64(len(input)-1)); b != nil || err == nil {
		t.Fatal(string(b), err)
	}
}
