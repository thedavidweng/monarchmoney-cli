package monarch

import (
	"encoding/binary"
	"io"
	"strconv"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

type csvWriter interface {
	Write(record []string) error
	Flush()
	Error() error
}

var newCSVWriter = func(w io.Writer) csvWriter {
	return newFastCSVWriter(w)
}

type fastCSVWriter struct {
	writer io.Writer
	buf    []byte
	err    error
}

func newFastCSVWriter(w io.Writer) *fastCSVWriter {
	return &fastCSVWriter{writer: w, buf: make([]byte, 0, 8192)}
}

func (w *fastCSVWriter) Write(record []string) error {
	if w.err != nil {
		return w.err
	}
	for i, field := range record {
		if i > 0 {
			w.buf = append(w.buf, ',')
		}
		w.buf = appendCSVField(w.buf, field)
	}
	w.buf = append(w.buf, '\n')
	if len(w.buf) >= 4096 {
		return w.flushBuffer()
	}
	return nil
}

func (w *fastCSVWriter) Flush() {
	_ = w.flushBuffer()
}

func (w *fastCSVWriter) Error() error {
	return w.err
}

func (w *fastCSVWriter) flushBuffer() error {
	if w.err != nil {
		return w.err
	}
	out := w.buf
	for len(out) > 0 {
		n, err := w.writer.Write(out)
		out = out[n:]
		if err != nil {
			w.err = err
			return w.err
		}
		if n == 0 {
			w.err = io.ErrShortWrite
			return w.err
		}
	}
	w.buf = w.buf[:0]
	return nil
}

const (
	byteOnes           uint64 = 0x0101010101010101
	byteHighBits       uint64 = 0x8080808080808080
	newlineMask               = byteOnes * '\n'
	carriageReturnMask        = byteOnes * '\r'
	quoteMask                 = byteOnes * '"'
	commaMask                 = byteOnes * ','
)

func hasZeroByte(v uint64) bool {
	return (v-byteOnes)&^v&byteHighBits != 0
}

var csvQuoteBytes = [256]bool{'\n': true, '\r': true, '"': true, ',': true}

func appendCSVField(dst []byte, field string) []byte {
	if field == "" {
		return dst
	}
	if !csvFieldNeedsQuotes(field) {
		return append(dst, field...)
	}
	return appendQuotedCSVField(dst, field)
}

func csvFieldNeedsQuotes(field string) bool {
	if field == `\.` {
		return true
	}
	data := unsafe.Slice(unsafe.StringData(field), len(field))
	i := 0
	for ; i+8 <= len(data); i += 8 {
		chunk := binary.LittleEndian.Uint64(data[i : i+8])
		if hasZeroByte(chunk^newlineMask) || hasZeroByte(chunk^carriageReturnMask) || hasZeroByte(chunk^quoteMask) || hasZeroByte(chunk^commaMask) {
			return true
		}
	}
	for ; i < len(data); i++ {
		if csvQuoteBytes[data[i]] {
			return true
		}
	}
	if field[0] < utf8.RuneSelf {
		return field[0] == ' ' || field[0] == '\t' || field[0] == '\v' || field[0] == '\f'
	}
	r, _ := utf8.DecodeRuneInString(field)
	return unicode.IsSpace(r)
}

func appendQuotedCSVField(dst []byte, field string) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(field); i++ {
		if field[i] == '"' {
			dst = append(dst, field[start:i]...)
			dst = append(dst, '"', '"')
			start = i + 1
		}
	}
	dst = append(dst, field[start:]...)
	return append(dst, '"')
}

func bytesString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(unsafe.SliceData(b), len(b))
}

func ExportTransactionsCSV(txs []Transaction, w io.Writer) error {
	writer := newCSVWriter(w)

	header := []string{
		"Date", "ID", "AccountID", "Merchant", "PlaidName", "ProviderDescription",
		"Category", "CategoryGroup", "CategoryGroupType", "Amount", "Notes", "Tags",
		"Goal", "Pending", "HideFromReports", "IsRecurring", "ReviewStatus", "NeedsReview", "Splits",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	var row [19]string
	var tagsBuf []byte
	var splitsBuf []byte
	var floatBuf [32]byte
	for i := range txs {
		t := &txs[i]
		row[0] = t.Date
		row[1] = t.ID
		row[2] = t.AccountID
		row[3] = t.Merchant
		row[4] = t.PlaidName
		row[5] = t.DataProviderDescription
		row[6] = t.Category
		row[7] = t.CategoryGroup.Name
		row[8] = t.CategoryGroup.Type
		row[9] = bytesString(strconv.AppendFloat(floatBuf[:0], t.Amount, 'f', 2, 64))
		row[10] = t.Notes
		if len(t.Tags) == 0 {
			row[11] = ""
		} else {
			tagsBuf = tagsBuf[:0]
			for j, tag := range t.Tags {
				if j > 0 {
					tagsBuf = append(tagsBuf, "; "...)
				}
				tagsBuf = append(tagsBuf, tag.Name...)
			}
			row[11] = bytesString(tagsBuf)
		}
		row[12] = t.Goal.Name
		row[13] = formatBool(t.Pending)
		row[14] = formatBool(t.HideFromReports)
		row[15] = formatBool(t.IsRecurring)
		row[16] = t.ReviewStatus
		row[17] = formatBool(t.NeedsReview)
		if len(t.Splits) == 0 {
			row[18] = ""
		} else {
			splitsBuf = splitsBuf[:0]
			for j, sp := range t.Splits {
				if j > 0 {
					splitsBuf = append(splitsBuf, " ;; "...)
				}
				splitsBuf = append(splitsBuf, sp.Merchant...)
				splitsBuf = append(splitsBuf, '|')
				splitsBuf = append(splitsBuf, sp.Category...)
				splitsBuf = append(splitsBuf, '|')
				splitsBuf = strconv.AppendFloat(splitsBuf, sp.Amount, 'f', 2, 64)
				splitsBuf = append(splitsBuf, '|')
				splitsBuf = append(splitsBuf, sp.Notes...)
			}
			row[18] = bytesString(splitsBuf)
		}
		if err := writer.Write(row[:]); err != nil {
			return err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}

	return nil
}

func formatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
