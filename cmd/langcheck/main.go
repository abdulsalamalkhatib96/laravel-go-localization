package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
)

func run() error {
	dir := flag.String("dir", "lang", "trusted catalog directory")
	def := flag.String("default", "en", "default BCP 47 locale")
	locales := flag.String("locales", "en,ar", "comma-separated allowlist")
	fallback := flag.String("fallback", "", "fallback locale")
	dump := flag.Bool("dump", false, "print sorted catalog keys")
	flag.Parse()
	root, err := os.OpenRoot(*dir)
	if err != nil {
		return err
	}
	defer root.Close()
	c, err := i18n.Load(root.FS(), i18n.Config{Default: *def, Supported: strings.Split(*locales, ","), Fallback: *fallback})
	if err != nil {
		return err
	}
	if *dump {
		for _, t := range c.Tags() {
			for _, key := range c.Keys(t) {
				fmt.Printf("%s %s\n", t, key)
			}
		}
	}
	issues := c.Lint()
	for _, issue := range issues {
		fmt.Fprintf(os.Stderr, "%s: %s %s\n", issue.Locale, issue.Kind, issue.Key)
	}
	if len(issues) != 0 {
		return fmt.Errorf("langcheck: %d catalog discrepancies", len(issues))
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
