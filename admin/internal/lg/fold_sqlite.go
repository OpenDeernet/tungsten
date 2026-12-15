package lg

import (
	"database/sql/driver"
	"fmt"
	"strings"

	"modernc.org/sqlite" // direct: Laravel for Go uses this SQLite driver today
)

// admin_fold lowercases text with Unicode default case mapping so SQLite
// LIKE can ignore case beyond ASCII. Register before any connection opens
// (package init). Not Turkish locale rules: I→i, not I→ı.
//
// modernc.org/sqlite is required here so we can register the function. It is
// a direct module dependency on the assumption that Laravel for Go keeps
// this driver; if the beta switches, update this file.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("admin_fold", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		if args[0] == nil {
			return nil, nil
		}
		switch v := args[0].(type) {
		case string:
			return strings.ToLower(v), nil
		case []byte:
			return strings.ToLower(string(v)), nil
		default:
			return strings.ToLower(fmt.Sprint(v)), nil
		}
	})
}
