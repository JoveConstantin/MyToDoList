package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func nextDate(now time.Time, dstart string, repeat string) (string, error) {

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректный формат даты начала отсчёта: %s", dstart)
	}
	err = isValidRepeat(repeat)

	if err != nil {
		return "", fmt.Errorf("некорректные данные: %w", err)
	}

	splitedRepeat := strings.Split(repeat, " ")
	if splitedRepeat[0] == "d" {
		interval, err := strconv.Atoi(splitedRepeat[1])
		if err != nil {
			return "", fmt.Errorf("ошибка преобразования строки в число")
		}
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				return date.Format(dateFormat), nil
			}

		}
	}
	if splitedRepeat[0] == "y" {
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				return date.Format(dateFormat), nil
			}
		}
	}
	return "", fmt.Errorf("Непредвиденный алгоритм")
}

func isValidRepeat(repeat string) error {
	if repeat == "" {
		return nil
	}
	repeatSplit := strings.Split(repeat, " ")
	if len(repeatSplit) > 0 {
		switch repeatSplit[0] {
		case "d", "w", "y", "m": //Это для прохождения теста AddTask, "w"и "m" ещё не реализованы
		default:
			return fmt.Errorf("некорректное правило повторения")
		}

		if (repeatSplit[0] != "d" || len(repeatSplit) < 2 || len(repeatSplit) > 2) && (repeatSplit[0] != "y" || len(repeatSplit) > 1) {
			return fmt.Errorf("некорректное правило повторения")
		}
		if repeatSplit[0] == "d" {
			val, err := strconv.Atoi(repeatSplit[1])
			if err != nil {
				return errors.New("ошибка преобразования строки в число")
			}
			if val > 400 {
				return fmt.Errorf("превышено максимально допустимое число дней, максимум: 400, а передано: %d", val)
			}
			if val < 0 {
				return fmt.Errorf("количество дней должно быть больше 0, а передано: %d", val)
			}

		}
	}

	return nil
}

func afterNow(date, now time.Time) bool {
	dates := date.Format(dateFormat)
	nows := now.Format(dateFormat)
	dateForCompare, _ := time.Parse(dateFormat, dates) //это чтобы сравнение было без учёта времени
	nowForCompare, _ := time.Parse(dateFormat, nows)
	if dateForCompare.After(nowForCompare) {
		return true
	}
	return false
}

func nextDayHandler(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	nowStr := req.FormValue("now")
	date := req.FormValue("date")
	repeat := req.FormValue("repeat")
	if date == "" || repeat == "" {
		http.Error(w, "отсутствует дата или правило повторения", http.StatusBadRequest)
		return
	}
	var err error
	var nowTime time.Time
	if nowStr == "" {
		nowTime = time.Now()
	} else {
		nowTime, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			nowTime = time.Now()
		}
	}
	result, err := nextDate(nowTime, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))

}
