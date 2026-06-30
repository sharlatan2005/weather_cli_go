package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	apiURL        = "https://api.open-meteo.com/v1/forecast"
	permLatitude  = "58.01"
	permLongitude = "56.25"
	// timezone       = "Asia/Yekaterinburg"
	weather_params = "temperature_2m,relative_humidity_2m,precipitation,precipitation_probability,wind_speed_10m"
)

func main() {
	today := flag.Bool("today", false, "Прогноз погоды на сегодня")
	week := flag.Bool("week", false, "Прогноз погоды на неделю")
	now := flag.Bool("now", false, "Погода сейчас")
	day := flag.String("day", "", "Погода в конкретный день YYYY-MM-DD")
	period := flag.String("period", "", "Прогноз на период YYYY-MM-DD YYYY-MM-DD")

	flag.Parse()

	commands := 0
	if *today {
		commands++
	}
	if *week {
		commands++
	}
	if *now {
		commands++
	}
	if *day != "" {
		commands++
	}
	if *period != "" {
		commands++
	}

	if commands == 0 {
		fmt.Println("Ошибка: укажите -today, -week, -now, -day, -period")
		flag.Usage()
		os.Exit(1)
	}

	if commands > 1 {
		fmt.Println("Ошибка: укажите только одну команду")
		os.Exit(1)
	}

	var startDate, endDate string
	var exactDayDate string

	if *period != "" {
		startDate, endDate = validatePeriod(*period)
	}

	if *day != "" {
		exactDayDate = validateDate(*day)
	}

	baseURL, err := url.Parse(apiURL)
	if err != nil {
		panic(err)
	}

	params := url.Values{}
	params.Add("latitude", permLatitude)
	params.Add("longitude", permLongitude)
	// params.Add("timezone", timezone)

	switch {
	case *today:
		params.Add("hourly", weather_params)
		now := time.Now()
		dateStr := now.Format("2006-01-02")
		params.Add("start_date", dateStr)
		params.Add("end_date", dateStr)
	case *week:
		params.Add("hourly", weather_params)
	case *now:
		params.Add("current", weather_params)
	case *day != "":
		params.Add("hourly", weather_params)
		params.Add("start_date", exactDayDate)
		params.Add("end_date", exactDayDate)
	case *period != "":
		params.Add("hourly", weather_params)
		params.Add("start_date", startDate)
		params.Add("end_date", endDate)
	}

	baseURL.RawQuery = params.Encode()
	proxyURL, err := url.Parse("http://127.0.0.1:10808")

	if err != nil {
		panic(err)
	}

	httpClient := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		},
	}

	resp, err := httpClient.Get(baseURL.String())
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		panic(fmt.Sprintf("Ошибка: %s, тело: %s", resp.Status, string(body)))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	var result map[string]any
	err = json.Unmarshal(body, &result)
	if err != nil {
		panic(err)
	}

	if hourlyData, ok := result["hourly"]; ok {
		hourlyJSON, _ := json.Marshal(hourlyData)
		var hourly HourlyWeather
		json.Unmarshal(hourlyJSON, &hourly)

		fmt.Println("ПРОГНОЗ ПОГОДЫ ПО ДНЯМ:")
		fmt.Println("Время | Темп. | Влаж. | Осадки | Вер.% | Ветер")
		fmt.Println("------|-------|-------|--------|-------|------")
		printDailyForecast(hourly)
	} else if currentData, ok := result["current"]; ok {
		currentJSON, _ := json.Marshal(currentData)
		var current CurrentWeather
		json.Unmarshal(currentJSON, &current)

		fmt.Printf("ПОГОДА В ДАННЫЙ МОМЕНТ:\n")
		fmt.Println("Время | Темп. | Влаж. | Осадки | Вер.% | Ветер")
		fmt.Println("------|-------|-------|--------|-------|------")
		printCurrentForecast(current)
	}
}

func validatePeriod(period string) (string, string) {
	dates := strings.Fields(period)
	fmt.Println(dates)
	if len(dates) != 2 {
		fmt.Println("Ошибка: укажите две даты для флага -period в кавычках: \"YYYY-MM-DD YYYY-MM-DD\"")
		os.Exit(1)
	}

	startDate := dates[0]
	endDate := dates[1]

	d1, err1 := time.Parse("2006-01-02", startDate)
	d2, err2 := time.Parse("2006-01-02", endDate)

	if err1 != nil || err2 != nil {
		fmt.Println("Ошибка: даты должны быть в формате YYYY-MM-DD")
		os.Exit(1)
	}

	if d1.After(d2) {
		fmt.Println("Ошибка: первая дата должна быть раньше второй")
		os.Exit(1)
	}

	return startDate, endDate
}

func validateDate(day string) string {
	_, err := time.Parse("2006-01-02", day)

	if err != nil {
		fmt.Println("Ошибка: дата должна быть в формате YYYY-MM-DD")
		os.Exit(1)
	}

	return day
}

type HourlyWeather struct {
	Time       []string  `json:"time"`
	Temp       []float64 `json:"temperature_2m"`
	Humidity   []int     `json:"relative_humidity_2m"`
	Precip     []float64 `json:"precipitation"`
	PrecipProb []int     `json:"precipitation_probability"`
	Wind       []float64 `json:"wind_speed_10m"`
}

func printDailyForecast(hourly HourlyWeather) {
	currentDay := ""

	for i := 0; i < len(hourly.Time); i++ {
		t, _ := time.Parse("2006-01-02T15:04", hourly.Time[i])
		day := t.Format("2006-01-02")

		if day != currentDay {
			currentDay = day
			fmt.Printf("\n=== %s ===\n", t.Format("02.01.2006"))
		}

		// Печатаем данные за час
		fmt.Printf("%s | %.1f°C | %d%% | %.1fмм | %d%% | %.1fм/c\n",
			t.Format("15:04"),
			hourly.Temp[i],
			hourly.Humidity[i],
			hourly.Precip[i],
			hourly.PrecipProb[i],
			hourly.Wind[i],
		)
	}
}

type CurrentWeather struct {
	Time       string  `json:"time"`
	Temp       float64 `json:"temperature_2m"`
	Humidity   int     `json:"relative_humidity_2m"`
	Precip     float64 `json:"precipitation"`
	PrecipProb int     `json:"precipitation_probability"`
	Wind       float64 `json:"wind_speed_10m"`
}

func printCurrentForecast(current CurrentWeather) {

	t, _ := time.Parse("2006-01-02T15:04", current.Time)

	fmt.Printf("%s | %.1f°C | %d%% | %.1fмм | %d%% | %.1fм/c\n",
		t.Format("15:04"),
		current.Temp,
		current.Humidity,
		current.Precip,
		current.PrecipProb,
		current.Wind,
	)

}
