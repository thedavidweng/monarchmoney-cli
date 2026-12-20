package hledger

import (
	"sort"
	"strconv"
	"strings"

	"github.com/thedavidweng/monarchmoney-cli/internal/cache"
)

func prepare(data *Data) *generator {
	accountCount := len(data.Accounts)
	transactionCount := len(data.Transactions)
	g := &generator{
		accounts:      make([]cache.Account, 0, accountCount),
		byID:          make(map[string]cache.Account, accountCount),
		txIndex:       make(map[string]int, transactionCount),
		txText:        make([]transactionText, 0, transactionCount),
		txs:           make([]cache.Transaction, 0, transactionCount),
		investMap:     make(map[string][]cache.Holding),
		names:         make(map[string]string, accountCount),
		slugCache:     make(map[string]string, accountCount),
		categoryCache: make(map[categoryKey]string),
		anchor:        data.Anchor,
	}

	g.accounts = append(g.accounts, data.Accounts...)
	sort.Slice(g.accounts, func(i, j int) bool { return g.accounts[i].ID < g.accounts[j].ID })
	for _, a := range g.accounts {
		g.byID[a.ID] = a
	}
	g.deriveNames()

	for i := range data.Transactions {
		t := &data.Transactions[i]
		if t.Pending {
			continue
		}
		acc, ok := g.byID[t.AccountID]
		if !ok || strings.EqualFold(acc.TypeGroup, "investment") {
			continue
		}
		g.txs = append(g.txs, *t)
	}
	sort.SliceStable(g.txs, func(i, j int) bool {
		if !g.txs[i].Date.Equal(g.txs[j].Date) {
			return g.txs[i].Date.Before(g.txs[j].Date)
		}
		return g.txs[i].ID < g.txs[j].ID
	})
	g.txText = g.txText[:len(g.txs)]
	for i := range g.txs {
		t := &g.txs[i]
		g.txIndex[t.ID] = i
		text := transactionText{
			title:               title(t),
			notes:               oneline(t.Notes),
			plaidName:           oneline(t.PlaidName),
			providerDescription: oneline(t.ProviderDescription),
			goal:                strings.TrimSpace(oneline(t.GoalName) + " " + t.GoalID),
		}
		if len(t.Tags) > 0 {
			text.tags = tagNames(t.Tags, nil)
			sort.Strings(text.tags)
		}
		if len(t.Splits) > 0 {
			text.splitDetails = make([]string, len(t.Splits))
			for j := range t.Splits {
				text.splitDetails[j] = splitDetail(&t.Splits[j], text.title, text.notes)
			}
		}
		text.date = string(t.Date.AppendFormat(make([]byte, 0, 10), "2006-01-02"))
		g.txText[i] = text
	}

	g.holdings = make([]cache.Holding, 0, len(data.Holdings))
	for _, h := range data.Holdings {
		if _, ok := g.byID[h.AccountID]; ok {
			g.holdings = append(g.holdings, h)
		}
	}
	sort.Slice(g.holdings, func(i, j int) bool { return g.holdings[i].ID < g.holdings[j].ID })
	for _, h := range g.holdings {
		if strings.EqualFold(g.byID[h.AccountID].TypeGroup, "investment") {
			g.investMap[h.AccountID] = append(g.investMap[h.AccountID], h)
		}
	}
	for id := range g.investMap {
		hs := g.investMap[id]
		sort.Slice(hs, func(i, j int) bool {
			ci, cj := isCashTicker(hs[i].Ticker), isCashTicker(hs[j].Ticker)
			if ci != cj {
				return !ci
			}
			return hs[i].Ticker < hs[j].Ticker
		})
	}

	g.order = make([]string, 0, len(g.accounts))
	for _, a := range g.accounts {
		g.order = append(g.order, a.ID)
	}
	sort.SliceStable(g.order, func(i, j int) bool { return g.names[g.order[i]] < g.names[g.order[j]] })

	g.pairTransfers()
	g.prepareMetadata()
	g.computeBalances()
	g.gaps, g.gapTotal = g.computeBalanceGaps()
	g.prepareRenderState()
	g.sizeHint = len(header) + len(g.accounts)*96 + len(g.txs)*256 + len(g.holdings)*160 + 256
	return g
}

