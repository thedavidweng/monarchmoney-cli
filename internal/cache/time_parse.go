package cache

import "time"

func parseRFC3339Fast(s string) (time.Time, error) {
	if len(s) != len("2006-01-02T15:04:05Z") ||
		s[4] != '-' || s[7] != '-' || s[10] != 'T' || s[13] != ':' || s[16] != ':' || s[19] != 'Z' {
		return time.Parse(time.RFC3339, s)
	}
	if s[0] < '0' || s[0] > '9' ||
		s[1] < '0' || s[1] > '9' ||
		s[2] < '0' || s[2] > '9' ||
		s[3] < '0' || s[3] > '9' ||
		s[5] < '0' || s[5] > '9' ||
		s[6] < '0' || s[6] > '9' ||
		s[8] < '0' || s[8] > '9' ||
		s[9] < '0' || s[9] > '9' ||
		s[11] < '0' || s[11] > '9' ||
		s[12] < '0' || s[12] > '9' ||
		s[14] < '0' || s[14] > '9' ||
		s[15] < '0' || s[15] > '9' ||
		s[17] < '0' || s[17] > '9' ||
		s[18] < '0' || s[18] > '9' {
		return time.Parse(time.RFC3339, s)
	}

	year := int(s[0]-'0')*1000 + int(s[1]-'0')*100 + int(s[2]-'0')*10 + int(s[3]-'0')
	month := int(s[5]-'0')*10 + int(s[6]-'0')
	day := int(s[8]-'0')*10 + int(s[9]-'0')
	hour := int(s[11]-'0')*10 + int(s[12]-'0')
	minute := int(s[14]-'0')*10 + int(s[15]-'0')
	second := int(s[17]-'0')*10 + int(s[18]-'0')
	if month < 1 || month > 12 || day < 1 || day > 31 || hour > 23 || minute > 59 || second > 59 {
		return time.Parse(time.RFC3339, s)
	}

	maxDay := 31
	switch month {
	case 4, 6, 9, 11:
		maxDay = 30
	case 2:
		maxDay = 28
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			maxDay = 29
		}
	}
	if day > maxDay {
		return time.Parse(time.RFC3339, s)
	}
	return time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC), nil
}
