package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DateForm - константа для формата YYYYMMDD
const DateForm = "20060102"

// afterNow сравнивает две даты и возвращать `true`, если первая дата больше второй.
func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	if y1 > y2 {
		return true
	}
	if y1 < y2 {
		return false
	}
	if m1 > m2 {
		return true
	}
	if m1 < m2 {
		return false
	}
	return d1 > d2
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	//Проверка на пустое правило
	if repeat == "" {
		return "", errors.New("Repetition rule is empty")
	}

	//Разбор исходной даты
	start, err := time.Parse(DateForm, dstart)
	if err != nil {
		return "", errors.New("Error of DateFormat")
	}

	//Разбор правила на части
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("Incorrect rule format")
	}

	//Обработка различных правил
	switch parts[0] {
	//d <число> — задача переносится на указанное число дней.
	case "d":
		if len(parts) != 2 {
			return "", errors.New("For rule `d` you should specify the number of days")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", errors.New("The number of days should be between 1 and 400")
		}
		//Сдвиг даты на `days` до тех пор, пока не стане больше `now`
		date := start
		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(DateForm), nil

		//y — задача выполняется ежегодно. При выполнении задачи дата перенесётся на год вперёд.
	case "y":
		date := start
		for {
			nextYear := date.AddDate(1, 0, 0)
			if date.Month() == time.February && date.Day() == 29 && nextYear.Day() == 28 {
				nextYear = time.Date(nextYear.Year(), time.March, 1, 0, 0, 0, 0, time.UTC)
			}
			date = nextYear
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(DateForm), nil

		//Было время разобрать дополнительно `звёздочку`

		//Правило дней недели
	case "w":
		if len(parts) != 2 {
			return "", errors.New("For rule `w` you should specify the week day")
		}
		weekdays := make(map[time.Weekday]bool)
		for _, s := range strings.Split(parts[1], ",") {
			dayNum, err := strconv.Atoi(s)
			if err != nil || dayNum < 1 || dayNum > 7 {
				return "", errors.New("Day number should be between 1 and 7")
			}
			//Из-за специфики расположения дней недели в Go (вск идет первым, с индексом `0`) и задании, пришлось чуть упорядочить:
			var wd time.Weekday
			if dayNum == 7 {
				wd = time.Sunday
			} else {
				wd = time.Weekday(dayNum)
			}
			weekdays[wd] = true
		}
		date := start
		for {
			//Выход, если текущая дата стоит послек `now` и подходит день недели
			date = date.AddDate(0, 0, 1)
			if afterNow(date, now) && weekdays[date.Weekday()] {
				break
			}
			if date.Sub(start) > 24*time.Hour*1000 {
				return "", errors.New("Couldn't find the required date is within 1000 days ")
			}
		}
		return date.Format(DateForm), nil

		//Правило месяцев
	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("For the rule `m`, you need to specify the days and optionally the months")
		}
		days := strings.Split(parts[1], ",")
		daySet := make(map[int]bool)
		for _, s := range days {
			dayNum, err := strconv.Atoi(s)
			if err != nil {
				return "", errors.New("Incorrect `day` format")
			}
			if dayNum < -2 || dayNum > 31 || dayNum == 0 {
				return "", errors.New("Day should be between -2 to -1 or 1 to 31")
			}
			daySet[dayNum] = true
		}

		monthSet := make(map[time.Month]bool)
		if len(parts) == 3 {
			for _, s := range strings.Split(parts[2], ",") {
				month, err := strconv.Atoi(s)
				if err != nil || month < 1 || month > 12 {
					return "", errors.New("Month number should be between 1 to 12")
				}
				monthSet[time.Month(month)] = true
			}
		} else {
			for i := 1; i <= 12; i++ {
				monthSet[time.Month(i)] = true
			}
		}
		date := start
		for {
			date = date.AddDate(0, 0, 1)
			if afterNow(date, now) {
				if !monthSet[date.Month()] {
					continue
				}
				day := date.Day()
				lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
				if daySet[-1] && day == lastDay {
					break
				}
				if daySet[-2] && day == lastDay-1 {
					break
				}
				if daySet[day] {
					break
				}
			}
			if date.Sub(start) > 24*time.Hour*1000 {
				return "", errors.New("Couldn't find the required date is within 1000 days ")
			}
		}
		return date.Format(DateForm), nil

	default:
		return "", errors.New("Incorrect date format. Please, try again")
	}
}

//ОБРАБОТЧИКИ

// nextDayHandler обрабатывает GET-запросы к ../api/nextdate..
func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	//Значения параметров запросов
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	//Параметр date - обязателен
	if dateStr == "" {
		http.Error(w, "Parameter `date` not specified", http.StatusBadRequest)
		return
	}

	var (
		now time.Time
		err error
	)
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateForm, nowStr)
		if err != nil {
			http.Error(w, "Incorrect format `now`: "+err.Error(), http.StatusBadRequest)
			return
		}
	}

	//Вызов функции NextDate
	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(next))
}
