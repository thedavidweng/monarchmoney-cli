package hledger

import (
	"io"
	"strings"
	"sync"
	"time"

	"github.com/thedavidweng/monarchmoney-cli/internal/cache"
)

const journalBufferSize = 64 * 1024

type journalBuffer struct {
	w   io.Writer
	buf []byte
	err error
}

var journalBufferPool = sync.Pool{
	New: func() any {
		return &journalBuffer{buf: make([]byte, 0, journalBufferSize)}
	},
}

func newJournalBuffer(w io.Writer) *journalBuffer {
	b, ok := journalBufferPool.Get().(*journalBuffer)
	if !ok {
		b = &journalBuffer{buf: make([]byte, 0, journalBufferSize)}
	}
	b.w = w
	b.err = nil
	b.buf = b.buf[:0]
	return b
}

func (b *journalBuffer) appendString(s string) {
	if b.err == nil && len(b.buf)+len(s) <= cap(b.buf) {
		b.buf = append(b.buf, s...)
		return
	}
	b.appendStringSlow(s)
}

func (b *journalBuffer) appendStringSlow(s string) {
	if b.err != nil {
		return
	}
	if len(s) > cap(b.buf) {
		b.flush()
		b.writeDirect([]byte(s))
		return
	}
	if len(b.buf)+len(s) > cap(b.buf) {
		b.flush()
		if b.err != nil {
			return
		}
	}
	b.buf = append(b.buf, s...)
}

func (b *journalBuffer) appendByte(c byte) {
	if b.err == nil && len(b.buf) < cap(b.buf) {
		b.buf = append(b.buf, c)
		return
	}
	b.appendByteSlow(c)
}

func (b *journalBuffer) appendByteSlow(c byte) {
	if b.err != nil {
		return
	}
	if len(b.buf) == cap(b.buf) {
		b.flush()
		if b.err != nil {
			return
		}
	}
	b.buf = append(b.buf, c)
}

func (b *journalBuffer) appendDate(t time.Time) {
	if b.err == nil && len(b.buf)+10 <= cap(b.buf) {
		b.buf = t.AppendFormat(b.buf, "2006-01-02")
		return
	}
	b.appendDateSlow(t)
}

func (b *journalBuffer) appendDateSlow(t time.Time) {
	if b.err != nil {
		return
	}
	if len(b.buf)+10 > cap(b.buf) {
		b.flush()
		if b.err != nil {
			return
		}
	}
	b.buf = t.AppendFormat(b.buf, "2006-01-02")
}

func (b *journalBuffer) appendDollars(c int64) {
	if b.err == nil && len(b.buf)+24 <= cap(b.buf) {
		b.buf = appendDollars(b.buf, c)
		return
	}
	b.appendDollarsSlow(c)
}

func (b *journalBuffer) appendDollarsSlow(c int64) {
	if b.err != nil {
		return
	}
	if len(b.buf)+24 > cap(b.buf) {
		b.flush()
		if b.err != nil {
			return
		}
	}
	b.buf = appendDollars(b.buf, c)
}

func (b *journalBuffer) appendFloat(value float64, precision int) {
	if b.err == nil && len(b.buf)+32 <= cap(b.buf) {
		b.buf = appendFloatTrim(b.buf, value, precision)
		return
	}
	b.appendFloatSlow(value, precision)
}

func (b *journalBuffer) appendFloatSlow(value float64, precision int) {
	if b.err != nil {
		return
	}
	if len(b.buf)+32 > cap(b.buf) {
		b.flush()
		if b.err != nil {
			return
		}
	}
	b.buf = appendFloatTrim(b.buf, value, precision)
}

func (b *journalBuffer) flush() {
	if b.err != nil || len(b.buf) == 0 {
		return
	}
	b.writeDirect(b.buf)
	b.buf = b.buf[:0]
}

func (b *journalBuffer) writeDirect(p []byte) {
	for len(p) > 0 && b.err == nil {
		n, err := b.w.Write(p)
		if err != nil {
			b.err = err
			return
		}
		if n <= 0 || n > len(p) {
			b.err = io.ErrShortWrite
			return
		}
		p = p[n:]
	}
}

func (b *journalBuffer) finish() error {
	b.flush()
	err := b.err
	b.w = nil
	b.err = nil
	b.buf = b.buf[:0]
	journalBufferPool.Put(b)
	return err
}

