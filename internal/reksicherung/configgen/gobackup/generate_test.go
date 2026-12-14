package gobackup

import (
	"bytes"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/input"
	"gopkg.in/yaml.v3"
)

const (
	dbUserRef     = "openbao://secret/reksicherung/test-db#username"
	dbPasswordRef = "openbao://secret/reksicherung/test-db#password"
	s3AccessRef   = "openbao://secret/reksicherung/object-store#access-key"
	s3SecretRef   = "openbao://secret/reksicherung/object-store#secret-key"
	healthRef     = "openbao://secret/reksicherung/healthchecks#url"
)

func TestGenerateSimpleDefaultsS3AndMSSQLMapping(t *testing.T) {
	in, err := input.Decode(strings.NewReader(`provider: gobackup
source_id: simple-project
project:
  name: my-app
storage:
  type: minio
  bucket: backups-general
  endpoint: https://objects.example.test
  region: fsn1
  path_prefix: my-app
  access_key_id_ref: ` + s3AccessRef + `
  secret_access_key_ref: ` + s3SecretRef + `
schedules:
  cron: "0 5 * * *"
  healthcheck_url_ref: ` + healthRef + `
databases:
  - name: main
    type: MSSQL
    host: sqlserver
    port: 1433
    database: appdb
    username_ref: ` + dbUserRef + `
    password_ref: ` + dbPasswordRef + `
    ignore_schema_check: true
`))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	doc := decodeOutput(t, result.YAML)
	web := mapAt(t, doc, "web")
	if web["host"] != "127.0.0.1" || integerAt(t, web, "port") != 2703 {
		t.Fatalf("web defaults = %#v", web)
	}
	models := mapAt(t, doc, "models")
	model := mapAt(t, models, "my_app_default")
	if got := mapAt(t, model, "schedule")["cron"]; got != "0 5 * * *" {
		t.Errorf("schedule.cron = %#v", got)
	}
	storage := mapAt(t, mapAt(t, model, "storages"), "primary")
	assertEqual(t, storage, "type", "minio")
	assertEqual(t, storage, "bucket", "backups-general")
	assertEqual(t, storage, "region", "fsn1")
	assertEqual(t, storage, "endpoint", "https://objects.example.test")
	assertEqual(t, storage, "path", "my-app")
	assertEqual(t, storage, "keep", 14)
	assertEqual(t, storage, "access_key_id", "$REKSICHERUNG_STORAGE_ACCESS_KEY_ID")
	assertEqual(t, storage, "secret_access_key", "$REKSICHERUNG_STORAGE_SECRET_ACCESS_KEY")

	db := mapAt(t, mapAt(t, model, "databases"), "main")
	assertEqual(t, db, "type", "mssql")
	assertEqual(t, db, "port", 1433)
	assertEqual(t, db, "trust_server_certificate", false)
	assertEqual(t, db, "args", "/p:VerifyExtraction=false")
	assertEqual(t, db, "username", "$REKSICHERUNG_DATABASES_MAIN_USERNAME")
	assertEqual(t, db, "password", "$REKSICHERUNG_DATABASES_MAIN_PASSWORD")

	notifier := mapAt(t, mapAt(t, model, "notifiers"), "default")
	assertEqual(t, notifier, "type", "healthchecks")
	assertEqual(t, notifier, "url", "$REKSICHERUNG_SCHEDULES_HEALTHCHECK_URL")
	assertEqual(t, notifier, "on_success", true)
	assertEqual(t, notifier, "on_failure", true)
	assertBindings(t, result.Bindings, map[string]string{
		"REKSICHERUNG_DATABASES_MAIN_PASSWORD":   dbPasswordRef,
		"REKSICHERUNG_DATABASES_MAIN_USERNAME":   dbUserRef,
		"REKSICHERUNG_SCHEDULES_HEALTHCHECK_URL": healthRef,
		"REKSICHERUNG_STORAGE_ACCESS_KEY_ID":     s3AccessRef,
		"REKSICHERUNG_STORAGE_SECRET_ACCESS_KEY": s3SecretRef,
	})
}

