package main

import (
	"flag"
	"fmt"
)

func main() {

	name := flag.String("s", "", "secret name")
	name1 := flag.String("b", "", "name")
	name2 := flag.String("c", "", "name")
	flag.Parse()

	fmt.Println(*name)
	fmt.Println(*name1)
	fmt.Println(*name2)

}
