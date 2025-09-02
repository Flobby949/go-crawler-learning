package parser

import (
	"regexp"
	"single-crawler/constant"
	"single-crawler/engine"
)

const typeListReg = `<a href="(/typerank\?type_name=[^"]*)"[^>]*>([^<]+)</a>`

func ParseTypeList(contents []byte) engine.ParseResult {
	re := regexp.MustCompile(typeListReg)
	matches := re.FindAllSubmatch(contents, -1)

	result := engine.ParseResult{}
	limit := 2
	for _, m := range matches {
		if limit--; limit < 0 {
			break
		}
		result.Items = append(result.Items, string(m[2]))
		result.Requests = append(result.Requests, engine.Request{
			Url:        constant.DouBanUrl + string(m[1]),
			ParserFunc: ParseType,
		})

	}
	return result
}
