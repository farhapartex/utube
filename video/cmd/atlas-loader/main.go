// Command atlas-loader prints the DDL of one database's GORM models so Atlas can diff it against
// that database's migrations: atlas-loader -db write|read.
package main

import (
	"flag"
	"fmt"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"

	"github.com/farhapartex/utube/video/internal/domain"
	"github.com/farhapartex/utube/video/internal/readmodel"
)

var models = map[string]func() []any{
	"write": domain.Models,
	"read":  readmodel.Models,
}

func main() {
	db := flag.String("db", "", "database to load: write or read")
	flag.Parse()

	load, ok := models[*db]
	if !ok {
		fmt.Fprintln(os.Stderr, "usage: atlas-loader -db write|read")
		os.Exit(2)
	}

	stmts, err := gormschema.New("postgres").Load(load()...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load gorm schema: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(stmts)
}