func TestGenerateEmitsBeforeAfterScripts(t *testing.T) {
	in, err := input.Decode(strings.NewReader(`provider: gobackup
source_id: simple-project
project: {name: hooked}
storage: {type: s3, bucket: backups}
schedules: {cron: "0 5 * * *", healthcheck_url_ref: ` + healthRef + `}
archive: {includes: ["/var/lib/app"]}
hooks:
  run_before:
    - "echo before-1"
    - "echo before-2"
  run_after: "echo after"
`))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	model := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "models"), "hooked_default")
	assertEqual(t, model, "before_script", "echo before-1\necho before-2")
	assertEqual(t, model, "after_script", "echo after")
}

func TestGenerateMySQLDefaultsPort(t *testing.T) {
	for _, test := range []struct {
		name     string
		portLine string
		wantPort int
	}{
		{name: "omitted port", wantPort: 3306},
		{name: "explicit port", portLine: "    port: 3307\n", wantPort: 3307},
	} {
		t.Run(test.name, func(t *testing.T) {
			in, err := input.Decode(strings.NewReader(`provider: gobackup
source_id: simple-project
project:
  name: demo-mysql
storage:
  type: s3
  bucket: backups
schedules:
  cron: "0 5 * * *"
  healthcheck_url_ref: ` + healthRef + `
databases:
  - name: main
    type: mysql
    host: mysql.example.test
` + test.portLine + `    database: AppDB
    username_ref: ` + dbUserRef + `
    password_ref: ` + dbPasswordRef + `
`))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			result, err := Generate(in)
			if err != nil {
				t.Fatalf("Generate() error = %v", err)
			}
			model := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "models"), "demo_mysql_default")
			db := mapAt(t, mapAt(t, model, "databases"), "main")
			assertEqual(t, db, "type", "mysql")
			assertEqual(t, db, "port", test.wantPort)
		})
	}
}

func TestGenerateMySQLExample(t *testing.T) {
	data, err := os.ReadFile("../../../../examples/configgen/gobackup-mysql-s3.yaml")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	in, err := input.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	model := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "models"), "demo_mysql_default")
	db := mapAt(t, mapAt(t, model, "databases"), "main")
	assertEqual(t, db, "type", "mysql")
	assertEqual(t, db, "port", 3306)
	if _, ok := db["trust_server_certificate"]; ok {
		t.Errorf("mysql database must not set trust_server_certificate: %#v", db)
	}
	if _, ok := db["trustServerCertificate"]; ok {
		t.Errorf("mysql database must not set trustServerCertificate: %#v", db)
	}
}

func TestMSSQLCertificateTrustRequiresExplicitOptIn(t *testing.T) {
	for _, test := range []struct {
		name          string
		trustField    string
		wantTrustFlag bool
	}{
		{name: "secure default", wantTrustFlag: false},
		{name: "explicit trust opt in", trustField: "    trust_server_certificate: true\n", wantTrustFlag: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			inputYAML := `provider: gobackup
source_id: simple-project
project:
  name: mssql-project
storage:
  type: s3
  bucket: backups
schedules:
  cron: "0 5 * * *"
  healthcheck_url_ref: ` + healthRef + `
databases:
  - name: main
    type: mssql
    host: sql.example.test
    database: app
    username_ref: ` + dbUserRef + `
    password_ref: ` + dbPasswordRef + `
` + test.trustField
			in, err := input.Decode(strings.NewReader(inputYAML))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			result, err := Generate(in)
			if err != nil {
				t.Fatalf("Generate() error = %v", err)
			}
			model := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "models"), "mssql_project_default")
			database := mapAt(t, mapAt(t, model, "databases"), "main")
			assertEqual(t, database, "trust_server_certificate", test.wantTrustFlag)
			if _, ok := database["trustServerCertificate"]; ok {
				t.Errorf("must emit snake_case trust_server_certificate for GoBackup v3, got camelCase: %#v", database)
			}
		})
	}
}

