package main

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::holders[]
// digestSigner signs a digest supplied by its caller.
type digestSigner struct {
	key *ecdsa.PrivateKey
	log io.Writer
}

func (s digestSigner) Public() crypto.PublicKey {
	return s.key.Public()
}

func (s digestSigner) Sign(r io.Reader, digest []byte,
	opts crypto.SignerOpts) ([]byte, error) {
	fmt.Fprintf(s.log, "Sign received %d bytes\n", len(digest))
	return s.key.Sign(r, digest, opts)
}

// end::holders[]

// tag::message-holder[]
// messageSigner signs only complete messages.
type messageSigner struct {
	key *ecdsa.PrivateKey
	log io.Writer
}

func (s messageSigner) Public() crypto.PublicKey {
	return s.key.Public()
}

func (s messageSigner) Sign(io.Reader, []byte,
	crypto.SignerOpts) ([]byte, error) {
	return nil, errors.New("digests are not accepted")
}

func (s messageSigner) SignMessage(r io.Reader, msg []byte,
	opts crypto.SignerOpts) ([]byte, error) {
	if opts == nil || opts.HashFunc() != crypto.SHA256 {
		return nil, errors.New("only SHA-256 is accepted")
	}
	fmt.Fprintf(s.log, "SignMessage received %d bytes\n", len(msg))
	digest := sha256.Sum256(msg)
	return s.key.Sign(r, digest[:], opts)
}

// end::message-holder[]

func run(w io.Writer) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	// tag::dispatch[]
	record := []byte("record:oak")
	digest := sha256.Sum256(record)
	for _, s := range []crypto.Signer{
		digestSigner{key, w}, messageSigner{key, w},
	} {
		sig, err := crypto.SignMessage(
			s, rand.Reader, record, crypto.SHA256)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, "valid:",
			ecdsa.VerifyASN1(&key.PublicKey, digest[:], sig))
	}
	_, err = crypto.SignMessage(
		digestSigner{key, w}, rand.Reader, record, crypto.BLAKE2b_256)
	fmt.Fprintln(w, err)
	// end::dispatch[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
