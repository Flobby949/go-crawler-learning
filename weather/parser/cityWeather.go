package parser

import (
	"bytes"
	"github.com/PuerkitoBio/goquery"
	"single-crawler/engine"
	"single-crawler/model"
	"strings"
)

// <div class="pull-left day">
// <div class="day-item">星期四<br>08/07</div>
// <div class="day-item dayicon"><img src="/static/img/w/icon/w1.png"></div>
// <div class="day-item">多云</div>
// <div class="day-item">东南风</div>
// <div class="day-item">微风</div>
// <div class="day-item bardiv"><div class="bar" style="top:0px; bottom:0px;"><div class="high">34℃</div><div class="low">24℃</div></div></div>
// <div class="day-item nighticon"><img src="/static/img/w/icon/w4.png"></div>
// <div class="day-item">雷阵雨</div>
// <div class="day-item">南风</div>
// <div class="day-item">微风</div>
// </div>

func parseCityWeather(contents []byte, cityName string) engine.ParseResult {
	document, err := goquery.NewDocumentFromReader(bytes.NewReader(contents))
	if err != nil {
		panic(err)
	}
	// 获取pull-left类和day类的元素
	dayItems := document.Find(".pull-left.day")

	var weekWeather []model.DailyWeather

	// 遍历获取到的元素
	dayItems.Each(func(i int, selection *goquery.Selection) {
		day := model.DailyWeather{}
		day.City = cityName
		// 遍历元素中具有day-item类的元素
		selection.Find(".day-item").Each(func(i int, selection *goquery.Selection) {
			// log.Default().Printf("selection %d: %v \n", i, selection.Text())
			switch i {
			case 0:
				dayBytes := []byte(selection.Text())
				day.Date = string(dayBytes[len(dayBytes)-5:])
				day.DayInWeek = string(dayBytes[:len(dayBytes)-5])
			case 2:
				day.DayWeather = selection.Text()
			case 3:
				day.DayWind = selection.Text()
			case 5:
				tempArr := strings.Split(selection.Text(), "℃")
				day.DayHighTemp = tempArr[1]
				day.NightLowTemp = tempArr[0]
			case 7:
				day.NightWeather = selection.Text()
			case 8:
				day.NightWind = selection.Text()
			}
		})
		// fmt.Printf("day: %+v \n", day)
		weekWeather = append(weekWeather, day)
	})

	result := engine.ParseResult{
		Items: []interface{}{weekWeather},
	}
	return result
}
