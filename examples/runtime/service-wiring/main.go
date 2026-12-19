package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

type provider struct {
	fn    reflect.Value
	out   reflect.Type
	needs []reflect.Type
}
type plan []provider

func inspect(fn any) (provider, error) {
	v := reflect.ValueOf(fn)
	if !v.IsValid() || v.Kind() != reflect.Func || v.IsNil() {
		return provider{}, errors.New("need function")
	}
	t := v.Type()
	if t.IsVariadic() || t.NumOut() != 2 ||
		t.Out(0).Kind() != reflect.Struct ||
		t.Out(1) != reflect.TypeFor[error]() {
		return provider{}, errors.New("need func(...) (struct,error)")
	}
	p := provider{fn: v, out: t.Out(0)}
	for i := 0; i < t.NumIn(); i++ {
		p.needs = append(p.needs, t.In(i))
	}
	return p, nil
}

// tag::visit[]
func visit(t reflect.Type, providers map[reflect.Type]provider,
	state map[reflect.Type]uint8, order *plan) error {
	switch state[t] {
	case 1:
		return fmt.Errorf("dependency cycle at %v", t)
	case 2:
		return nil
	}
	p, ok := providers[t]
	if !ok {
		return fmt.Errorf("missing provider for %v", t)
	}
	state[t] = 1
	for _, dep := range p.needs {
		if err := visit(dep, providers, state, order); err != nil {
			return err
		}
	}
	state[t] = 2
	*order = append(*order, p)
	return nil
}

// end::visit[]

func compile(fns []any) (plan, error) {
	providers := make(map[reflect.Type]provider, len(fns))
	keys := make([]reflect.Type, 0, len(fns))
	for _, fn := range fns {
		p, err := inspect(fn)
		if err != nil {
			return nil, err
		}
		if _, ok := providers[p.out]; ok {
			return nil, errors.New("duplicate provider")
		}
		providers[p.out] = p
		keys = append(keys, p.out)
	}
	state := map[reflect.Type]uint8{}
	var order plan
	for _, t := range keys {
		if err := visit(t, providers, state, &order); err != nil {
			return nil, err
		}
	}
	return order, nil
}

// tag::construct[]
func (p plan) construct() (map[reflect.Type]reflect.Value, error) {
	values := make(map[reflect.Type]reflect.Value, len(p))
	for _, step := range p {
		args := make([]reflect.Value, len(step.needs))
		for i, dep := range step.needs {
			args[i] = values[dep]
		}
		result := step.fn.Call(args)
		if !result[1].IsNil() {
			return nil, result[1].Interface().(error)
		}
		values[step.out] = result[0]
	}
	return values, nil
}

// end::construct[]

type config struct{ Region string }
type repository struct{ Region string }
type service struct{ Repo repository }

func newConfig() (config, error) {
	return config{"west"}, nil
}
func newRepository(c config) (repository, error) {
	return repository{c.Region}, nil
}
func newService(r repository) (service, error) {
	return service{r}, nil
}

func run(w io.Writer) error {
	p, err := compile([]any{newService, newRepository, newConfig})
	if err != nil {
		return err
	}
	for _, step := range p {
		fmt.Fprintln(w, "step:", step.out)
	}
	values, err := p.construct()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%+v\n", values[reflect.TypeFor[service]()])
	_, err = compile([]any{newService, newRepository})
	fmt.Fprintln(w, "without newConfig:", err)
	return nil
}

func main() {
	if e := run(os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
