package main

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getH1FromHTML(html string) string {
	var h1Content string

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return h1Content
	}

	h1Content = doc.Find("h1").Text()
	return h1Content
}

func getFirstParagraphFromHTML(html string) string {
	var firstParagraph string

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return firstParagraph
	}

	main := doc.Find("main")
	firstParagraph = main.Find("p").First().Text()
	// if no <p> in <main> look for any
	if firstParagraph == "" {
		firstParagraph = doc.Find("p").First().Text()
	}
	return firstParagraph
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	var urls []string

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return urls, err
	}

	aElements := doc.Find("a[href]")
	for _, el := range aElements.Nodes {
		for _, attr := range el.Attr {
			if attr.Key == "href" {
				parsed, err := url.Parse(attr.Val)
				if err != nil {
					return urls, err
				}
				if len(parsed.Path) > 0 && parsed.Path[0] == '/' {
					normalizedBaseUrl := strings.TrimSuffix(baseURL.String(), "/")
					urls = append(urls, normalizedBaseUrl+"/"+parsed.Path[1:])
					continue
				}
				urls = append(urls, parsed.String())
			}
		}
	}

	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	var imageUrls []string

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return imageUrls, err
	}

	imgElements := doc.Find("img[src]")
	for _, el := range imgElements.Nodes {
		for _, attr := range el.Attr {
			if attr.Key == "src" {
				parsed, err := url.Parse(attr.Val)
				if err != nil {
					return imageUrls, err
				}
				if len(parsed.Path) > 0 && parsed.Path[0] == '/' {
					normalizedBaseUrl := strings.TrimSuffix(baseURL.String(), "/")
					imageUrls = append(imageUrls, normalizedBaseUrl+"/"+parsed.Path[1:])
					continue
				}
				imageUrls = append(imageUrls, parsed.String())
			}
		}
	}

	return imageUrls, nil
}

func extractPageData(html, pageURL string) PageData {
	var page PageData

	currentUrl, err := url.Parse(pageURL)
	if err != nil {
		return page
	}
	baseUrl := currentUrl
	baseUrl.Path = ""
	baseUrl.RawQuery = ""
	baseUrl.Fragment = ""

	urls, err := getURLsFromHTML(html, baseUrl)
	if err != nil {
		return page
	}
	imageUrls, err := getImagesFromHTML(html, baseUrl)
	if err != nil {
		return page
	}

	page.URL = pageURL
	page.H1 = getH1FromHTML(html)
	page.FirstParagraph = getFirstParagraphFromHTML(html)
	page.OutgoingLinks = urls
	page.ImageURLs = imageUrls

	return page
}
