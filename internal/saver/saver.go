package saver

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func SaveFile(URL *url.URL, data []byte) error {

	localPath := filepath.Join("mirror_sites", URL.Host, URL.Path)

	if strings.HasSuffix(URL.Path, "/") || filepath.Ext(URL.Path) == "" {
		localPath = filepath.Join(localPath, "index.html")
	}

	dir := filepath.Dir(localPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("не удалось создать диекторию для сохранения сайта %s: %w", localPath, err)
	} else {
		log.Printf("создана директория: %s", dir)
	}

	if err := os.WriteFile(localPath, data, 0644); err != nil {
		return fmt.Errorf("не удалось сохранить ресурс %s: %w", localPath, err)
	} else {
		log.Printf("сохранено в файл: %s", localPath)
	}

	return nil
}
