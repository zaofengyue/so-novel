package exporter

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/zaofengyue/so-novel/internal/model"
)

func TestExportEPUBAndTXT(t *testing.T) {
	tmpDir := t.TempDir()
	chDir := filepath.Join(tmpDir, "测试书籍 (测试作者) EPUB")
	if err := os.MkdirAll(chDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(chDir, "1_第一章 开始.html"), []byte("<h1>第一章 开始</h1><p>你好世界</p><br>"), 0o644); err != nil {
		t.Fatal(err)
	}

	book := model.BookInfo{
		BookName: "测试书籍",
		Author:   "测试作者",
		Intro:    "测试简介",
	}

	cfg := model.AppConfig{
		DownloadPath: tmpDir,
		ExtName:      "epub",
	}
	epubPath, err := Export(context.Background(), cfg, book, chDir)
	if err != nil {
		t.Fatalf("Export EPUB failed: %v", err)
	}
	zr, err := zip.OpenReader(epubPath)
	if err != nil {
		t.Fatalf("Open EPUB zip failed: %v", err)
	}
	_ = zr.Close()

	cfg.ExtName = "txt"
	cfg.TxtEncoding = "UTF-8"
	txtPath, err := Export(context.Background(), cfg, book, chDir)
	if err != nil {
		t.Fatalf("Export TXT failed: %v", err)
	}
	if _, err := os.Stat(txtPath); err != nil {
		t.Fatalf("TXT output missing: %v", err)
	}
}