func (g *generator) prepareRenderState() {
	commodities := make(map[string]bool)
	for _, hs := range g.investMap {
		for _, h := range hs {
			if !isCashTicker(h.Ticker) && h.Quantity != 0 {
				commodities[h.Ticker] = true
			}
		}
	}
	g.commodities = make([]string, 0, len(commodities))
	for ticker := range commodities {
		g.commodities = append(g.commodities, ticker)
	}
	sort.Strings(g.commodities)

	g.investOrder = make([]string, 0, len(g.investMap))
	for id := range g.investMap {
		g.investOrder = append(g.investOrder, id)
	}
	sort.Slice(g.investOrder, func(i, j int) bool { return g.names[g.investOrder[i]] < g.names[g.investOrder[j]] })

	if g.anchor.IsZero() {
		return
	}
	g.priceTotals = make(map[string]priceAggregate)
	for _, h := range g.holdings {
		if isCashTicker(h.Ticker) || h.Quantity == 0 {
			continue
		}
		p := g.priceTotals[h.Ticker]
		p.quantity += h.Quantity
		p.value += h.Value
		g.priceTotals[h.Ticker] = p
	}
	g.priceTickers = make([]string, 0, len(g.priceTotals))
	for ticker := range g.priceTotals {
		g.priceTickers = append(g.priceTickers, ticker)
	}
	sort.Strings(g.priceTickers)
}

func (g *generator) balanceGaps() (gaps []Gap, total int64) {
	return g.gaps, g.gapTotal
}

func (g *generator) computeBalanceGaps() (gaps []Gap, total int64) {
	for _, id := range g.order {
		if strings.EqualFold(g.byID[id].TypeGroup, "investment") {
			continue
		}
		d := cents(g.byID[id].CurrentBalance) - g.computed[id]
		if d != 0 {
			gaps = append(gaps, Gap{Account: g.names[id], Cents: d})
			total += d
		}
	}
	return gaps, total
}

func (g *generator) prepareMetadata() {
	for i := range g.txs {
		t := &g.txs[i]
		var partner *cache.Transaction
		partnerIndex := -1
		if partnerID, paired := g.pairs[t.ID]; paired && t.ID <= partnerID {
			partnerIndex = g.txIndex[partnerID]
			partner = &g.txs[partnerIndex]
		}
		var out strings.Builder
		out.Grow(256)
		buf := newJournalBuffer(&out)
		g.renderMetadata(buf, i, t, partner, partnerIndex)
		_ = buf.finish()
		g.txText[i].metadata = out.String()
	}
}

func (g *generator) computeBalances() {
	g.computed = make(map[string]int64, len(g.accounts))
	for i := range g.txs {
		t := &g.txs[i]
		partnerID, paired := g.pairs[t.ID]
		if paired && t.ID > partnerID {
			continue
		}
		switch {
		case paired:
			g.computed[t.AccountID] += cents(t.Amount)
			partner := &g.txs[g.txIndex[partnerID]]
			g.computed[partner.AccountID] += cents(partner.Amount)
		case strings.EqualFold(t.CategoryGroupType, "transfer"):
			g.computed[t.AccountID] += cents(t.Amount)
		default:
			sum := int64(0)
			for _, sp := range t.Splits {
				sum += cents(sp.Amount)
			}
			if len(t.Splits) == 0 {
				sum = cents(t.Amount)
			}
			g.computed[t.AccountID] += sum
		}
	}
}

func (g *generator) deriveNames() {
	used := make(map[string]bool, len(g.accounts))
	for _, a := range g.accounts {
		base := accountPrefix(a.TypeGroup) + ":monarch:" + g.slugify(a.DisplayName)
		name := base
		for n := int64(2); used[name]; n++ {
			name = base + "-" + strconv.FormatInt(n, 10)
		}
		used[name] = true
		g.names[a.ID] = name
	}
}

func (g *generator) pairTransfers() {
	g.pairs = make(map[string]string)
	type transferBucket struct {
		date  string
		cents int64
	}
	groups := make(map[transferBucket][]int)
	for i := range g.txs {
		if !strings.EqualFold(g.txs[i].CategoryGroupType, "transfer") {
			continue
		}
		c := cents(g.txs[i].Amount)
		if c < 0 {
			c = -c
		}
		key := transferBucket{date: g.txs[i].Date.Format("2006-01-02"), cents: c}
		groups[key] = append(groups[key], i)
	}
	keys := make([]transferBucket, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].date != keys[j].date {
			return keys[i].date < keys[j].date
		}
		return keys[i].cents < keys[j].cents
	})
	for _, k := range keys {
		idx := groups[k]
		for a := range idx {
			if _, done := g.pairs[g.txs[idx[a]].ID]; done {
				continue
			}
			for b := a + 1; b < len(idx); b++ {
				if _, done := g.pairs[g.txs[idx[b]].ID]; done {
					continue
				}
				left, right := &g.txs[idx[a]], &g.txs[idx[b]]
				if left.AccountID != right.AccountID && cents(left.Amount)+cents(right.Amount) == 0 {
					g.pairs[left.ID] = right.ID
					g.pairs[right.ID] = left.ID
					break
				}
			}
		}
	}
}
