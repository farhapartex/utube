// Command atlas-loader prints the DDL described by the GORM models so Atlas can diff it against the migrations.
package main

import (
	"fmt"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"

	"github.com/farhapartex/utube/core/internal/domain"
)

func main() {
	stmts, err := gormschema.New("postgres").Load(domain.Models()...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load gorm schema: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(stmts)
}
