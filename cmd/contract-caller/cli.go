package main

import (
	"context"
	"new-contract-caller/common/cliapp"
	"new-contract-caller/config"

	"github.com/ethereum/go-ethereum/log"
	"github.com/urfave/cli/v2"
	contract_caller "new-contract-caller"
	flag2 "new-contract-caller/flags"
)

func runContractCaller(ctx *cli.Context, shutdown context.CancelCauseFunc) (cliapp.Lifecycle, error) {
	log.Info("run contract caller")
	// 1. 加载配置
	cfg, err := config.LoadConfig(ctx)
	if err != nil {
		log.Error("failed to load config", "err", err)
		return nil, err
	}
	// 2. 创建 DappLinkVrf 对象
	return contract_caller.NewContractCaller(ctx.Context, &cfg, shutdown)
}

func NewCli() *cli.App {
	flags := flag2.Flags
	return &cli.App{
		Version:              "v0.0.1",
		Description:          "An indexer of all optimism events with a serving api layer",
		EnableBashCompletion: true,
		Commands: []*cli.Command{
			{
				Name:        "caller",
				Flags:       flags,
				Description: "Runs contract caller",
				Action:      cliapp.LifecycleCmd(runContractCaller),
			},
			{
				Name:        "version",
				Description: "print version",
				Action: func(ctx *cli.Context) error {
					cli.ShowVersion(ctx)
					return nil
				},
			},
		},
	}
}
