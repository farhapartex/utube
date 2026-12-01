package postgres

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONValue and ScanJSON let a Go type be stored in a JSONB column. The type implements
// driver.Valuer and sql.Scanner by calling them, e.g.:
//
//	func (m Metadata) Value() (driver.Value, error) { return postgres.JSONValue(m) }
//	func (m *Metadata) Scan(src any) error         { return postgres.ScanJSON(src, m) }
func JSONValue(v any) (driver.Value, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("postgres: encode jsonb: %w", err)
	}
	return b, nil
}

func ScanJSON(src, dst any) error {
	var data []byte
	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	case nil:
		return nil
	default:
		return fmt.Errorf("postgres: cannot scan %T into jsonb", src)
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("postgres: decode jsonb: %w", err)
	}
	return nil
}
