package flags

import (
	"time"

	"github.com/spf13/pflag"
)

type Flags struct {
	MaxConcurrency int
	Depth          int
	Url            string
	Timeout        time.Duration
	Help           bool
	Robots         bool
}

func Parse() Flags {
	var f Flags

	pflag.IntVarP(&f.MaxConcurrency, "concurrency", "c", 10, "количество параллельных запросов")
	pflag.IntVarP(&f.Depth, "depth", "d", 0, "глубина поиска")
	pflag.StringVarP(&f.Url, "url", "u", "", "адрес для поиска")
	pflag.DurationVarP(&f.Timeout, "timeout", "t", 10*time.Second, "время ожидания ответа")
	pflag.BoolVarP(&f.Help, "help", "h", false, "помощь")
	pflag.BoolVarP(&f.Robots, "robots", "r", false, "robots.txt")
	pflag.Parse()
	return f
}
