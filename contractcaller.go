package contract_caller

import (
	"context"
	"math/big"
	"new-contract-caller/config"
	"new-contract-caller/driver"
	// "new-contract-caller/synchronizer/node"
	"new-contract-caller/worker"
	"sync/atomic"

	common2 "new-contract-caller/common"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/log"
)

type ContractCaller struct {
	worker   *worker.Worker
	shutdown context.CancelCauseFunc
	stopped  atomic.Bool
}

func NewContractCaller(ctx context.Context, cfg *config.Config, shutdown context.CancelCauseFunc) (*ContractCaller, error) {

	// ethClient, err := node.DialEthClient(ctx, cfg.Chain.ChainRpcUrl)
	// if err != nil {
	// 	log.Error("new eth client fail", "err", err)
	// 	return nil, err
	// }

	ethcli, err := driver.EthClientWithTimeout(ctx, cfg.Chain.ChainRpcUrl)
	if err != nil {
		log.Error("new eth client fail", "err", err)
		return nil, err
	}

	callerPrivateKey, _, err := common2.ParseWalletPrivKeyAndContractAddr(
		"ContractCaller",
		cfg.Chain.Mnemonic,
		cfg.Chain.CallerHDPath,
		cfg.Chain.PrivateKey,
		cfg.Chain.DappLinkVrfContractAddress,
		cfg.Chain.Passphrase,
	)

	decg := &driver.DriverEngineConfig{
		ChainClient:               ethcli,
		ChainId:                   big.NewInt(int64(cfg.Chain.ChainId)),
		DappLinkVrfAddress:        common.HexToAddress(cfg.Chain.DappLinkVrfContractAddress),
		CallerAddress:             common.HexToAddress(cfg.Chain.CallerAddress),
		PrivateKey:                callerPrivateKey,
		NumConfirmations:          cfg.Chain.Confirmations,
		SafeAbortNonceTooLowCount: cfg.Chain.SafeAbortNonceTooLowCount,
	}

	engine, err := driver.NewDriverEngine(ctx, decg)
	if err != nil {
		log.Error("new driver eingine fail", "err", err)
		return nil, err
	}

	workerConfig := &worker.WorkerConfig{
		LoopInterval: cfg.Chain.CallInterval,
	}

	workerProcessor, err := worker.NewWorker(engine, workerConfig, shutdown)
	if err != nil {
		log.Error("new event processor fail", "err", err)
		return nil, err
	}

	return &ContractCaller{
		worker:   workerProcessor,
		shutdown: shutdown,
	}, nil
}

func (cc *ContractCaller) Start(ctx context.Context) error {
	err := cc.worker.Start()
	if err != nil {
		return err
	}
	return nil
}

func (cc *ContractCaller) Stop(ctx context.Context) error {
	err := cc.worker.Close()
	if err != nil {
		return err
	}
	return nil
}

func (cc *ContractCaller) Stopped() bool {
	return cc.stopped.Load()
}
