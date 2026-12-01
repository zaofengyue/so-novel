package dsl

import (
	"encoding/base64"
	"testing"
)

func TestParseIgnoresAtInsideJS(t *testing.T) {
	input := `#content@js:r=r.replace(/user@example\.com/g,'[email]');@java:base64.decode()`
	res := Parse(input)
	if res.Init != "#content" {
		t.Fatalf("expected init #content, got %q", res.Init)
	}
	if len(res.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(res.Steps))
	}
	if res.Steps[0].Lang != "js" || res.Steps[1].Lang != "java" {
		t.Fatalf("unexpected step langs: %+v", res.Steps)
	}
}

func TestRunJSAndJavaPipeline(t *testing.T) {
	encoded := base64.StdEncoding.EncodeToString([]byte("第一章 正文内容"))
	dslInput := `div@js:r=r.trim();@java:base64.decode()`
	out, err := Run(dslInput, "  "+encoded+"  ", true)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if out != "第一章 正文内容" {
		t.Fatalf("unexpected output: %q", out)
	}
}
