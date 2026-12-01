package crawler

import "testing"

func TestExtractCSSAndXPath(t *testing.T) {
	htmlStr := `<html><body><div id="box"><a href="/book/1.html">测试书名</a><span class="author">作者：张三</span></div></body></html>`
	doc, err := ParseHTML(htmlStr)
	if err != nil {
		t.Fatal(err)
	}

	href := Extract(doc, "#box > a@href", "https://example.com/")
	if href != "https://example.com/book/1.html" {
		t.Fatalf("expected absolute href, got %q", href)
	}

	author := Extract(doc, `//*[@id="box"]/span@js:r=r.replace('作者：','')`, "https://example.com/")
	if author != "张三" {
		t.Fatalf("expected 张三, got %q", author)
	}
}
