package analyzer

import (
	"fmt"
	"testing"

	"github.com/padamsandhu/traceglass/internal/otlp"
)

func TestNormalizeSQLAndFingerprints(t *testing.T) {
	q1 := "select id, sku from inventory_stock where warehouse_id = 42 and status = 'active' -- lookup"
	q2 := "SELECT id, sku FROM inventory_stock WHERE warehouse_id = 991 AND status = 'reserved' /* batch */"
	n1 := NormalizeSQL(q1)
	n2 := NormalizeSQL(q2)
	if n1 != n2 {
		t.Fatalf("expected identical normalized SQL:\n  %s\n  %s", n1, n2)
	}
	if n1 != "SELECT id, sku FROM inventory_stock WHERE warehouse_id = ? AND status = ?" {
		t.Fatalf("unexpected normalized SQL: %s", n1)
	}
	if FingerprintSQL(n1) != FingerprintSQL(n2) {
		t.Fatal("expected identical fingerprints")
	}

	inQ1 := "SELECT * FROM line_items WHERE order_id IN (101, 102, 103) AND sku = $1"
	inQ2 := "SELECT * FROM line_items WHERE order_id IN (999) AND sku = 'SKU-44'"
	if NormalizeSQL(inQ1) != NormalizeSQL(inQ2) {
		t.Fatalf("expected IN list collapse to match:\n  %s\n  %s", NormalizeSQL(inQ1), NormalizeSQL(inQ2))
	}

}

