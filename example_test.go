package json2yaml_test

import (
	"fmt"

	"github.com/MarkRosemaker/json2yaml"
	"gopkg.in/yaml.v3"
)

func ExampleConvert() {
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
	// Output:
	// # written by a program
	// version: "1.10"
	// port: 8080
	// motd: |-
	//     Welcome!
	//     Have fun.
}
