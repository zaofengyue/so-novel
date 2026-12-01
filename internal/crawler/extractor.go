package crawler

import (
	"bytes"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/antchfx/htmlquery"
	"github.com/zaofengyue/so-novel/internal/dsl"
	"golang.org/x/net/html"
)

var dslOrAttrSuffixPattern = regexp.MustCompile(`@(js:|java:|href|src|content|value)`)

type ContentType int

const (
	ContentText ContentType = iota
	ContentHTML
	ContentAttrHref
	ContentAttrSrc
	ContentAttrContent
	ContentAttrValue
)

func ParseHTML(rawHTML string) (*html.Node, error) {
	return html.Parse(strings.NewReader(rawHTML))
}

func StripSelector(query string) string {
	if query == "" {
		return ""
	}
	if loc := dslOrAttrSuffixPattern.FindStringIndex(query); loc != nil && loc[0] > 0 {
		return query[:loc[0]]
	}
	return query
}

func DetectContentType(query string) ContentType {
	if strings.Contains(query, "@href") {
		return ContentAttrHref
	}
	if strings.Contains(query, "@src") {
		return ContentAttrSrc
	}
	if strings.HasPrefix(query, "meta[") {
		return ContentAttrContent
	}
	return ContentText
}

func SelectNodes(root *html.Node, query string) []*html.Node {
	if root == nil || strings.TrimSpace(query) == "" {
		return nil
	}
	selector := strings.TrimSpace(StripSelector(query))
	if selector == "" {
		return nil
	}
	isXPath := strings.HasPrefix(selector, "/") || strings.HasPrefix(selector, "(")
	if isXPath {
		nodes, err := htmlquery.QueryAll(root, selector)
		if err != nil {
			return nil
		}
		return nodes
	}
	doc := goquery.NewDocumentFromNode(root)
	return doc.Find(selector).Nodes
}

func Extract(root *html.Node, query string, baseURI string) string {
	if strings.TrimSpace(query) == "" {
		return ""
	}
	return ExtractWithType(root, query, DetectContentType(query), baseURI)
}

func ExtractWithType(root *html.Node, query string, ctype ContentType, baseURI string) string {
	if root == nil || strings.TrimSpace(query) == "" {
		return ""
	}
	nodes := SelectNodes(root, query)
	if len(nodes) == 0 {
		return ""
	}
	raw := getNodesContent(nodes, ctype, baseURI)
	if strings.Contains(query, "@js:") || strings.Contains(query, "@java:") {
		out, err := dsl.Run(query, raw, true)
		if err == nil {
			return out
		}
	}
	return raw
}

func ExtractNodeContent(node *html.Node, query string, ctype ContentType, baseURI string) string {
	if node == nil {
		return ""
	}
	val := getNodesContent([]*html.Node{node}, ctype, baseURI)
	if strings.Contains(query, "@js:") || strings.Contains(query, "@java:") {
		out, err := dsl.Run(query, val, true)
		if err == nil {
			return out
		}
	}
	return val
}

func getNodesContent(nodes []*html.Node, ctype ContentType, baseURI string) string {
	if len(nodes) == 0 {
		return ""
	}
	switch ctype {
	case ContentText:
		var parts []string
		for _, n := range nodes {
			txt := strings.TrimSpace(goquery.NewDocumentFromNode(n).Text())
			if txt != "" {
				parts = append(parts, txt)
			}
		}
		return strings.Join(parts, " ")
	case ContentHTML:
		var buf bytes.Buffer
		for _, n := range nodes {
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				_ = html.Render(&buf, c)
			}
		}
		return buf.String()
	case ContentAttrHref:
		return resolveAttr(nodes[0], "href", baseURI, true)
	case ContentAttrSrc:
		return resolveAttr(nodes[0], "src", baseURI, true)
	case ContentAttrContent:
		return resolveAttr(nodes[0], "content", baseURI, false)
	case ContentAttrValue:
		return resolveAttr(nodes[0], "value", baseURI, false)
	default:
		return ""
	}
}

func resolveAttr(node *html.Node, attr string, baseURI string, makeAbs bool) string {
	val := strings.TrimSpace(htmlquery.SelectAttr(node, attr))
	if val == "" || !makeAbs || strings.HasPrefix(val, "http://") || strings.HasPrefix(val, "https://") {
		return val
	}
	base, err := url.Parse(baseURI)
	if err != nil {
		return val
	}
	ref, err := url.Parse(val)
	if err != nil {
		return val
	}
	return base.ResolveReference(ref).String()
}
