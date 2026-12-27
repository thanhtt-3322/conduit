// Package migrations nhúng các file SQL vào binary, để server và test
// không phụ thuộc thư mục làm việc.
package migrations

import "embed"

// FS chứa mọi file *.sql theo định dạng của golang-migrate.
//
//go:embed *.sql
var FS embed.FS
