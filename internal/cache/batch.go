package cache

import (
	"database/sql"
	"strings"
)

// execBatchInsert executes insertSQL in multi-row chunks of at most chunkRows
// rows, consuming args as a flat cols-per-row slice.
func execBatchInsert(tx *sql.Tx, insertSQL string, cols, chunkRows int, args []any) error {
	if len(args) == 0 {
		return nil
	}
	rows := len(args) / cols
	rowSQL := "(?" + strings.Repeat(",?", cols-1) + ")"
	stmts := make(map[int]*sql.Stmt)
	defer func() {
		for _, st := range stmts {
			_ = st.Close()
		}
	}()
	for start := 0; start < rows; start += chunkRows {
		n := min(chunkRows, rows-start)
		stmt, ok := stmts[n]
		if !ok {
			var sb strings.Builder
			sb.WriteString(insertSQL)
			sb.WriteString(" VALUES ")
			for i := range n {
				if i > 0 {
					sb.WriteByte(',')
				}
				sb.WriteString(rowSQL)
			}
			var err error
			stmt, err = tx.Prepare(sb.String())
			if err != nil {
				return err
			}
			stmts[n] = stmt
		}
		if _, err := stmt.Exec(args[start*cols : (start+n)*cols]...); err != nil {
			return err
		}
	}
	return nil
}

func execBatchDeleteByID(tx *sql.Tx, deleteSQL string, ids []string, chunk int, scratch []any) error {
	if len(ids) == 0 {
		return nil
	}
	if cap(scratch) < min(chunk, len(ids)) {
		scratch = make([]any, min(chunk, len(ids)))
	}
	for start := 0; start < len(ids); start += chunk {
		batch := ids[start:min(start+chunk, len(ids))]
		args := scratch[:len(batch)]
		for i, id := range batch {
			args[i] = id
		}
		if _, err := tx.Exec(deleteSQL+" IN (?"+strings.Repeat(",?", len(batch)-1)+")", args...); err != nil {
			return err
		}
	}
	return nil
}
