package parser

import (
	"bytes"
	"net/url"
	"path/filepath"
	"strings"
)

func IsHTML(path string, data []byte) bool {
	ext := filepath.Ext(path)
	if ext == ".html" || ext == ".htm" || ext == "" {
		return true
	}

	return bytes.HasPrefix(data, []byte("<!DOCTYPE html>"))
}

func NormURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)

	if !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}

	return url.Parse(raw)
}
