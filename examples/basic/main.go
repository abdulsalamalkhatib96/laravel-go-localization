package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
	"golang.org/x/text/language"
)

//go:embed lang/*.json
var assets embed.FS

func main() {
	dir, err := fs.Sub(assets, "lang")
	if err != nil {
		log.Fatal(err)
	}
	catalog, err := i18n.Load(dir, i18n.Config{Default: "en", Supported: []string{"en", "ar"}})
	if err != nil {
		log.Fatal(err)
	}
	n, err := i18n.ParseNumber("3")
	if err != nil {
		log.Fatal(err)
	}
	msg, err := catalog.Plural(language.Arabic, "orders.items", n, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg)
}
