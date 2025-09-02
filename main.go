package main

import (
	"single-crawler/constant"
	_ "single-crawler/douban/parser"
	"single-crawler/engine"
	"single-crawler/scheduler"
	weather "single-crawler/weather/parser"
	_ "single-crawler/zhenai/parser"
)

func main() {
	concurrentEngine := engine.ConcurrentEngine{
		Scheduler: &scheduler.QueuedScheduler{},
		WorkCount: 100,
	}

	concurrentEngine.Run(engine.Request{
		Url:        constant.WeatherUrl + "/web/weather/map.html",
		ParserFunc: weather.ParseCityList,
	})
}
