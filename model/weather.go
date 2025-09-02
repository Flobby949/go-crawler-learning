package model

type DailyWeather struct {
	City         string
	Date         string
	DayInWeek    string
	DayWeather   string // 白天天气
	DayWind      string // 白天风向
	DayHighTemp  string // 白天高温
	NightWeather string // 夜间天气
	NightWind    string // 夜间风向
	NightLowTemp string // 夜间低温
}
