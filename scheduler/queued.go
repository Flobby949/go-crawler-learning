package scheduler

import "single-crawler/engine"

type QueuedScheduler struct {
	requestChan chan engine.Request
	workerChan  chan chan engine.Request
}

func (qs *QueuedScheduler) Submit(request engine.Request) {
	qs.requestChan <- request
}

func (qs *QueuedScheduler) WorkerReady(w chan engine.Request) {
	qs.workerChan <- w
}

func (qs *QueuedScheduler) WorkerChan() chan engine.Request {
	return make(chan engine.Request)
}

func (qs *QueuedScheduler) Run() {
	qs.requestChan = make(chan engine.Request)
	qs.workerChan = make(chan chan engine.Request)
	go func() {
		var requestQueue []engine.Request
		var workerQueue []chan engine.Request
		for {
			var activeRequest engine.Request
			var activeWorker chan engine.Request
			// 如果队列中都有数据，取出
			if len(requestQueue) > 0 && len(workerQueue) > 0 {
				activeRequest = requestQueue[0]
				activeWorker = workerQueue[0]
			}
			select {
			case r := <-qs.requestChan:
				requestQueue = append(requestQueue, r)
			case w := <-qs.workerChan:
				workerQueue = append(workerQueue, w)
				// 分发
			case activeWorker <- activeRequest:
				// 删除
				requestQueue = requestQueue[1:]
				workerQueue = workerQueue[1:]
			default:
			}
		}
	}()
}
