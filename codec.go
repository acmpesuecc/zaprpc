package zaprpc

import (
	"encoding/gob"
	"encoding/json"
	"io"
)

// Codec defines the interface for all encoding/decoding implementations.
type Codec interface {
	Name() string
	Marshal(w io.Writer, v any) error
	Unmarshal(r io.Reader, v any) error
}

// --------------------
// GOB Codec
// --------------------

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

// --------------------
// JSON Codec
// --------------------

type JSONCodec struct{}

func (j *JSONCodec) Name() string {
	return "json"
}

func (j *JSONCodec) Marshal(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	return enc.Encode(v)
}

func (j *JSONCodec) Unmarshal(r io.Reader, v any) error {
	dec := json.NewDecoder(r)
	return dec.Decode(v)
}
