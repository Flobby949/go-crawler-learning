package engine

import (
	"log"
	"single-crawler/fetcher"
)

type SingleEngine struct {
}

func (singleEngine *SingleEngine) Run(seeds ...Request) {
	var requests []Request
	for _, r := range seeds {
		requests = append(requests, r)
	}

	for len(requests) > 0 {
		r := requests[0]
		requests = requests[1:]

		parseResult, err := worker(r)
		if err != nil {
			continue
		}

		requests = append(requests, parseResult.Requests...)
		for _, item := range parseResult.Items {
			log.Default().Printf("Got item %v \n", item)
		}
	}

	log.Default().Println("Crawler Task Done!")
}

func worker(r Request) (ParseResult, error) {
	body, err := fetcher.FetchWithRetry(r.Url)
	if err != nil {
		log.Default().Printf("Fetch Url Fail: %s \tFetch error: %v \n", r.Url, err)
		return ParseResult{}, err
	}
	// log.Default().Println("Fetch Url Success: ", string(body))
	return r.ParserFunc(body), nil
}
