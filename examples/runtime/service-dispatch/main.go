package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

const maxBody = 4096

var errOperation = errors.New("unknown operation")
var errBody = errors.New("invalid request body")

type registration struct {
	name string
	fn   any
}
type operation struct {
	fn    reflect.Value
	input reflect.Type
}
type router struct{ operations map[string]operation }

// tag::signature[]
func signature(fn any) (operation, error) {
	v := reflect.ValueOf(fn)
	if !v.IsValid() || v.Kind() != reflect.Func || v.IsNil() {
		return operation{}, errors.New("need non-nil function")
	}
	t := v.Type()
	if t.IsVariadic() || t.NumIn() != 2 || t.NumOut() != 2 {
		return operation{}, errors.New("wrong arity")
	}
	if t.In(0) != reflect.TypeFor[context.Context]() ||
		t.In(1).Kind() != reflect.Struct ||
		t.Out(0).Kind() != reflect.Struct ||
		t.Out(1) != reflect.TypeFor[error]() {
		return operation{}, errors.New("wrong signature")
	}
	return operation{v, t.In(1)}, nil
}

// end::signature[]

func build(regs []registration) (*router, error) {
	ops := make(map[string]operation, len(regs))
	for _, reg := range regs {
		if _, exists := ops[reg.name]; reg.name == "" || exists {
			return nil, errors.New("empty or duplicate operation")
		}
		op, err := signature(reg.fn)
		if err != nil {
			return nil, err
		}
		ops[reg.name] = op
	}
	return &router{operations: ops}, nil
}

// tag::decode[]
func decode(body []byte, t reflect.Type) (reflect.Value, error) {
	if len(body) > maxBody {
		return reflect.Value{}, errBody
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return reflect.Value{}, errBody
	}
	dst := reflect.New(t)
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst.Interface()); err != nil {
		return reflect.Value{}, fmt.Errorf("%w: %v", errBody, err)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return reflect.Value{}, errBody
	}
	return dst.Elem(), nil
}

// end::decode[]

// tag::dispatch[]
func (r *router) call(ctx context.Context, name string,
	body []byte) (any, error) {
	op, ok := r.operations[name]
	if !ok {
		return nil, errOperation
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	arg, err := decode(body, op.input)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := op.fn.Call([]reflect.Value{reflect.ValueOf(ctx), arg})
	if !out[1].IsNil() {
		return nil, out[1].Interface().(error)
	}
	return out[0].Interface(), nil
}

// end::dispatch[]

type quote struct {
	Units int `json:"units"`
}
type price struct {
	Total int `json:"total"`
}

func calculate(ctx context.Context, q quote) (price, error) {
	if err := ctx.Err(); err != nil {
		return price{}, err
	}
	if q.Units < 1 || q.Units > 100 {
		return price{}, errors.New("units must be 1 to 100")
	}
	return price{Total: q.Units * 3}, nil
}

type greeting struct {
	Name string `json:"name"`
}
type message struct {
	Text string `json:"text"`
}

func greet(ctx context.Context, g greeting) (message, error) {
	if err := ctx.Err(); err != nil {
		return message{}, err
	}
	return message{Text: "hello " + g.Name}, nil
}

func run(w io.Writer) error {
	// tag::use[]
	r, err := build([]registration{
		{"quote", calculate}, {"greet", greet},
	})
	if err != nil {
		return err
	}
	for _, c := range []struct{ name, body string }{
		{"quote", `{"units":4}`},
		{"greet", `{"name":"oak"}`},
		{"quote", `{"units":0}`},
		{"quote", `{"units":4,"extra":1}`},
		{"quote", `{"units":2,"UNITS":4}`},
		{"delete", `{}`},
	} {
		result, err := r.call(context.Background(),
			c.name, []byte(c.body))
		fmt.Fprintf(w, "%s %s\n\t%+v, %v\n", c.name, c.body, result, err)
	}
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
