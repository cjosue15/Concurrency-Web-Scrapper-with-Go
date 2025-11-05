package main

import (
	"fmt"

	page "github.com/cjosue15/web-scrapper/internal"
)

var domain = "https://scrape-me.dreamsofcode.io"

func main() {

	p := page.NewPage(domain, 10)
	p.ReadPage(p.Url.String())
	p.Wait()

	fmt.Println("\n===== Broken Links Report =====")
	for _, b := range p.Broken {
		fmt.Println(b)
	}
	fmt.Printf("Total broken links: %d\n", len(p.Broken))
}
