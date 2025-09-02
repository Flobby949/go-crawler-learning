package parser

import (
	"log"
	"regexp"
	"single-crawler/engine"
)

const movieUrlReg = `<a href="(https://movie.douban.com/subject/[0-9]+/)"[^>]*>([^<]+)</a>`

func ParseType(contents []byte) engine.ParseResult {
	re := regexp.MustCompile(movieUrlReg)
	matches := re.FindAllSubmatch(contents, -1)

	log.Default().Println(len(matches))

	result := engine.ParseResult{}
	for _, m := range matches {
		result.Items = append(result.Items, "Movie "+string(m[2]))
		result.Requests = append(result.Requests, engine.Request{
			Url:        string(m[1]),
			ParserFunc: engine.NilParser,
		})
	}

	return result
}