func (g *generator) write(b *journalBuffer) {
	b.appendString(header)
	b.appendByte('\n')
	if len(g.accounts) == 0 && len(g.txs) == 0 && len(g.holdings) == 0 {
		return
	}

	g.writeCommodities(b)
	g.writeAccounts(b)
	g.writePrices(b)
	g.writeTransactions(b)
	g.writeOpenings(b)
	g.writeTrueUps(b)
	g.writeClosings(b)
}

func (g *generator) writeCommodities(b *journalBuffer) {
	b.appendString("commodity ")
	b.appendString(baseCommodity)
	b.appendByte('\n')
	for _, ticker := range g.commodities {
		b.appendString("commodity ")
		b.appendString(ticker)
		b.appendByte('\n')
	}
	b.appendByte('\n')
}

func (g *generator) writeAccounts(b *journalBuffer) {
	for _, id := range g.order {
		acc := g.byID[id]
		b.appendString("account ")
		b.appendString(g.names[id])
		b.appendString("\n    ; monarch-id: ")
		b.appendString(id)
		b.appendByte('\n')
		if acc.AccountType != "" {
			b.appendString("    ; monarch-type: ")
			b.appendString(acc.AccountType)
			b.appendByte('\n')
		}
		wrote := false
		writeFlag := func(flag string) {
			if wrote {
				b.appendByte(',')
			}
			b.appendString(flag)
			wrote = true
		}
		if acc.IsClosed || acc.IsHidden || acc.IsManual {
			b.appendString("    ; monarch-flags: ")
			if acc.IsClosed {
				writeFlag("closed")
			}
			if acc.IsHidden {
				writeFlag("hidden")
			}
			if acc.IsManual {
				writeFlag("manual")
			}
			b.appendByte('\n')
		}
	}
	b.appendByte('\n')
}

func (g *generator) writePrices(b *journalBuffer) {
	if g.anchor.IsZero() {
		return
	}
	for _, ticker := range g.priceTickers {
		p := g.priceTotals[ticker]
		if p.quantity == 0 {
			continue
		}
		b.appendString("P ")
		b.appendDate(g.anchor)
		b.appendByte(' ')
		b.appendString(ticker)
		b.appendByte(' ')
		b.appendString(baseCommodity)
		b.appendFloat(p.value/p.quantity, 4)
		b.appendByte('\n')
	}
	if len(g.priceTickers) > 0 {
		b.appendByte('\n')
	}
}

func (g *generator) writeTransactions(b *journalBuffer) {
	for i := range g.txs {
		t := &g.txs[i]
		partnerID, paired := g.pairs[t.ID]
		if paired && t.ID > partnerID {
			continue
		}
		b.appendString(g.txText[i].date)
		b.appendByte(' ')
		b.appendString(g.txText[i].title)
		b.appendByte('\n')
		var partner *cache.Transaction
		if paired && t.ID <= partnerID {
			partner = &g.txs[g.txIndex[partnerID]]
		}
		g.writeMetadata(b, i)
		switch {
		case paired:
			g.postingDollars(b, g.names[t.AccountID], cents(t.Amount))
			g.postingDollars(b, g.names[partner.AccountID], cents(partner.Amount))
		case strings.EqualFold(t.CategoryGroupType, "transfer"):
			c := cents(t.Amount)
			g.postingDollars(b, g.names[t.AccountID], c)
			g.postingDollars(b, clearingAccount, -c)
		default:
			g.categoryPostings(b, i, t)
		}
		b.appendByte('\n')
	}
}

func (g *generator) writeMetadata(b *journalBuffer, txIndex int) {
	b.appendString(g.txText[txIndex].metadata)
}