func TestGenerateEnhancedArchiveEncryptionAndNotifiers(t *testing.T) {
	in := input.Input{
		Provider: input.ProviderGoBackup,
		SourceID: "test-source",
		Project: input.Project{Name: "service-name"},
		Mode:    input.ModeEnhanced,
		Storage: input.Storage{
			Type:       "s3",
			Bucket:     "backup-bucket",
			PathPrefix: "project",
		},
		Schedules: input.Schedules{
			Daily:   &input.Schedule{Cron: "0 1 * * *", HealthcheckURLRef: healthRef},
			Weekly:  &input.Schedule{Cron: "0 2 * * 0", HealthcheckURLRef: healthRef},
			Monthly: &input.Schedule{Cron: "0 3 1 * *", HealthcheckURLRef: healthRef},
		},
		Archive: &input.Archive{
			Includes: []string{"/var/lib/app", "/etc/app.yml"},
			Excludes: []string{"/var/lib/app/tmp"},
		},
		Encryption: input.Encryption{Enabled: true, PasswordRef: "openbao://secret/reksicherung/encryption#password"},
		Notifiers:  input.Notifiers{OnSuccess: boolPointer(false)},
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	doc := decodeOutput(t, result.YAML)
	models := mapAt(t, doc, "models")
	for tier, wantKeep := range map[string]int{"daily": 7, "weekly": 4, "monthly": 12} {
		model := mapAt(t, models, "service_name_"+tier)
		storageName := "s3_" + tier
		storage := mapAt(t, mapAt(t, model, "storages"), storageName)
		assertEqual(t, model, "default_storage", storageName)
		assertEqual(t, storage, "path", "project/"+tier)
		assertEqual(t, storage, "keep", wantKeep)
		archive := mapAt(t, model, "archive")
		assertEqual(t, archive, "includes", []any{"/var/lib/app", "/etc/app.yml"})
		assertEqual(t, archive, "excludes", []any{"/var/lib/app/tmp"})
		assertEqual(t, mapAt(t, model, "compress_with"), "type", "tgz")
		encrypt := mapAt(t, model, "encrypt_with")
		assertEqual(t, encrypt, "type", "openssl")
		assertEqual(t, encrypt, "password", "$REKSICHERUNG_ENCRYPTION_PASSWORD")
		assertEqual(t, encrypt, "salt", true)
		assertEqual(t, encrypt, "base64", false)
		notify := mapAt(t, mapAt(t, model, "notifiers"), tier)
		assertEqual(t, notify, "url", "$REKSICHERUNG_SCHEDULES_"+strings.ToUpper(tier)+"_HEALTHCHECK_URL")
		assertEqual(t, notify, "on_success", false)
		assertEqual(t, notify, "on_failure", true)
	}
}

func TestGenerateSFTPAndCredentialBindings(t *testing.T) {
	in := input.Input{
		Provider: input.ProviderGoBackup,
		SourceID: "test-source",
		Project: input.Project{Name: "sftp-project"},
		Storage: input.Storage{
			Type:        "sftp",
			Host:        "backup.example.test",
			Port:        2222,
			PathPrefix:  "archives",
			UsernameRef: "openbao://secret/reksicherung/sftp#username",
			PasswordRef: "openbao://secret/reksicherung/sftp#password",
		},
		Schedules: input.Schedules{Cron: "0 0 * * *", HealthcheckURLRef: healthRef},
		Archive:   &input.Archive{Includes: []string{"/var/lib/app"}, CompressType: "tgz"},
	}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	model := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "models"), "sftp_project_default")
	storage := mapAt(t, mapAt(t, model, "storages"), "primary")
	assertEqual(t, storage, "type", "sftp")
	assertEqual(t, storage, "host", "backup.example.test")
	assertEqual(t, storage, "port", 2222)
	assertEqual(t, storage, "username", "$REKSICHERUNG_STORAGE_USERNAME")
	assertEqual(t, storage, "password", "$REKSICHERUNG_STORAGE_PASSWORD")
	assertBindings(t, result.Bindings, map[string]string{
		"REKSICHERUNG_SCHEDULES_HEALTHCHECK_URL": healthRef,
		"REKSICHERUNG_STORAGE_USERNAME":          "openbao://secret/reksicherung/sftp#username",
		"REKSICHERUNG_STORAGE_PASSWORD":          "openbao://secret/reksicherung/sftp#password",
	})
}

