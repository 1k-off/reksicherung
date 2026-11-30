package gobackup

import (
	"errors"
	"fmt"
	"strings"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/input"
	"github.com/1k-off/reksicherung/internal/reksicherung/secrets"
)

// ValidateForProvider enforces GoBackup-specific storage mapping rules.
func ValidateForProvider(in input.Input) error {
	for i, db := range in.Databases {
		if strings.EqualFold(strings.TrimSpace(db.Format), "bak") {
			return fmt.Errorf("gobackup: databases[%d].format bak is not supported", i)
		}
		if db.Compress {
			return fmt.Errorf("gobackup: databases[%d].compress is not supported", i)
		}
		if strings.TrimSpace(db.DumpDir) != "" {
			return fmt.Errorf("gobackup: databases[%d].dump_dir is not supported", i)
		}
		if strings.TrimSpace(db.UsernameRef) == "" {
			return fmt.Errorf("gobackup: databases[%d].username_ref is required", i)
		}
		if _, err := secrets.ParseReference(db.UsernameRef); err != nil {
			return fmt.Errorf("gobackup: databases[%d].username_ref must be a secret reference", i)
		}
		if strings.TrimSpace(db.PasswordRef) == "" {
			return fmt.Errorf("gobackup: databases[%d].password_ref is required", i)
		}
		if _, err := secrets.ParseReference(db.PasswordRef); err != nil {
			return fmt.Errorf("gobackup: databases[%d].password_ref must be a secret reference", i)
		}
	}
	if strings.EqualFold(in.Storage.Type, "azure") {
		if in.Storage.AccountKeyRef != "" || in.Storage.AccountSASRef != "" {
			return errors.New("gobackup: azure account_key_ref/account_sas_ref are not supported; use tenant/client/secret refs")
		}
		if in.Storage.TenantIDRef == "" || in.Storage.ClientIDRef == "" || in.Storage.ClientSecretRef == "" {
			return errors.New("gobackup: azure requires tenant_id_ref, client_id_ref, and client_secret_ref")
		}
	}
	return nil
}
