package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	for _, pair := range []struct{ label, secret string }{
		{"pin123456", "123456"},
		{"teacher123", "teacher123"},
	} {
		h, err := bcrypt.GenerateFromPassword([]byte(pair.secret), 12)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s: %s\n", pair.label, string(h))
	}
}
