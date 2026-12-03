// Package store gives the two databases distinct types, so the compiler rejects passing one where the
// other is expected.
package store

import "gorm.io/gorm"

// WriteDB is the source of truth: channels and every video state. API requests write here.
type WriteDB struct{ *gorm.DB }

// ReadDB is the published catalog. Only the projector writes here; API requests only read.
type ReadDB struct{ *gorm.DB }