func (g *generator) renderMetadata(b *journalBuffer, txIndex int, t, partner *cache.Transaction, partnerIndex int) {
	text := &g.txText[txIndex]
	b.appendString("    ; monarch-id: ")
	b.appendString(t.ID)
	b.appendByte('\n')
	if partnerID := g.pairs[t.ID]; partnerID != "" && t.ID < partnerID {
		b.appendString("    ; transfer-partner: ")
		b.appendString(partnerID)
		b.appendByte('\n')
	}
	if text.notes != "" {
		b.appendString("    ; note: ")
		b.appendString(text.notes)
		b.appendByte('\n')
	}
	head := text.title
	if text.plaidName != "" && !strings.EqualFold(text.plaidName, head) {
		b.appendString("    ; plaid-name: ")
		b.appendString(text.plaidName)
		b.appendByte('\n')
	}
	if text.providerDescription != "" && !strings.EqualFold(text.providerDescription, head) {
		b.appendString("    ; provider-description: ")
		b.appendString(text.providerDescription)
		b.appendByte('\n')
	}
	for _, name := range text.tags {
		b.appendString("    ; tag: ")
		b.appendString(name)
		b.appendByte('\n')
	}
	if t.GoalName != "" || t.GoalID != "" {
		b.appendString("    ; goal: ")
		b.appendString(text.goal)
		b.appendByte('\n')
	}
	if t.ReviewStatus != "" && !strings.EqualFold(t.ReviewStatus, "reviewed") {
		b.appendString("    ; review-status: ")
		b.appendString(oneline(t.ReviewStatus))
		b.appendByte('\n')
	}
	if t.HideFromReports {
		b.appendString("    ; hide-from-reports:\n")
	}
	if t.IsRecurring {
		b.appendString("    ; recurring:\n")
	}
	if partner == nil {
		return
	}

	partnerText := &g.txText[partnerIndex]
	headPartner := partnerText.title
	if partnerText.notes != "" && partnerText.notes != text.notes {
		b.appendString("    ; partner-note: ")
		b.appendString(partnerText.notes)
		b.appendByte('\n')
	}
	if partnerText.plaidName != "" && !strings.EqualFold(partnerText.plaidName, head) && !strings.EqualFold(partnerText.plaidName, headPartner) {
		b.appendString("    ; partner-plaid-name: ")
		b.appendString(partnerText.plaidName)
		b.appendByte('\n')
	}
	if partnerText.providerDescription != "" && !strings.EqualFold(partnerText.providerDescription, head) && !strings.EqualFold(partnerText.providerDescription, headPartner) {
		b.appendString("    ; partner-provider-description: ")
		b.appendString(partnerText.providerDescription)
		b.appendByte('\n')
	}
	for _, tag := range partner.Tags {
		if !hasTag(t.Tags, tag.Name) {
			b.appendString("    ; tag: ")
			b.appendString(tag.Name)
			b.appendByte('\n')
		}
	}
	if (partner.GoalName != "" || partner.GoalID != "") && partnerText.goal != text.goal {
		b.appendString("    ; partner-goal: ")
		b.appendString(partnerText.goal)
		b.appendByte('\n')
	}
}

func hasTag(tags []cache.Tag, name string) bool {
	for _, tag := range tags {
		if tag.Name == name {
			return true
		}
	}
	return false
}

func tagNames(tags, exclude []cache.Tag) []string {
	if len(tags) == 0 {
		return nil
	}
	var drop map[string]bool
	if len(exclude) > 0 {
		drop = make(map[string]bool, len(exclude))
		for _, tag := range exclude {
			drop[tag.Name] = true
		}
	}
	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		if !drop[tag.Name] {
			names = append(names, tag.Name)
		}
	}
	return names
}

func (g *generator) categoryPostings(b *journalBuffer, txIndex int, t *cache.Transaction) {
	groupType := t.CategoryGroupType
	if groupType == "" && t.Amount > 0 {
		groupType = "income"
	}
	sum := int64(0)
	text := &g.txText[txIndex]
	if len(t.Splits) > 0 {
		for i := range t.Splits {
			sp := &t.Splits[i]
			c := cents(sp.Amount)
			sum += c
			b.appendString("    ")
			b.appendString(g.categoryName(sp.Category, groupType))
			b.appendString("  ")
			b.appendDollars(-c)
			if detail := text.splitDetails[i]; detail != "" {
				b.appendString("  ; ")
				b.appendString(detail)
			}
			b.appendByte('\n')
		}
	} else {
		sum = cents(t.Amount)
		g.postingDollars(b, g.categoryName(t.Category, groupType), -sum)
	}
	g.postingDollars(b, g.names[t.AccountID], sum)
}

