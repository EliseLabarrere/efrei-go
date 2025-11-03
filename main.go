package main

import (
	"fmt"
	"flag"
	"log"
	"github.com/EliseLabarrere/efrei-go/greeter"
)

func main() {
	var lang string
	flag.StringVar(&lang, "lang", "en", "Langugage for the greeting(en, fr, es, de)")
	flag.Parse()

	greeting, err := greeter.Greet(greeter.Language(lang))
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Println(greeting)
}