package crawler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"mywget/internal/fetcher"
	"mywget/internal/saver"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
)

type Crawler struct {
	Client    *http.Client
	Depth     int
	Visited   sync.Map
	RobotsMap *robotstxt.RobotsData
}

// New создает новый экземпляр Crawler. Crawler представляет собой структуру для обхода веб-сайтов.
func New(depth int) *Crawler {
	return &Crawler{
		Client: &http.Client{
			Timeout: 5 * time.Second,
		},
		Depth:   depth,
		Visited: sync.Map{},
	}
}

// Fetch выполняет HTTP-запрос и возвращает содержимое ресурса.
func (c *Crawler) Fetch(URL *url.URL, retries int) ([]byte, error) {
	var data []byte
	var err error

	for i := 0; i <= retries; i++ {
		data, err = fetcher.Fetch(URL, c.Client)
		if err == nil {
			return data, nil
		}
		// если произошла ошибка, проверяем, является ли она таймаутом
		if errors.Is(err, context.DeadlineExceeded) {
			log.Printf("таймаут при запросе %s (попытка %d/%d)", URL.String(), i+1, retries+1)
			time.Sleep(time.Second * 2)
			continue
		}

		break
	}

	return nil, err
}

// Save сохраняет содержимое ресурса в файл.
func (c *Crawler) Save(u *url.URL, data []byte) error {
	err := saver.SaveFile(u, data)
	if err != nil {
		return fmt.Errorf("save file: %w", err)
	}

	return nil
}

func (c *Crawler) LoadRobots(baseURL *url.URL) error {
	robotsURL := fmt.Sprintf("%s://%s/robots.txt", baseURL.Scheme, baseURL.Host)

	parsedURL, err := url.Parse(robotsURL)
	if err != nil {
		return err
	}

	data, err := fetcher.Fetch(parsedURL, c.Client)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}

	c.RobotsMap, err = robotstxt.FromBytes(data)
	if err != nil {
		return err
	}

	return nil
}
