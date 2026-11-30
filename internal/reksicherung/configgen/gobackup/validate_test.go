package gobackup

import (
	"strings"
	"testing"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/input"
)

func TestValidateForProviderRejectsResticprofileOnlyDatabaseFields(t *testing.T) {
	cases := map[string]func(*input.Database){
		"bak":      func(db *input.Database) { db.Format = "bak" },
		"BAK case": func(db *input.Database) { db.Format = " BAK " },
		"compress": func(db *input.Database) { db.Compress = true },
		"dump_dir": func(db *input.Database) { db.DumpDir = `C:\dumps` },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			db := input.Database{
				Name: "main", Type: "mssql", Host: "db", Database: "app",
				UsernameRef: "openbao://secret/reksicherung/db#user",
				PasswordRef: "openbao://secret/reksicherung/db#pass",
			}
			mutate(&db)
			err := ValidateForProvider(input.Input{Databases: []input.Database{db}})
			if err == nil || !strings.HasPrefix(err.Error(), "gobackup:") {
				t.Fatalf("ValidateForProvider() err = %v", err)
			}
		})
	}
}

func TestValidateForProviderAcceptsBacpacFormat(t *testing.T) {
	db := input.Database{Name: "main", Type: "mssql", Format: "bacpac"}
	if err := ValidateForProvider(input.Input{Databases: []input.Database{db}}); err != nil {
		t.Fatalf("ValidateForProvider() = %v", err)
	}
}