func TestGenerateAzureServicePrincipal(t *testing.T) {
	in := input.Input{
		Provider: input.ProviderGoBackup,
		SourceID: "test-source",
		Project: input.Project{Name: "azure-app"},
		Storage: input.Storage{
			Type:            "azure",
			Account:         "mystorageacct",
			Container:       "backups",
			PathPrefix:      "azure-app",
			TenantIDRef:     "openbao://secret/reksicherung/azure#tenant",
			ClientIDRef:     "openbao://secret/reksicherung/azure#client",
			ClientSecretRef: "openbao://secret/reksicherung/azure#secret",
		},
		Schedules: input.Schedules{Cron: "0 5 * * *", HealthcheckURLRef: healthRef},
		Archive:   &input.Archive{Includes: []string{"/var/lib/app"}},
	}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	storage := mapAt(t, mapAt(t, mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "models"), "azure_app_default"), "storages"), "primary")
	assertEqual(t, storage, "type", "azure")
	assertEqual(t, storage, "account", "mystorageacct")
	assertEqual(t, storage, "container", "backups")
	assertEqual(t, storage, "tenant_id", "$REKSICHERUNG_STORAGE_TENANT_ID")
	assertEqual(t, storage, "client_id", "$REKSICHERUNG_STORAGE_CLIENT_ID")
	assertEqual(t, storage, "client_secret", "$REKSICHERUNG_STORAGE_CLIENT_SECRET")
	if _, ok := storage["sas"]; ok {
		t.Fatal("unexpected sas with service principal auth")
	}
	assertBindings(t, result.Bindings, map[string]string{
		"REKSICHERUNG_SCHEDULES_HEALTHCHECK_URL": healthRef,
		"REKSICHERUNG_STORAGE_TENANT_ID":         "openbao://secret/reksicherung/azure#tenant",
		"REKSICHERUNG_STORAGE_CLIENT_ID":         "openbao://secret/reksicherung/azure#client",
		"REKSICHERUNG_STORAGE_CLIENT_SECRET":     "openbao://secret/reksicherung/azure#secret",
	})
}

func TestGenerateAzureAccountSAS(t *testing.T) {
	in := input.Input{
		Provider: input.ProviderGoBackup,
		SourceID: "test-source",
		Project: input.Project{Name: "azure-app"},
		Storage: input.Storage{
			Type:          "azure",
			Account:       "mystorageacct",
			Container:     "backups",
			PathPrefix:    "azure-app",
			AccountSASRef: "openbao://secret/reksicherung/azure#sas",
		},
		Schedules: input.Schedules{Cron: "0 5 * * *", HealthcheckURLRef: healthRef},
		Archive:   &input.Archive{Includes: []string{"/var/lib/app"}},
	}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	storage := mapAt(t, mapAt(t, mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "models"), "azure_app_default"), "storages"), "primary")
	assertEqual(t, storage, "type", "azure")
	assertEqual(t, storage, "account", "mystorageacct")
	assertEqual(t, storage, "container", "backups")
	assertEqual(t, storage, "path", "azure-app")
	assertEqual(t, storage, "sas", "$REKSICHERUNG_STORAGE_ACCOUNT_SAS")
	if _, ok := storage["tenant_id"]; ok {
		t.Fatal("unexpected tenant_id with SAS auth")
	}
	assertBindings(t, result.Bindings, map[string]string{
		"REKSICHERUNG_SCHEDULES_HEALTHCHECK_URL": healthRef,
		"REKSICHERUNG_STORAGE_ACCOUNT_SAS":       "openbao://secret/reksicherung/azure#sas",
	})
}

