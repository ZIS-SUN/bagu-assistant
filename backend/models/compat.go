package models

import (
	"bagu-assistant/backend/config"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ForUpdate applies SELECT FOR UPDATE locking on MySQL; no-op on SQLite
// (SQLite uses database-level locking via its single-writer model).
func ForUpdate() clause.Expression {
	if config.IsSQLite() {
		return clause.Expr{}
	}
	return clause.Locking{Strength: "UPDATE"}
}

// CoalesceZero returns IFNULL(expr, 0) which works on both MySQL and SQLite.
func CoalesceZero(expr string) string {
	return "IFNULL(" + expr + ", 0)"
}

// DaysDiffFromNow returns a SQL expression for days between now and a column.
// MySQL: DATEDIFF(NOW(), DATE(col))
// SQLite: CAST((julianday('now','localtime') - julianday(col)) AS INTEGER)
func DaysDiffFromNow(col string) string {
	if config.IsSQLite() {
		return "CAST((julianday('now','localtime') - julianday(" + col + ")) AS INTEGER)"
	}
	return "DATEDIFF(NOW(), DATE(" + col + "))"
}

// NowExpr returns the SQL expression for the current timestamp.
func NowExpr() string {
	if config.IsSQLite() {
		return "datetime('now','localtime')"
	}
	return "NOW()"
}

// DateSubDays returns a SQL expression for "now minus N days".
func DateSubDays(days int) clause.Expr {
	if config.IsSQLite() {
		modifier := fmt.Sprintf("-%d day", days)
		return gorm.Expr("datetime('now','localtime',?)", modifier)
	}
	return gorm.Expr("DATE_SUB(NOW(), INTERVAL ? DAY)", days)
}
