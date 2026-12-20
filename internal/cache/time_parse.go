package cache

import "time"

func parseRFC3339Fast(s string) (time.Time, error) {
	if len(s) == len("2006-01-02T15:04:05Z") &&
		s[4] == '-' && s[7] == '-' && s[10] == 'T' && s[13] == ':' && s[16] == ':' && s[19] == 'Z' {
		digits := true
		var vals [6]int
		pos := [][2]int{{0, 4}, {5, 7}, {8, 10}, {11, 13}, {14, 16}, {17, 19}}
		for i, p := range pos {
			v := 0
			for k := p[0]; k < p[1]; k++ {
				c := s[k]
				if c < '0' || c > '9' {
					digits = false
					break
				}
				v = v*10 + int(c-'0')
			}
			if !digits {
				break
			}
			vals[i] = v
		}
		if digits {
			return time.Date(vals[0], time.Month(vals[1]), vals[2], vals[3], vals[4], vals[5], 0, time.UTC), nil
		}
	}
	return time.Parse(time.RFC3339, s)
}
