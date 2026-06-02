package challenge

// func main() {
// 	p := fmt.Println
// 	p(AddDays("2024-02-28", 1))  // -> "2024-02-29", true
// 	p(AddDays("2023-02-28", 1))  // -> "2023-03-01", true
// 	p(AddDays("1900-02-28", 1))  //-> "1900-03-01", true
// 	p(AddDays("2024-02-29", -1)) //-> "2024-02-28", true
// 	p(AddDays("2020-01-01", -1)) //-> "2019-12-31", true
// 	p(AddDays("2024-13-01", 10)) // -> "", false
// }

func AddDays(date string, days int) (string, bool) {
	if !isValidDate(date) {
		return "", false
	}

	year := atoi(date[0:4])
	month := atoi(date[5:7])
	day := atoi(date[8:10])

	day += days
	if day < 1 {
		month--
		if month < 1 {
			month = 12
			year--
			if year < 1 {
				return "", false
			}
		}
		switch month {
		case 1, 3, 5, 7, 8, 10, 12:
			day += 31
		case 4, 6, 9, 11:
			day += 30
		case 2:
			if isLeapYear(year) {
				day += 29
			} else {
				day += 28
			}
		}
	}

	switch month {
	case 1, 3, 5, 7, 8, 10:
		if day > 31 {
			day -= 31
			month++
		}
	case 4, 6, 9, 11:
		if day > 30 {
			day -= 30
			month++
		}
	case 2:
		if isLeapYear(year) {
			if day > 29 {
				day -= 29
				month++
			}
		} else {
			if day > 28 {
				day -= 28
				month++
			}
		}
	case 12:
		if day > 31 {
			day -= 31
			month = 1
			year++
			if year > 9999 {
				return "", false
			}
		}
	}
	yearStr := itoa(year)
	monthStr := itoa(month)
	dayStr := itoa(day)
	if len(yearStr) < 4 {

		for i := 1; i <= 4-len(itoa(year)); i++ {
			yearStr = "0" + yearStr
		}
	}
	if len(monthStr) < 2 {
		for i := 1; i <= 2-len(itoa(month)); i++ {
			monthStr = "0" + monthStr
		}
	}
	if len(dayStr) < 2 {
		for i := 1; i <= 2-len(itoa(day)); i++ {
			dayStr = "0" + dayStr
		}
	}

	return yearStr + "-" + monthStr + "-" + dayStr, true
}

func isValidDate(date string) bool {
	if len(date) != 10 {
		return false
	}
	year := date[0:4]
	month := date[5:7]
	day := date[8:10]

	if date[4] != '-' || date[7] != '-' {
		return false
	}

	if !isNumeric(year) || !isNumeric(month) || !isNumeric(day) {
		return false
	}

	switch atoi(month) {
	case 1, 3, 5, 7, 8, 10, 12:
		if atoi(day) > 31 {
			return false
		}
	case 4, 6, 9, 11:
		if atoi(day) > 30 {
			return false
		}
	case 2:
		if isLeapYear(atoi(year)) {
			if atoi(day) > 29 {
				return false
			}
		} else {
			if atoi(day) > 28 {
				return false
			}
		}
	default:
		return false
	}
	return true
}

func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func atoi(s string) int {
	result := 0
	for i := 0; i < len(s); i++ {
		result = result*10 + int(s[i]-'0')
	}
	return result
}

func isLeapYear(year int) bool {
	if year%400 == 0 || (year%4 == 0) && (year%100 != 0) {
		return true
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
