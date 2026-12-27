package mysql

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"strings"
)

//go:embed schema.sql
var schemaSQL string

// multiStatements=true가 켜져 있으면 공격자가 세미콜론(;)을 붙여 DROP TABLE이나 관리자 계정 생성 같은 임의의 추가 쿼리를 실행할 수 있으므로 그냥 ; 단위로 잘라서 실행
func InitSchema(ctx context.Context, db *sql.DB) error {
	queries := strings.SplitSeq(schemaSQL, ";")
	for query := range queries {
		q := strings.TrimSpace(query)
		if q == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("failed to execute schema query: %w", err)
		}
	}
	return nil
}
