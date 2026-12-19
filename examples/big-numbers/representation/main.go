package main

import (
	"encoding"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	// tag::integer-spelling[]
	n, ok := new(big.Int).SetString("0x1_00", 0)
	if !ok {
		return fmt.Errorf("invalid integer")
	}
	if _, err := fmt.Fprintf(out, "decimal=%s hex=%s\n",
		n.String(), n.Text(16)); err != nil {
		return err
	}
	// end::integer-spelling[]
	// tag::append-integer[]
	prefix := []byte("value=")
	extended := n.Append(prefix, 16)
	if _, err := fmt.Fprintln(out, string(extended)); err != nil {
		return err
	}
	// end::append-integer[]
	// tag::json-exact-number[]
	huge := new(big.Int).Lsh(big.NewInt(1), 64)
	huge.Add(huge, big.NewInt(1))
	data, err := json.Marshal(huge)
	if err != nil {
		return err
	}
	var decoded big.Int
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "json=%s equal=%t\n",
		data, decoded.Cmp(huge) == 0); err != nil {
		return err
	}
	// end::json-exact-number[]
	// tag::float-text-policy[]
	x := new(big.Float).SetPrec(3).SetMode(big.ToNearestAway)
	x.SetRat(big.NewRat(21, 16))
	text, err := x.MarshalText()
	if err != nil {
		return err
	}
	var y big.Float
	if err := y.UnmarshalText(text); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "text=%s precision=%d/%d\n",
		text, x.Prec(), y.Prec()); err != nil {
		return err
	}
	// end::float-text-policy[]
	// tag::float-gob-policy[]
	payload, err := x.GobEncode()
	if err != nil {
		return err
	}
	var z big.Float
	if err := z.GobDecode(payload); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out,
		"gob=%s precision=%d mode=%s acc=%s\n",
		z.Text('f', 2), z.Prec(), z.Mode(), z.Acc()); err != nil {
		return err
	}
	// end::float-gob-policy[]
	// tag::gob-destination-policy[]
	low := new(big.Float).SetPrec(2).SetMode(big.ToPositiveInf)
	if err := low.GobDecode(payload); err != nil {
		return err
	}
	if _, err = fmt.Fprintf(out,
		"configured=%s/%d/%s/%s\n", low.Text('f', 2),
		low.Prec(), low.Mode(), low.Acc()); err != nil {
		return err
	}
	// end::gob-destination-policy[]
	// tag::append-text-values[]
	for _, v := range []encoding.TextAppender{
		big.NewInt(-256), big.NewRat(2, 1),
		big.NewRat(-3, 4), x,
	} {
		b, err := v.AppendText([]byte("value="))
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(out, string(b)); err != nil {
			return err
		}
	}
	// end::append-text-values[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
