package domain

// Models is the single registry of persisted models; schema tooling reads tables from here.
func Models() []any {
	return []any{
		&User{},
		&AuthSession{},
	}
}
