package config

import "time"

type Config struct {
	MaxConcurrency int
	Depth          int
	Url            string
	Timeout        time.Duration
	ShowHelp       bool
	Robots         bool
}

func New(depth int, url string, timeout time.Duration, showHelp bool, maxConcurrency int, robots bool) Config {
	return Config{
		MaxConcurrency: maxConcurrency,
		Depth:          depth,
		Url:            url,
		Timeout:        timeout,
		ShowHelp:       showHelp,
		Robots:         robots,
	}
}
