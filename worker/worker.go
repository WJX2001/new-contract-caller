package worker

import (
	"context"
	"fmt"
	"math/big"
	"new-contract-caller/common/tasks"
	"new-contract-caller/driver"
	"time"

	"github.com/ethereum/go-ethereum/log"
)

type WorkerConfig struct {
	LoopInterval time.Duration
}

type Worker struct {
	workerConfig   *WorkerConfig
	deg            *driver.DriverEngine
	resourceCtx    context.Context
	resourceCancel context.CancelFunc
	tasks          tasks.Group
}

func NewWorker(deg *driver.DriverEngine, workerConfig *WorkerConfig, shutdown context.CancelCauseFunc) (*Worker, error) {
	resCtx, resCancel := context.WithCancel(context.Background())

	return &Worker{
		deg:            deg,
		workerConfig:   workerConfig,
		resourceCtx:    resCtx,
		resourceCancel: resCancel,
		tasks: tasks.Group{HandleCrit: func(err error) {
			shutdown(fmt.Errorf("critical error in bridge processor: %w", err))
		}},
	}, nil
}

func (wk *Worker) Start() error {
	log.Info("starting worker processor...")
	tickerEventWorker := time.NewTicker(wk.workerConfig.LoopInterval)
	wk.tasks.Go(func() error {
		for range tickerEventWorker.C {
			log.Info("start handler random for vrf")
			// 每隔一段时间 会发一笔交易更新一下ProcessCallerVrf
			err := wk.ProcessCallerVrf()
			if err != nil {
				log.Error("process caller vrf fail", "err", err)
				return err
			}
		}
		return nil
	})
	return nil
}

func (wk *Worker) Close() error {
	wk.resourceCancel()
	return wk.tasks.Wait()
}

func (wk *Worker) ProcessCallerVrf() error {

	var randomList []*big.Int

	randomList = append(randomList, big.NewInt(1000))
	randomList = append(randomList, big.NewInt(1001))
	randomList = append(randomList, big.NewInt(1002))

	txReceipt, err := wk.deg.FulfillRandomWords(big.NewInt(22222222), randomList)
	if err != nil {
		log.Error("fulfill random words fail", "err", err)
		return err
	}
	if txReceipt.Status == 1 {
		log.Info("call contract success ......")
	}
	return nil
}
