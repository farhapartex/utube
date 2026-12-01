package readmodel

// Models is the registry of tables in the read database; schema tooling reads tables from here.
func Models() []any {
	return []any{
		&Channel{},
		&Video{},
	}
}
