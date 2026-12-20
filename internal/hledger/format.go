package hledger

import (
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/thedavidweng/monarchmoney-cli/internal/cache"
)

func accountPrefix(group string) string {
	switch strings.ToLower(group) {
	case "liability":
		return "liabilities"
	case "investment":
		return "investments"
	default:
		return "assets"
	}
}

func oneline(s string) string {
	needsNormalize := false
	whitespace := false
	previousWhitespace := false
	for _, r := range s {
		whitespace = unicode.IsSpace(r)
		if whitespace && (previousWhitespace || r != ' ') {
			needsNormalize = true
			break
		}
		previousWhitespace = whitespace
	}
	if strings.TrimSpace(s) != s {
		needsNormalize = true
	}
	if !needsNormalize {
		return s
	}

	var b strings.Builder
	b.Grow(len(s))
	write := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if write {
				b.WriteByte(' ')
				write = false
			}
			continue
		}
		b.WriteRune(r)
		write = true
	}
	return strings.TrimSuffix(b.String(), " ")
}

func appendSplitDetail(dst []byte, sp *cache.Split, title, notes string) []byte {
	wrote := false
	if m := oneline(sp.Merchant); m != "" && !strings.EqualFold(m, title) {
		dst = append(dst, "merchant: "...)
		dst = append(dst, m...)
		wrote = true
	}
	if n := oneline(sp.Notes); n != "" && n != notes {
		if wrote {
			dst = append(dst, " | "...)
		}
		dst = append(dst, "note: "...)
		dst = append(dst, n...)
	}
	return dst
}

func splitDetail(sp *cache.Split, title, notes string) string {
	return string(appendSplitDetail(nil, sp, title, notes))
}

func (g *generator) slugify(name string) string {
	if slug, ok := g.slugCache[name]; ok {
		return slug
	}
	slug := slugify(name)
	g.slugCache[name] = slug
	return slug
}

func slugify(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	prevDash := true
	for _, r := range strings.ToLower(name) {
		alnum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if !alnum {
			prevDash = true
			continue
		}
		if prevDash && b.Len() > 0 {
			b.WriteByte('-')
		}
		b.WriteRune(r)
		prevDash = false
	}
	if b.Len() == 0 {
		return "unnamed"
	}
	return b.String()
}

func title(t *cache.Transaction) string {
	for _, s := range []string{t.Merchant, t.PlaidName, t.ProviderDescription} {
		if s = oneline(s); s != "" {
			return s
		}
	}
	return "unknown"
}

func isCashTicker(ticker string) bool {
	return strings.HasPrefix(strings.ToUpper(ticker), "CUR:")
}

func cents(v float64) int64 {
	return int64(math.Round(v * 100))
}

func appendMoney(dst []byte, c int64) []byte {
	negative := c < 0
	if negative {
		c = -c
		dst = append(dst, '-')
	}
	dst = strconv.AppendInt(dst, c/100, 10)
	dst = append(dst, '.')
	remainder := c % 100
	if remainder < 10 {
		dst = append(dst, '0')
	}
	return strconv.AppendInt(dst, remainder, 10)
}

func appendDollars(dst []byte, c int64) []byte {
	dst = append(dst, baseCommodity...)
	return appendMoney(dst, c)
}

func dollars(c int64) string {
	return string(appendDollars(make([]byte, 0, 13), c))
}

func appendFloatTrim(dst []byte, value float64, precision int) []byte {
	start := len(dst)
	dst = strconv.AppendFloat(dst, value, 'f', precision, 64)
	end := len(dst)
	for end > start && dst[end-1] == '0' {
		end--
	}
	if end > start && dst[end-1] == '.' {
		end--
	}
	return dst[:end]
}

func quantity(q float64) string {
	return string(appendFloatTrim(make([]byte, 0, 24), q, 6))
}

func price(p float64) string {
	return string(appendFloatTrim(make([]byte, 0, 20), p, 4))
}
