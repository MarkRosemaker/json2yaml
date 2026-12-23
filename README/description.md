`json2yaml` is a Go package that converts JSON text to YAML, for use with [JSON v2](https://pkg.go.dev/encoding/json/v2).

It is for Go programs that have JSON, or types that are ready for it, and want YAML for people to read and edit, such as
a configuration file. The keys keep their order, and every value its type: the string `"true"` stays a string.

To write Go types as YAML in one call, use [`yaml`](https://github.com/MarkRosemaker/yaml), which is built on this
package. [`yaml2json`](https://github.com/MarkRosemaker/yaml2json) converts the other way.
