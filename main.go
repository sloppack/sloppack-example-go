package main

import (
	"fmt"
	"os"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	var art strings.Builder
	for i := 0; i < 36; i++ {
		w := 580 - 15*i
		h := 360 - 9*i
		fmt.Fprintf(&art, `<rect x="%d" y="%d" width="%d" height="%d" rx="9"/>`, -w/2, -h/2, w, h)
	}
	source, err := os.ReadFile("index.html")
	check(err)
	check(os.MkdirAll("dist", 0755))
	check(os.WriteFile("dist/index.html", []byte(strings.Replace(string(source), "<!--print-->", art.String(), 1)), 0644))
}