func (g *generator) writeOpenings(b *journalBuffer) {
	if g.anchor.IsZero() {
		return
	}
	for _, id := range g.investOrder {
		total := int64(0)
		hasPositions := false
		for _, h := range g.investMap[id] {
			switch {
			case isCashTicker(h.Ticker):
				total += cents(h.Value)
				hasPositions = true
			case h.Quantity != 0:
				total += cents(h.Basis)
				hasPositions = true
			}
		}
		if !hasPositions {
			continue
		}
		b.appendDate(g.anchor)
		b.appendString(" opening positions ")
		b.appendString(g.names[id])
		b.appendString("\n    ; monarch-id: ")
		b.appendString(id)
		b.appendByte('\n')
		for _, h := range g.investMap[id] {
			switch {
			case isCashTicker(h.Ticker):
				b.appendString("    ")
				b.appendString(g.names[id])
				b.appendString("  ")
				b.appendDollars(cents(h.Value))
			case h.Quantity != 0:
				b.appendString("    ")
				b.appendString(g.names[id])
				b.appendString("  ")
				b.appendFloat(h.Quantity, 6)
				b.appendByte(' ')
				b.appendString(h.Ticker)
				b.appendString(" @@ ")
				b.appendDollars(cents(h.Basis))
			default:
				continue
			}
			if h.Name != "" {
				b.appendString("  ; name: ")
				b.appendString(oneline(h.Name))
			}
			b.appendByte('\n')
		}
		g.postingDollars(b, openingAccount, -total)
		b.appendByte('\n')
	}
}

func (g *generator) writeTrueUps(b *journalBuffer) {
	if g.anchor.IsZero() {
		return
	}
	if len(g.gaps) == 0 {
		return
	}
	date := g.anchor
	if len(g.txs) > 0 {
		date = g.txs[0].Date.AddDate(0, 0, -1)
	}
	b.appendDate(date)
	b.appendString(" opening balances\n")
	for _, gap := range g.gaps {
		g.postingDollars(b, gap.Account, gap.Cents)
	}
	if g.gapTotal != 0 {
		g.postingDollars(b, openingAccount, -g.gapTotal)
	}
	b.appendByte('\n')
}

func (g *generator) writeClosings(b *journalBuffer) {
	if g.anchor.IsZero() || !g.hasClosingAssertions() {
		return
	}
	b.appendDate(g.anchor)
	b.appendString(" closing balances\n")
	for _, id := range g.order {
		a := g.byID[id]
		if strings.EqualFold(a.TypeGroup, "investment") {
			for _, h := range g.investMap[id] {
				if isCashTicker(h.Ticker) || h.Quantity == 0 {
					continue
				}
				b.appendString("    ")
				b.appendString(g.names[id])
				b.appendString("  0 ")
				b.appendString(h.Ticker)
				b.appendString(" = ")
				b.appendFloat(h.Quantity, 6)
				b.appendByte(' ')
				b.appendString(h.Ticker)
				b.appendByte('\n')
			}
			continue
		}
		b.appendString("    ")
		b.appendString(g.names[id])
		b.appendString("  ")
		b.appendDollars(0)
		b.appendString(" = ")
		b.appendDollars(cents(a.CurrentBalance))
		b.appendByte('\n')
	}
	b.appendByte('\n')
}

func (g *generator) hasClosingAssertions() bool {
	for _, id := range g.order {
		a := g.byID[id]
		if !strings.EqualFold(a.TypeGroup, "investment") {
			return true
		}
		for _, h := range g.investMap[id] {
			if !isCashTicker(h.Ticker) && h.Quantity != 0 {
				return true
			}
		}
	}
	return false
}

func (g *generator) postingDollars(b *journalBuffer, account string, c int64) {
	b.appendString("    ")
	b.appendString(account)
	b.appendString("  ")
	b.appendDollars(c)
	b.appendByte('\n')
}

func (g *generator) categoryName(category, groupType string) string {
	key := categoryKey{category: category, groupType: groupType}
	if name, ok := g.categoryCache[key]; ok {
		return name
	}
	root := g.slugify(category)
	if root == "unnamed" {
		root = "uncategorized"
	}
	name := "expenses:" + root
	if strings.EqualFold(groupType, "income") {
		name = "income:" + root
	}
	g.categoryCache[key] = name
	return name
}
