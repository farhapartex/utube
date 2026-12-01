package domain

// Models is the registry of tables in the write database; schema tooling reads tables from here.
func Models() []any {
	return []any{
		&Channel{},
		&Video{},
		&ProcessedVideo{},
	}
}