func TestGenerateRejectsAzureAccountKey(t *testing.T) {
	in := input.Input{
		Provider: input.ProviderGoBackup,
		SourceID: "test-source",
		Project: input.Project{Name: "azure-app"},
		Storage: input.Storage{
			Type:          "azure",
			Account:       "mystorageacct",
			Container:     "backups",
			AccountKeyRef: "openbao://secret/reksicherung/azure#key",
		},
		Schedules: input.Schedules{Cron: "0 5 * * *", HealthcheckURLRef: healthRef},
		Archive:   &input.Archive{Includes: []string{"/var/lib/app"}},
	}
	if _, err := Generate(in); err == nil {
		t.Fatal("Generate() accepted azure account key")
	}
}

func TestGenerateIsDeterministicAndYAMLParses(t *testing.T) {
	in := simpleInput()
	first, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	second, err := Generate(in)
	if err != nil {
		t.Fatalf("second Generate() error = %v", err)
	}
	if !bytes.Equal(first.YAML, second.YAML) {
		t.Fatal("Generate() returned different YAML for identical input")
	}
	if !reflect.DeepEqual(first.Bindings, second.Bindings) {
		t.Fatal("Generate() returned different bindings for identical input")
	}
	_ = decodeOutput(t, first.YAML)
}

func TestGenerateDoesNotLeakSentinelFromRejectedDecode(t *testing.T) {
	const sentinel = "DO_NOT_LEAK_THIS_SECRET"
	inputYAML := `provider: gobackup
source_id: simple-project
project:
  name: secure-project
storage:
  type: s3
  bucket: backups
  secret_access_key: ` + sentinel + `
schedules:
  cron: "0 5 * * *"
  healthcheck_url_ref: ` + healthRef + `
archive:
  includes: [/var/lib/app]
`
	var logOutput bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&logOutput)
	defer log.SetOutput(originalOutput)

	_, decodeErr := input.Decode(strings.NewReader(inputYAML))
	validResult, generateErr := Generate(simpleInput())
	if decodeErr == nil || generateErr != nil {
		t.Fatalf("Decode() err = %v; Generate() err = %v", decodeErr, generateErr)
	}
	combined := decodeErr.Error() + string(validResult.YAML) + logOutput.String()
	for _, binding := range validResult.Bindings {
		combined += binding.EnvironmentVariable + binding.SecretReference
	}
	if strings.Contains(combined, sentinel) {
		t.Fatal("plaintext credential sentinel was disclosed by error, YAML, binding, or log output")
	}
}

func simpleInput() input.Input {
	return input.Input{
		Provider: input.ProviderGoBackup,
		SourceID: "simple-project",
		Project: input.Project{Name: "simple-project"},
		Storage: input.Storage{Type: "s3", Bucket: "backups"},
		Schedules: input.Schedules{
			Cron:              "0 5 * * *",
			HealthcheckURLRef: healthRef,
		},
		Archive: &input.Archive{Includes: []string{"/var/lib/app"}},
	}
}

func decodeOutput(t *testing.T, output []byte) map[string]any {
	t.Helper()
	var document map[string]any
	if err := yaml.Unmarshal(output, &document); err != nil {
		t.Fatalf("generated YAML did not parse: %v\n%s", err, output)
	}
	return document
}

func mapAt(t *testing.T, parent map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := parent[key]
	if !ok {
		t.Fatalf("missing key %q in %#v", key, parent)
	}
	result, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%q has type %T, want map[string]any", key, value)
	}
	return result
}

func integerAt(t *testing.T, parent map[string]any, key string) int {
	t.Helper()
	value, ok := parent[key].(int)
	if !ok {
		t.Fatalf("%q has type %T, want int", key, parent[key])
	}
	return value
}

func assertEqual(t *testing.T, object map[string]any, key string, want any) {
	t.Helper()
	got, ok := object[key]
	if !ok {
		t.Fatalf("missing key %q in %#v", key, object)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %#v, want %#v", key, got, want)
	}
}

func assertBindings(t *testing.T, got []input.Binding, want map[string]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d bindings, want %d: %#v", len(got), len(want), got)
	}
	for _, binding := range got {
		if want[binding.EnvironmentVariable] != binding.SecretReference {
			t.Errorf("binding %s = %q, want %q", binding.EnvironmentVariable, binding.SecretReference, want[binding.EnvironmentVariable])
		}
	}
}

func boolPointer(value bool) *bool {
	return &value
}

