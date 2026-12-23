package json2yaml_test

import (
	"bytes"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/MarkRosemaker/json2yaml"
	"gopkg.in/yaml.v3"
)

var (
	//go:embed example.json
	exampleJSON jsontext.Value
	//go:embed example.yaml
	exampleYAML []byte
)

func TestFromJSON(t *testing.T) {
	t.Parallel()

	n, err := json2yaml.Convert(exampleJSON)
	if err != nil {
		t.Fatal(err)
	}

	got, err := yaml.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, exampleYAML) {
		t.Fatalf("got: %q, want: %q", got, exampleYAML)
	}
}

// What is written as YAML reads back as what the JSON held.
func TestFromJSON_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		string(exampleJSON),
		`["true", "null", "~", "", "42", "1.10", "1e3", "0x1F", "2024-01-02", "<<", "yes", ".inf"]`,
		`[true, null, 42, 1.5, -1e3, [], {}]`,
		`{"true": 1, "null": 2, "42": 3, "": 4, "<<": 5, "a: b": 6, "\n": 7}`,
		`["\n", "\n\n", "\na", " a\nb", "\ta\nb", "a\n b\n", "a\n\n", "# a\nb", "- a\n- b", "\u2028a\nb"]`,
	} {
		n, err := json2yaml.Convert(jsontext.Value(in))
		if err != nil {
			t.Fatal(err)
		}

		b, err := yaml.Marshal(n)
		if err != nil {
			t.Fatal(err)
		}

		var got, want any
		if err := yaml.Unmarshal(b, &got); err != nil {
			t.Fatalf("%v in\n%s", err, b)
		}

		if err := json.Unmarshal([]byte(in), &want); err != nil {
			t.Fatal(err)
		}

		// both print maps sorted by key and whole numbers alike
		if got, want := fmt.Sprintf("%#v", floats(got)), fmt.Sprintf("%#v", want); got != want {
			t.Fatalf("got:  %s\nwant: %s\nfrom\n%s", got, want, b)
		}
	}
}

// floats turns the integers in v, which yaml tells apart, into the floats that JSON has.
func floats(v any) any {
	switch v := v.(type) {
	case int:
		return float64(v)
	case []any:
		for i := range v {
			v[i] = floats(v[i])
		}
	case map[string]any:
		for k := range v {
			v[k] = floats(v[k])
		}
	}

	return v
}

func TestFromJSON_Invalid(t *testing.T) {
	t.Parallel()

	for _, in := range []string{`{"a":1}@@@`, `{"a":1} x`, `{"a":1} {}`, `{"a":1,}`, `[1,]`, `{"a":1,"a":2}`, `nul`} {
		if n, err := json2yaml.Convert(jsontext.Value(in)); err == nil {
			t.Errorf("%s: expected error, got: %v", in, n)
		} else if errors.Is(err, io.EOF) {
			t.Errorf("%s: the error is that of an empty input: %v", in, err)
		}
	}
}

func TestFromJSON_Error(t *testing.T) {
	t.Parallel()

	t.Run("empty JSON", func(t *testing.T) {
		t.Parallel()

		if _, err := json2yaml.Convert(jsontext.Value(``)); err == nil {
			t.Fatal("expected error")
		} else if !errors.Is(err, io.EOF) {
			t.Fatalf("got: %q, want: %q", err.Error(), io.EOF)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		t.Parallel()

		if _, err := json2yaml.Convert(jsontext.Value(`[{`)); err == nil {
			t.Fatal("expected error")
		} else if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("got: %q, want: %q", err.Error(), io.ErrUnexpectedEOF)
		}

		if _, err := json2yaml.Convert(jsontext.Value(`[{}] {`)); err == nil {
			t.Fatal("expected error")
		} else if want := `expected EOF, got {`; want != err.Error() {
			t.Fatalf("got: %q, want: %q", err, io.EOF)
		}
	})

	t.Run("invalid mapping key", func(t *testing.T) {
		t.Parallel()

		synErr := &jsontext.SyntacticError{}
		if _, err := json2yaml.Convert(jsontext.Value(`[{{}}]`)); err == nil {
			t.Fatal("expected error")
		} else if !errors.As(err, &synErr) {
			t.Fatalf("got: %T, want: %T", err, synErr)
		} else if want := `object member name must be a string`; synErr.Err.Error() != want {
			t.Fatalf("got: %q, want: %q", synErr.Err, want)
		}
	})

	t.Run("invalid JSON map", func(t *testing.T) {
		t.Parallel()

		synErr := &jsontext.SyntacticError{}
		if _, err := json2yaml.Convert(jsontext.Value(`{"foo":`)); err == nil {
			t.Fatal("expected error")
		} else if !errors.As(err, &synErr) {
			t.Fatalf("got: %T, want: %T", err, synErr)
		} else if synErr.JSONPointer != "/foo" {
			t.Fatalf("got: %q", synErr.JSONPointer)
		} else if want := `unexpected EOF`; synErr.Err.Error() != want {
			t.Fatalf("got: %q, want: %q", err, want)
		}
	})
}
