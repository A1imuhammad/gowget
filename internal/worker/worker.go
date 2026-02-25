package worker

import (
	"bytes"
	"log"
	"mywget/internal/crawler"
	"mywget/internal/parser"
	"net/url"
	"sync"
)

// Job представляет задачу для обработки.
type Job struct {
	URL   *url.URL
	Depth int
}

type Worker struct {
	Crawler    *crawler.Crawler 
	URL    *url.URL         
	Jobs       chan *Job        
	MaxWorkers int              
	wg         *sync.WaitGroup
}
func New(crawler *crawler.Crawler, baseURL *url.URL, maxWorkers int, wg *sync.WaitGroup) *Worker {
	return &Worker{
		Crawler:    crawler,
		URL:    baseURL,
		Jobs:       make(chan *Job, maxWorkers*2), 
		MaxWorkers: maxWorkers,
		wg:         wg,
	}
}

func (w *Worker) Start() {
	for i := 0; i < w.MaxWorkers; i++ {
		w.wg.Add(1)
		go w.worker()
	}

	w.wg.Add(1)
	go w.processAllURL()

	w.wg.Wait() 
}

func (w *Worker) worker() {
	defer w.wg.Done()

	for job := range w.Jobs {
		w.processJob(job)
	}
}

func (w *Worker) processJob(job *Job) {

	if w.Crawler.RobotsMap != nil {
		uaGroup := w.Crawler.RobotsMap.FindGroup("*") 
		if !uaGroup.Test(job.URL.Path) {
			log.Printf("robots.txt не разрешается: пропускаем %s", job.URL)
			return
		}
	}

	// скачиваем ресурс
	data, err := w.Crawler.Fetch(job.URL, 2)
	if err != nil {
		log.Printf("fetch error %s: %v", job.URL, err)
		return
	}


	// парсим ресурс
	if parser.IsHTML(job.URL.Path, data) {
		_, data, err = parser.ParseAndRewriteLinks(bytes.NewReader(data), job.URL)
		if err != nil {
			log.Printf("parse error %s: %v", job.URL, err)
			return
		}
	}

	// сохраняем ресурс
	if err := w.Crawler.Save(job.URL, data); err != nil {
		log.Printf("save error %s: %v", job.URL, err)
	}
}

func (w *Worker) processAllURL() {
	defer w.wg.Done()

	data, err := w.Crawler.Fetch(w.URL, 2)
	if err != nil {
		close(w.Jobs)
		return
	}

	allLinks, _, err := parser.ParseAllLinks(w.Crawler, data, w.URL, 0)
	if err != nil {
		close(w.Jobs)
		return
	}

	
	for _, link := range allLinks {
		w.Jobs <- &Job{
			URL:   link,
			Depth: w.Crawler.Depth,
		}
	}

	close(w.Jobs)
}
