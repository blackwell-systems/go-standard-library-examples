package main

import (
	"bytes"
	"errors"
	"io"
	"sync"
	"testing"
	"text/template"
)

func TestBudget(t *testing.T) {
	for _, c := range []struct {
		value string
		max   int
		want  error
	}{{"", 0, nil}, {"oak", 3, nil}, {"oak", 2, errLimit}, {"β", 1, errLimit}, {"β", 2, nil}, {"", -1, errBudget}} {
		p := template.Must(template.New("p").Parse(`{{.}}`))
		var b bytes.Buffer
		err := render(&b, p, c.value, c.max)
		if !errors.Is(err, c.want) {
			t.Fatal(c, err)
		}
		if c.want != nil && b.Len() != 0 || c.want == nil && b.String() != c.value {
			t.Fatal(c, b.String())
		}
	}
}

func TestStageRejectsWholeWrite(t *testing.T) {
	s := stage{max: 4}
	if n, err := s.Write([]byte("ab")); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	if n, err := s.Write([]byte("cde")); n != 0 || !errors.Is(err, errLimit) || s.buf.String() != "ab" {
		t.Fatal(n, err, s.buf.String())
	}
}

func TestExecutionError(t *testing.T) {
	stop := errors.New("stop")
	p := template.Must(template.New("p").Funcs(template.FuncMap{
		"stop": func() (string, error) { return "", stop },
	}).Parse(`prefix:{{stop}}`))
	var b bytes.Buffer
	b.WriteString("previous")
	var execErr template.ExecError
	err := render(&b, p, nil, 32)
	if !errors.Is(err, stop) || !errors.As(err, &execErr) || b.String() != "previous" {
		t.Fatal(b.String(), err)
	}
}

type shortSink struct {
	buf bytes.Buffer
	err error
}

func (s *shortSink) Write(p []byte) (int, error) {
	n, _ := s.buf.Write(p[:2])
	return n, s.err
}

func TestDeliveryFailure(t *testing.T) {
	p := template.Must(template.New("p").Parse(`oak`))
	for _, c := range []struct {
		returned, want error
	}{{nil, io.ErrShortWrite}, {io.ErrClosedPipe, io.ErrClosedPipe}} {
		s := &shortSink{err: c.returned}
		var execErr template.ExecError
		err := render(s, p, nil, 3)
		if !errors.Is(err, c.want) || errors.As(err, &execErr) || s.buf.String() != "oa" {
			t.Fatal(s.buf.String(), err)
		}
	}
}

func TestConcurrent(t *testing.T) {
	p := template.Must(template.New("p").Parse(`{{.}}`))
	var wg sync.WaitGroup
	for _, value := range []string{"oak", "elm", "ash", "fir"} {
		wg.Add(1)
		go func(value string) {
			defer wg.Done()
			var b bytes.Buffer
			if err := render(&b, p, value, 3); err != nil || b.String() != value {
				t.Error(b.String(), err)
			}
		}(value)
	}
	wg.Wait()
}
