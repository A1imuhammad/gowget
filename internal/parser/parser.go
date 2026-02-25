package parser

import (
	"bytes"
	"fmt"
	"io"
	"mywget/internal/crawler"
	"net/url"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"
)

func ParseAllLinks(c *crawler.Crawler, data []byte, URL *url.URL, depth int) ([]*url.URL, []byte, error) {

	if depth > c.Depth {
		return nil, nil, fmt.Errorf("превышен максимальный уровень вложенности")
	}

	var links []*url.URL
	var err error

	if IsHTML(URL.Path, data) {
		links, _, err = ParseAndRewriteLinks(bytes.NewReader(data), URL)
		if err != nil {
			return nil, nil, err
		}
	}

	var allLinks []*url.URL
	for _, l := range links {
		// проверяем, что ссылка не является внешней
		if l.Host != URL.Host {
			continue
		}

		// пропускаем уже пройденные ссылки
		if _, ok := c.Visited.LoadOrStore(l.String(), true); ok {
			continue
		}

		allLinks = append(allLinks, l)

		if depth < c.Depth {
			res, err := c.Fetch(l, 2)
			if err != nil {
				continue
			}

			subLinks, _, _ := ParseAllLinks(c, res, l, depth+1)
			allLinks = append(allLinks, subLinks...)
		}
	}

	return allLinks, nil, nil
}

func ParseAndRewriteLinks(r io.Reader, URL *url.URL) ([]*url.URL, []byte, error) {
	var links []*url.URL
	seen := make(map[string]struct{})

	attrMap := map[string]string{
		"a":      "href",
		"link":   "href",
		"img":    "src",
		"script": "src",
		"iframe": "src",
		"source": "src",
		"video":  "src",
		"audio":  "src",
		"embed":  "src",
		"object": "data",
	}

	doc, err := html.Parse(r)
	if err != nil {
		return nil, nil, err
	}
	// определяем текущую путь к файлу для перезаписи
	curPath := filepath.Join(URL.Host, URL.Host, URL.Path)
	if strings.HasSuffix(URL.Path, "/") || filepath.Ext(URL.Path) == "" {
		curPath = filepath.Join(curPath, "index.html")
	}

	// рекурсивная функция для обхода узлов HTML
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if key, ok := attrMap[n.Data]; ok {
				for i, attr := range n.Attr {
					if attr.Key != key || strings.TrimSpace(attr.Val) == "" {
						continue
					}

					parsedURL, err := url.Parse(strings.TrimSpace(attr.Val))
					if err != nil {
						continue
					}

					absURL := URL.ResolveReference(parsedURL)

					// пропускаем пройденные ссылки
					if _, ok := seen[absURL.String()]; !ok {
						seen[absURL.String()] = struct{}{}
						links = append(links, absURL)
					}

					// пропускаем ссылки на другие домены
					if absURL.Host != URL.Host {
						continue
					}

					// опрделяем целевой путь к файлу для перезаписи
					targPath := filepath.Join(URL.Host, URL.Host, absURL.Path)
					if strings.HasSuffix(absURL.Path, "/") || filepath.Ext(absURL.Path) == "" {
						targPath = filepath.Join(targPath, "index.html")
					}

					// перезаписываем ссылки на относительные пути
					relPath, err := filepath.Rel(filepath.Dir(curPath), targPath)
					if err != nil {
						continue
					}

					n.Attr[i].Val = filepath.ToSlash(relPath)
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)

	var buf bytes.Buffer
	if err := html.Render(&buf, doc); err != nil {
		return nil, nil, err
	}

	return links, buf.Bytes(), nil
}
