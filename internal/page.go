package page

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type Page struct {
	Url     *url.URL
	Checked map[string]bool
	mu      sync.Mutex
	wg      sync.WaitGroup
	Sem     chan struct{}
	Broken  []string
}

func NewPage(raw string, maxConcurrent int) *Page {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return &Page{
		Url:     u,
		Checked: make(map[string]bool),
		Sem:     make(chan struct{}, maxConcurrent),
	}
}

func (p *Page) ReadPage(link string) {
	p.mu.Lock()
	if p.Checked[link] {
		p.mu.Unlock()
		return
	}

	p.Checked[link] = true
	p.mu.Unlock()

	p.Sem <- struct{}{}
	p.wg.Add(1)

	go func() {
		defer func() {
			<-p.Sem
			p.wg.Done()
		}()

		fmt.Println("Reading page:", link)
		request, err := http.Get(link)
		if err != nil {
			fmt.Println("Error fetching the URL:", link)
			return
		}
		defer request.Body.Close()

		if request.StatusCode >= 400 {
			p.mu.Lock()
			p.Broken = append(p.Broken, fmt.Sprintf("%s (%d)", link, request.StatusCode))
			p.mu.Unlock()
			fmt.Println("❌ Error:", request.StatusCode, "in URL", link)
			return
		}

		body, err := io.ReadAll(request.Body)

		if err != nil {
			fmt.Println("Error reading body")
			return
		}

		raw := strings.NewReader(string(body))

		doc, err := html.Parse(raw)

		if err != nil {
			fmt.Println("Error parsing HTML:")
			return
		}

		links := extractLinks(doc, link)

		for _, link := range links {
			if isInternalLink(p.Url, link) {
				p.ReadPage(link)
			}

		}
	}()

}

func (p *Page) Wait() {
	p.wg.Wait()
}

func extractLinks(doc *html.Node, baseUrl string) []string {
	var links []string
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.DataAtom == atom.A {
			for _, a := range n.Attr {
				if a.Key != "href" {
					continue
				}

				href := strings.TrimSpace(a.Val)
				abs := resolverURL(baseUrl, href)

				if abs != "" {
					links = append(links, abs)
				}

				break
			}
		}
	}

	return links
}

func resolverURL(base, href string) string {
	u, err := url.Parse(href)

	if err != nil {
		return ""
	}

	baseUrl, err := url.Parse(base)

	if err != nil {
		return ""
	}

	res := baseUrl.ResolveReference(u)

	return res.String()
}

func isInternalLink(base *url.URL, link string) bool {
	u, err := url.Parse(link)

	if err != nil {
		return false
	}

	return u.Host == base.Host
}
