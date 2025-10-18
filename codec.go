package zaprpc

import (
	"bytes"
	"encoding/gob"
	"io"

	"github.com/fxamacker/cbor/v2"
)

type Codec interface {
	Name() string
	Marshal(w io.Writer, v any) error
	Unmarshal(r io.Reader, v any) error
}

type GOBCodec struct{}

func (g *GOBCodec) Name() string {
	return "gob"
}

func (g *GOBCodec) Marshal(w io.Writer, v any) error {
	enc := gob.NewEncoder(w)
	return enc.Encode(v)
}

func (g *GOBCodec) Unmarshal(r io.Reader, v any) error {
	dec := gob.NewDecoder(r)
	return dec.Decode(v)
}

func (c *GOBCodec) Decode(data []byte, v interface{}) error {
	dec := gob.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(v); err != nil {
		return err
	}
	return nil
}

// CBORCodec -> codec that uses cbor package for encoding and decoding...
type CBORCodec struct{}

// to return name of codec.
func (c *CBORCodec) Name() string {
	return "cbor"
}

// Marshal encodes a value using CBOR and writes it to the writer.
func (c *CBORCodec) Marshal(w io.Writer, v any) error {
	enc := cbor.NewEncoder(w)
	return enc.Encode(v)
}

// Unmarshal decodes a CBOR value from the reader.
func (c *CBORCodec) Unmarshal(r io.Reader, v any) error {
	dec := cbor.NewDecoder(r)
	return dec.Decode(v)
}
