package engine

import "fmt"

type ConcurrentEngine struct {
	Scheduler Scheduler
	WorkCount int
}

type Scheduler interface {
	ReadyNotifier
	// Submit 提交任务
	Submit(Request)
	// WorkerChan 获取空闲的处理器
	WorkerChan() chan Request
	// Run 启动调度器
	Run()
}

type ReadyNotifier interface {
	// WorkerReady 任务结束，通知调度器
	WorkerReady(chan Request)
}

func (concurrentEngine *ConcurrentEngine) Run(seeds ...Request) {

	out := make(chan ParseResult)
	concurrentEngine.Scheduler.Run()

	for i := 0; i < concurrentEngine.WorkCount; i++ {
		createWorker(concurrentEngine.Scheduler.WorkerChan(), out, concurrentEngine.Scheduler)
	}

	for _, r := range seeds {
		concurrentEngine.Scheduler.Submit(r)
	}

	itemCount := 0
	for {
		result := <-out
		for _, item := range result.Items {
			fmt.Println("收集到resultItem #", itemCount, "item = ", item)
			itemCount++
		}
		// 继续提交任务
		for _, request := range result.Requests {
			concurrentEngine.Scheduler.Submit(request)
		}
	}
}

func createWorker(in chan Request, out chan ParseResult, ready ReadyNotifier) {
	go func() {
		for {
			ready.WorkerReady(in)
			request := <-in
			workerResult, err := worker(request)
			if err != nil {
				continue
			}
			out <- workerResult
		}
	}()
}
