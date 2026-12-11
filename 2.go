package main

import (
	"fmt"
	"unicode/utf8"
)

func show(s string) {
	fmt.Printf("%s | bytes=%d runes=%d\n",
		s, len(s), utf8.RuneCountInString(s))
}

func main() {
	show("Hello, world!")
	show("Сәлем, әлем!")
	show("Hello, 世界")
}
