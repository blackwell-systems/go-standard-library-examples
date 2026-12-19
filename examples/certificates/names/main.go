package main

import (
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::grouping[]
	cn := pkix.AttributeTypeAndValue{
		Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: "service"}
	org := pkix.AttributeTypeAndValue{
		Type: asn1.ObjectIdentifier{2, 5, 4, 10}, Value: "Cedar"}
	for _, seq := range []pkix.RDNSequence{
		{{org, cn}},
		{{org}, {cn}},
	} {
		var name pkix.Name
		name.FillFromRDNSequence(&seq)
		fmt.Fprintf(w, "%v\n  fields: %s, %v\n  converted back: %v\n",
			seq, name.CommonName, name.Organization,
			name.ToRDNSequence())
	}
	// end::grouping[]

	// tag::extra-names[]
	badge := pkix.AttributeTypeAndValue{
		Type:  asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 32473, 1},
		Value: "badge 17"}
	seq := pkix.RDNSequence{{cn}, {badge}}
	var name pkix.Name
	name.FillFromRDNSequence(&seq)
	fmt.Fprintln(w, "parsed attributes:", len(name.Names))
	fmt.Fprintln(w, "from the fields:  ", name.ToRDNSequence())

	name.ExtraNames = []pkix.AttributeTypeAndValue{
		{Type: cn.Type, Value: "backup"}, badge}
	fmt.Fprintln(w, "with ExtraNames:  ", name.ToRDNSequence())
	// end::extra-names[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
