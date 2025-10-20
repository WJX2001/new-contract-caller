package main

import (
	"context"
	"fmt"
	"new-contract-caller/common/opio"
	"os"

	"github.com/ethereum/go-ethereum/log"
)

func main() {

	fmt.Printf("Hello, World!")
	log.SetDefault(log.NewLogger(log.NewTerminalHandlerWithLevel(os.Stderr, log.LevelInfo, true)))
	app := NewCli()
	// 创建一个带有中断阻塞器的上下文，这允许程序优雅处理系统中断信号
	ctx := opio.WithInterruptBlocker(context.Background())
	if err := app.RunContext(ctx, os.Args); err != nil {
		log.Error("Application failed", err)
		os.Exit(1)
	}
}
