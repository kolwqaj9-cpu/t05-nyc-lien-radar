package main

import (
	"fmt"
	"os"

	"github.com/kolwqaj9-cpu/t05-nyc-lien-radar"
)

func main() {
	src := ""
	if len(os.Args) > 1 {
		src = os.Args[1]
	}
	fmt.Println(lienradar.GateURL(src))
}
