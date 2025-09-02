package parser

import (
	"log"
	"regexp"
	"single-crawler/constant"
	"single-crawler/engine"
)

const cityReg = `<a href="(/web/weather/[0-9a-z-]+)">([^<]+)</a>`

func ParseCityList(contents []byte) engine.ParseResult {
	re := regexp.MustCompile(cityReg)
	matches := re.FindAllSubmatch(contents, -1)

	result := engine.ParseResult{}
	limit := 50
	for _, m := range matches {
		if limit--; limit < 0 {
			break
		}
		cityName := string(m[2])
		result.Items = append(result.Items, cityName)
		result.Requests = append(result.Requests, engine.Request{
			Url: constant.WeatherUrl + string(m[1]),
			ParserFunc: func(bytes []byte) engine.ParseResult {
				return parseCityWeather(bytes, cityName)
			},
		})
	}
	log.Default().Println("length: ", len(result.Items))
	return result
}
