```sh
go get github.com/MarkRosemaker/json2yaml
```

`Convert` returns a node that [`gopkg.in/yaml.v3`](https://pkg.go.dev/gopkg.in/yaml.v3) writes as YAML, and that you can
change first, for example to add comments:

```go
package main

import (
	"fmt"

	"github.com/MarkRosemaker/json2yaml"
	"gopkg.in/yaml.v3"
)

func main() {
	n, err := json2yaml.Convert([]byte(`{"version":"1.10","port":8080,"motd":"Welcome!\nHave fun."}`))
	if err != nil {
		panic(err)
	}

	n.HeadComment = "written by a program"

	b, err := yaml.Marshal(n)
	if err != nil {
		panic(err)
	}

	fmt.Print(string(b))
}
```

This prints:

```yaml
# written by a program
version: "1.10"
port: 8080
motd: |-
    Welcome!
    Have fun.
```

- **Strings** are written in quotes where YAML would read them as something else, such as `"1.10"`.
- **Text of several lines** is written as a block, or in quotes where YAML could not read the block back.
- **Numbers** are written as they are in the JSON.
