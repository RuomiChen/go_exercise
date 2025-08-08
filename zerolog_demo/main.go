package main

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// main 是zerolog的简单示例
// 它演示了基本的日志记录
// zerolog使用json格式记录日志
// zerolog的日志级别有Trace, Debug, Info, Warn, Error, Fatal, Panic
// zerolog支持自定义日志输出
func main() {
	// 控制台格式
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().Str("user", "charlie").Int("id", 789).Msg("User login")
	log.Warn().Msg("This is a warning")
}
