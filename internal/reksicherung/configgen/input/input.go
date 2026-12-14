// Package input defines the shared backup-as-code YAML contract (I-CONFIGGEN)
// used by config generators such as gobackup and resticprofile.
package input

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode"

	"github.com/1k-off/reksicherung/internal/reksicherung/secrets"
	"gopkg.in/yaml.v3"
)

// openbaoRefPattern finds embedded openbao://…#key refs in hook command strings.
var openbaoRefPattern = regexp.MustCompile(`openbao://[^\s'",]+`)

type Mode string

// Provider is the target backup engine format for configgen output.
type Provider string

const (
	ModeSimple   Mode = "simple"
	ModeEnhanced Mode = "enhanced"

	ProviderGoBackup      Provider = "gobackup"
	ProviderResticprofile Provider = "resticprofile"

	maxSourceIDLen = 63

	// Large Windows restic hosts (onsite/msp) expand bak dumps into many
	// PowerShell steps; 32 was too low for migrated util/configgen configs.
	maxHookCommands   = 128
	maxHookCommandLen = 4096
)

// Input is the supported backup-as-code input schema. Credential values are
// represented only by secret references; plaintext credential fields are not
// part of this schema and Decode rejects them.
//
// Provider and SourceID are required machine-readable fields (not comments).
type Input struct {
	Provider   Provider   `yaml:"provider"`
	SourceID   string     `yaml:"source_id"`
	Project    Project    `yaml:"project"`
	Mode       Mode       `yaml:"mode,omitempty"`
	Storage    Storage    `yaml:"storage"`
	Schedules  Schedules  `yaml:"schedules"`
	Databases  []Database `yaml:"databases,omitempty"`
	Archive    *Archive   `yaml:"archive,omitempty"`
	Hooks      Hooks      `yaml:"hooks,omitempty"`
	Encryption Encryption `yaml:"encryption,omitempty"`
	Notifiers  Notifiers  `yaml:"notifiers,omitempty"`
	Web        Web        `yaml:"web,omitempty"`
}

// Hooks holds optional host-side pre/post commands. Credential material must
// come from runtime env / *_ref bindings — not from plaintext fields in YAML.
type Hooks struct {
	RunBefore StringList `yaml:"run_before,omitempty"`
	RunAfter  StringList `yaml:"run_after,omitempty"`
}

// StringList accepts a YAML string or a sequence of strings.
type StringList []string

// UnmarshalYAML decodes a scalar or sequence into StringList.
func (s *StringList) UnmarshalYAML(value *yaml.Node) error {
	if value == nil {
		*s = nil
		return nil
	}
	switch value.Kind {
	case yaml.ScalarNode:
		var one string
		if err := value.Decode(&one); err != nil {
			return err
		}
		*s = []string{one}
		return nil
	case yaml.SequenceNode:
		var many []string
		if err := value.Decode(&many); err != nil {
			return err
		}
		*s = many
		return nil
	default:
		return errors.New("hooks commands must be a string or list of strings")
	}
}

type Project struct {
	Name    string `yaml:"name"`
	Service string `yaml:"service,omitempty"`
}

type Storage struct {
	Type               string `yaml:"type"`
	Bucket             string `yaml:"bucket,omitempty"`
	Region             string `yaml:"region,omitempty"`
	Endpoint           string `yaml:"endpoint,omitempty"`
	PathPrefix         string `yaml:"path_prefix,omitempty"`
	AccessKeyIDRef     string `yaml:"access_key_id_ref,omitempty"`
	SecretAccessKeyRef string `yaml:"secret_access_key_ref,omitempty"`
	Host               string `yaml:"host,omitempty"`
	Port               int    `yaml:"port,omitempty"`
	UsernameRef        string `yaml:"username_ref,omitempty"`
	PasswordRef        string `yaml:"password_ref,omitempty"`

	// Azure Blob fields (storage.type: azure).
	Account         string `yaml:"account,omitempty"`
	Container       string `yaml:"container,omitempty"`
	EndpointSuffix  string `yaml:"endpoint_suffix,omitempty"`
	AccountKeyRef   string `yaml:"account_key_ref,omitempty"`
	AccountSASRef   string `yaml:"account_sas_ref,omitempty"`
	TenantIDRef     string `yaml:"tenant_id_ref,omitempty"`
	ClientIDRef     string `yaml:"client_id_ref,omitempty"`
	ClientSecretRef string `yaml:"client_secret_ref,omitempty"`
}

type Schedule struct {
	Cron              string `yaml:"cron"`
	Keep              int    `yaml:"keep,omitempty"`
	HealthcheckURLRef string `yaml:"healthcheck_url_ref"`
	PathSuffix        string `yaml:"path_suffix,omitempty"`
	StorageName       string `yaml:"storage_name,omitempty"`
}

type Schedules struct {
	Cron              string    `yaml:"cron,omitempty"`
	Keep              int       `yaml:"keep,omitempty"`
	HealthcheckURLRef string    `yaml:"healthcheck_url_ref,omitempty"`
	Daily             *Schedule `yaml:"daily,omitempty"`
	Weekly            *Schedule `yaml:"weekly,omitempty"`
	Monthly           *Schedule `yaml:"monthly,omitempty"`
}

type Database struct {
	Name                   string `yaml:"name"`
	Type                   string `yaml:"type"`
	Host                   string `yaml:"host"`
	Port                   int    `yaml:"port,omitempty"`
	Database               string `yaml:"database"`
	UsernameRef            string `yaml:"username_ref,omitempty"`
	PasswordRef            string `yaml:"password_ref,omitempty"`
	TrustServerCertificate *bool  `yaml:"trust_server_certificate,omitempty"`
	IgnoreSchemaCheck      bool   `yaml:"ignore_schema_check,omitempty"`
	Format                 string `yaml:"format,omitempty"`
	Compress               bool   `yaml:"compress,omitempty"`
	DumpDir                string `yaml:"dump_dir,omitempty"`
}

type Archive struct {
	Includes     []string `yaml:"includes"`
	Excludes     []string `yaml:"excludes,omitempty"`
	CompressType string   `yaml:"compress_type,omitempty"`
}

type Encryption struct {
	Enabled     bool   `yaml:"enabled,omitempty"`
	PasswordRef string `yaml:"password_ref,omitempty"`
	Salt        *bool  `yaml:"salt,omitempty"`
	Base64      *bool  `yaml:"base64,omitempty"`
}

type Notifiers struct {
	OnSuccess *bool `yaml:"on_success,omitempty"`
	OnFailure *bool `yaml:"on_failure,omitempty"`
}

type Web struct {
	Host string `yaml:"host,omitempty"`
	Port int    `yaml:"port,omitempty"`
}

// Decode reads exactly one YAML document and rejects fields outside Input.
func Decode(r io.Reader) (Input, error) {
	if r == nil {
		return Input{}, errors.New("decode config: reader is nil")
	}
	decoder := yaml.NewDecoder(r)
	decoder.KnownFields(true)

	var input Input
	if err := decoder.Decode(&input); err != nil {
		if errors.Is(err, io.EOF) {
			return Input{}, errors.New("decode config: document is empty")
		}
		return Input{}, fmt.Errorf("decode config: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return Input{}, errors.New("decode config: multiple YAML documents are not supported")
	} else if !errors.Is(err, io.EOF) {
		return Input{}, fmt.Errorf("decode config: %w", err)
	}
	return input, nil
}

// Validate checks required fields, safe names and paths, and every supplied
// secret reference. Defaults are applied only while generating output.
func (in Input) Validate() error {
	if err := validateProvider(in.Provider); err != nil {
		return err
	}
	if err := validateSourceID(in.SourceID); err != nil {
		return err
	}
	if !validProjectName(in.Project.Name) {
		return errors.New("project.name is required and must be a safe name")
	}
	if in.Project.Service != "" && !validProjectName(in.Project.Service) {
		return errors.New("project.service must be a safe name")
	}

	mode := in.Mode
	if mode == "" {
		mode = ModeSimple
	}
	if mode != ModeSimple && mode != ModeEnhanced {
		return errors.New("mode must be simple or enhanced")
	}
	if err := validateStorage(in.Storage); err != nil {
		return err
	}
	if len(in.Databases) == 0 && in.Archive == nil {
		return errors.New("at least one of databases or archive must be configured")
	}

	switch mode {
	case ModeSimple:
		if strings.TrimSpace(in.Schedules.Cron) == "" {
			return errors.New("schedules.cron is required in simple mode")
		}
		if in.Schedules.Keep < 0 {
			return errors.New("schedules.keep cannot be negative")
		}
		if err := validateReference(in.Schedules.HealthcheckURLRef, "schedules.healthcheck_url_ref", true); err != nil {
			return err
		}
		if in.Schedules.Daily != nil || in.Schedules.Weekly != nil || in.Schedules.Monthly != nil {
			return errors.New("enhanced schedule tiers are only supported in enhanced mode")
		}
	case ModeEnhanced:
		if in.Schedules.Cron != "" || in.Schedules.Keep != 0 || in.Schedules.HealthcheckURLRef != "" {
			return errors.New("simple schedule fields are only supported in simple mode")
		}
		for _, tier := range []struct {
			name     string
			schedule *Schedule
		}{
			{name: "daily", schedule: in.Schedules.Daily},
			{name: "weekly", schedule: in.Schedules.Weekly},
			{name: "monthly", schedule: in.Schedules.Monthly},
		} {
			if tier.schedule == nil {
				return fmt.Errorf("schedules.%s is required in enhanced mode", tier.name)
			}
			if strings.TrimSpace(tier.schedule.Cron) == "" {
				return fmt.Errorf("schedules.%s.cron is required", tier.name)
			}
			if tier.schedule.Keep < 0 {
				return fmt.Errorf("schedules.%s.keep cannot be negative", tier.name)
			}
			if err := validateReference(tier.schedule.HealthcheckURLRef, "schedules."+tier.name+".healthcheck_url_ref", true); err != nil {
				return err
			}
			if tier.schedule.StorageName != "" && !validKeyName(tier.schedule.StorageName) {
				return fmt.Errorf("schedules.%s.storage_name must be a safe name", tier.name)
			}
			if tier.schedule.PathSuffix != "" && !validRelativePath(tier.schedule.PathSuffix) {
				return fmt.Errorf("schedules.%s.path_suffix must be a safe relative path", tier.name)
			}
		}
	}

	if err := validateDatabases(in.Databases); err != nil {
		return err
	}
	if err := validateHooks(in.Hooks); err != nil {
		return err
	}
	if in.Archive != nil {
		if len(in.Archive.Includes) == 0 {
			return errors.New("archive.includes must contain at least one absolute path")
		}
		paths := append(append([]string(nil), in.Archive.Includes...), in.Archive.Excludes...)
		for _, p := range paths {
			if !validArchivePath(p) {
				return errors.New("archive paths must be absolute (POSIX or Windows drive-letter) and cannot contain traversal segments")
			}
		}
		if in.Archive.CompressType != "" && !validKeyName(in.Archive.CompressType) {
			return errors.New("archive.compress_type must be a safe type name")
		}
	}
	if in.Encryption.Enabled {
		if err := validateReference(in.Encryption.PasswordRef, "encryption.password_ref", true); err != nil {
			return err
		}
	} else if in.Encryption.PasswordRef != "" {
		return errors.New("encryption.password_ref requires encryption.enabled")
	}
	if in.Web.Host != "" && !validNetworkHost(in.Web.Host) {
		return errors.New("web.host must be a safe host or bind address")
	}
	if in.Web.Port < 0 || in.Web.Port > 65535 {
		return errors.New("web.port must be between 1 and 65535 when set")
	}
	if err := validateSourceIDRefs(in); err != nil {
		return err
	}
	return nil
}

func validateProvider(provider Provider) error {
	switch Provider(strings.ToLower(strings.TrimSpace(string(provider)))) {
	case ProviderGoBackup, ProviderResticprofile:
		return nil
	case "":
		return errors.New("provider is required (gobackup or resticprofile)")
	default:
		return errors.New("provider must be gobackup or resticprofile")
	}
}

// validSourceID reports whether id matches ^[a-z0-9]+(-[a-z0-9]+)*$ and
// length 1..63 (Azure container-compatible flat label).
func validSourceID(id string) bool {
	if id == "" || len(id) > maxSourceIDLen {
		return false
	}
	parts := strings.Split(id, "-")
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, r := range part {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
				continue
			}
			return false
		}
	}
	return true
}

func validateSourceID(id string) error {
	if !validSourceID(id) {
		return errors.New("source_id is required and must match [a-z0-9]+(-[a-z0-9]+)* (max 63)")
	}
	return nil
}

// validateSourceIDRefs fail-closes when any openbao:// path contains a
// sources/<id> segment that differs from input.source_id.
func validateSourceIDRefs(in Input) error {
	for _, ref := range collectSecretReferences(in) {
		parsed, err := secrets.ParseReference(ref)
		if err != nil {
			continue
		}
		if id, ok := sourcesPathID(parsed.Path); ok && id != in.SourceID {
			return fmt.Errorf("secret reference sources/%s does not match source_id %q", id, in.SourceID)
		}
	}
	return nil
}

func sourcesPathID(path string) (string, bool) {
	segments := strings.Split(path, "/")
	for i := 0; i+1 < len(segments); i++ {
		if segments[i] == "sources" && segments[i+1] != "" {
			return segments[i+1], true
		}
	}
	return "", false
}

func collectSecretReferences(in Input) []string {
	var refs []string
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		if strings.HasPrefix(value, "openbao://") {
			refs = append(refs, value)
		}
	}
	s := in.Storage
	add(s.AccessKeyIDRef)
	add(s.SecretAccessKeyRef)
	add(s.UsernameRef)
	add(s.PasswordRef)
	add(s.AccountKeyRef)
	add(s.AccountSASRef)
	add(s.TenantIDRef)
	add(s.ClientIDRef)
	add(s.ClientSecretRef)
	add(in.Schedules.HealthcheckURLRef)
	for _, tier := range []*Schedule{in.Schedules.Daily, in.Schedules.Weekly, in.Schedules.Monthly} {
		if tier != nil {
			add(tier.HealthcheckURLRef)
		}
	}
	for _, db := range in.Databases {
		add(db.UsernameRef)
		add(db.PasswordRef)
	}
	add(in.Encryption.PasswordRef)
	for _, cmd := range append(append([]string(nil), in.Hooks.RunBefore...), in.Hooks.RunAfter...) {
		for _, match := range openbaoRefPattern.FindAllString(cmd, -1) {
			add(match)
		}
	}
	return refs
}

func validateStorage(s Storage) error {
	switch strings.ToLower(s.Type) {
	case "s3", "minio":
		if !validBucket(s.Bucket) {
			return errors.New("storage.bucket is required and must be safe for s3/minio")
		}
		if s.Host != "" || s.Port != 0 || s.UsernameRef != "" || s.PasswordRef != "" {
			return errors.New("sftp fields are not valid for s3/minio storage")
		}
		if hasAzureStorageFields(s) {
			return errors.New("azure fields are not valid for s3/minio storage")
		}
		if s.Endpoint != "" {
			u, err := url.Parse(s.Endpoint)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") ||
				u.Host == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
				return errors.New("storage.endpoint must be an http(s) URL without userinfo, query, or fragment")
			}
		}
	case "sftp":
		if !validNetworkHost(s.Host) {
			return errors.New("storage.host is required for sftp")
		}
		if s.UsernameRef == "" {
			return errors.New("storage.username_ref is required for sftp")
		}
		if s.Bucket != "" || s.Region != "" || s.Endpoint != "" || s.AccessKeyIDRef != "" || s.SecretAccessKeyRef != "" {
			return errors.New("s3 fields are not valid for sftp storage")
		}
		if hasAzureStorageFields(s) {
			return errors.New("azure fields are not valid for sftp storage")
		}
	case "azure":
		if !validAzureAccount(s.Account) {
			return errors.New("storage.account is required and must be a safe azure account name")
		}
		if !validAzureContainer(s.Container) {
			return errors.New("storage.container is required and must be a safe azure container name")
		}
		if s.Bucket != "" || s.Region != "" || s.Endpoint != "" || s.AccessKeyIDRef != "" || s.SecretAccessKeyRef != "" ||
			s.Host != "" || s.Port != 0 || s.UsernameRef != "" || s.PasswordRef != "" {
			return errors.New("s3/sftp fields are not valid for azure storage")
		}
		if s.EndpointSuffix != "" && !validAzureEndpointSuffix(s.EndpointSuffix) {
			return errors.New("storage.endpoint_suffix must be a safe azure endpoint suffix")
		}
		hasKey := s.AccountKeyRef != ""
		hasSAS := s.AccountSASRef != ""
		hasSP := s.TenantIDRef != "" || s.ClientIDRef != "" || s.ClientSecretRef != ""
		completeSP := s.TenantIDRef != "" && s.ClientIDRef != "" && s.ClientSecretRef != ""
		modes := 0
		if hasKey {
			modes++
		}
		if hasSAS {
			modes++
		}
		if hasSP {
			modes++
		}
		switch {
		case modes > 1:
			return errors.New("storage azure credentials must be exactly one of account_key_ref, account_sas_ref, or tenant/client/secret refs")
		case hasKey:
		case hasSAS:
		case completeSP:
		case hasSP:
			return errors.New("storage azure service principal refs are incomplete")
		default:
			return errors.New("storage azure requires account_key_ref, account_sas_ref, or tenant/client/secret refs")
		}
	default:
		return errors.New("storage.type must be s3, minio, sftp, or azure")
	}
	if s.Port < 0 || s.Port > 65535 {
		return errors.New("storage.port must be between 1 and 65535 when set")
	}
	if s.PathPrefix != "" && !validRelativePath(s.PathPrefix) {
		return errors.New("storage.path_prefix must be a safe relative path")
	}
	for _, ref := range []struct {
		value string
		field string
	}{
		{s.AccessKeyIDRef, "storage.access_key_id_ref"},
		{s.SecretAccessKeyRef, "storage.secret_access_key_ref"},
		{s.UsernameRef, "storage.username_ref"},
		{s.PasswordRef, "storage.password_ref"},
		{s.AccountKeyRef, "storage.account_key_ref"},
		{s.AccountSASRef, "storage.account_sas_ref"},
		{s.TenantIDRef, "storage.tenant_id_ref"},
		{s.ClientIDRef, "storage.client_id_ref"},
		{s.ClientSecretRef, "storage.client_secret_ref"},
	} {
		if err := validateReference(ref.value, ref.field, false); err != nil {
			return err
		}
	}
	return nil
}

func hasAzureStorageFields(s Storage) bool {
	return s.Account != "" || s.Container != "" || s.EndpointSuffix != "" ||
		s.AccountKeyRef != "" || s.AccountSASRef != "" ||
		s.TenantIDRef != "" || s.ClientIDRef != "" || s.ClientSecretRef != ""
}

func validAzureAccount(value string) bool {
	if len(value) < 3 || len(value) > 24 {
		return false
	}
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			continue
		}
		return false
	}
	return true
}

func validAzureContainer(value string) bool {
	if len(value) < 3 || len(value) > 63 || strings.Contains(value, "..") {
		return false
	}
	if value[0] == '-' || value[len(value)-1] == '-' {
		return false
	}
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func validAzureEndpointSuffix(value string) bool {
	if value == "" || len(value) > 253 || strings.Contains(value, "..") || strings.ContainsAny(value, `/:\ `) {
		return false
	}
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func validateDatabases(databases []Database) error {
	seen := make(map[string]struct{}, len(databases))
	outputNames := make(map[string]struct{}, len(databases))
	for i, db := range databases {
		if !validKeyName(db.Name) {
			return fmt.Errorf("databases[%d].name must be a safe name", i)
		}
		if _, ok := seen[db.Name]; ok {
			return fmt.Errorf("databases[%d].name is duplicated", i)
		}
		seen[db.Name] = struct{}{}
		generatedName := StableName(db.Name)
		if _, ok := outputNames[generatedName]; ok {
			return fmt.Errorf("databases[%d].name collides with another generated name", i)
		}
		outputNames[generatedName] = struct{}{}
		switch strings.ToLower(db.Type) {
		case "mssql":
			if !validMSSQLHost(db.Host) {
				return fmt.Errorf("databases[%d].host is required", i)
			}
		case "postgresql", "mysql":
			if !validNetworkHost(db.Host) {
				return fmt.Errorf("databases[%d].host is required", i)
			}
		default:
			return fmt.Errorf("databases[%d].type must be mssql, postgresql, or mysql", i)
		}
		if strings.TrimSpace(db.Database) == "" || !safeText(db.Database) {
			return fmt.Errorf("databases[%d].database is required", i)
		}
		if db.Port < 0 || db.Port > 65535 {
			return fmt.Errorf("databases[%d].port must be between 1 and 65535 when set", i)
		}
		format := strings.ToLower(strings.TrimSpace(db.Format))
		switch format {
		case "", "bacpac", "bak":
		default:
			return fmt.Errorf("databases[%d].format must be bacpac or bak", i)
		}
		if format == "" {
			format = "bacpac"
		}
		// bak (Windows auth): credentials optional. bacpac / other: required.
		credsRequired := format != "bak"
		if err := validateDatabaseUsername(db.UsernameRef, fmt.Sprintf("databases[%d].username_ref", i), credsRequired); err != nil {
			return err
		}
		if err := validateReference(db.PasswordRef, fmt.Sprintf("databases[%d].password_ref", i), credsRequired); err != nil {
			return err
		}
		if db.Compress && format != "bak" {
			return fmt.Errorf("databases[%d].compress requires format bak", i)
		}
		if dir := strings.TrimSpace(db.DumpDir); dir != "" {
			if !looksAbsoluteDumpDir(dir) {
				return fmt.Errorf("databases[%d].dump_dir must be an absolute path", i)
			}
		}
	}
	return nil
}

func looksAbsoluteDumpDir(value string) bool {
	normalized := strings.ReplaceAll(strings.TrimSpace(value), `\`, `/`)
	if isWindowsDrivePath(normalized) {
		return true
	}
	return strings.HasPrefix(normalized, "/")
}

func validateReference(value, field string, required bool) error {
	if value == "" {
		if required {
			return fmt.Errorf("%s is required", field)
		}
		return nil
	}
	if _, err := secrets.ParseReference(value); err != nil {
		return fmt.Errorf("%s must be a valid secret reference", field)
	}
	return nil
}

// validateDatabaseUsername accepts a secret reference or a literal SQL login
// (legacy restic hook parity: SourceUser was often plaintext; only the password
// is a secret). Empty is allowed when required is false (mssql format bak).
// GoBackup still requires a secret ref via ValidateForProvider.
func validateDatabaseUsername(value, field string, required bool) error {
	if strings.TrimSpace(value) == "" {
		if required {
			return fmt.Errorf("%s is required", field)
		}
		return nil
	}
	if _, err := secrets.ParseReference(value); err == nil {
		return nil
	}
	if !safeText(value) || len(value) > 128 {
		return fmt.Errorf("%s must be a secret reference or a literal SQL login", field)
	}
	// Reject values that look like failed/partial secret refs (scheme present but invalid).
	lower := strings.ToLower(strings.TrimSpace(value))
	if strings.Contains(lower, "://") {
		return fmt.Errorf("%s must be a valid secret reference or a literal SQL login", field)
	}
	return nil
}

func validProjectName(value string) bool {
	if len(value) == 0 || len(value) > 64 || !safeText(value) {
		return false
	}
	hasLetterOrDigit := false
	for _, r := range value {
		if isASCIIAlphaNumeric(r) {
			hasLetterOrDigit = true
			continue
		}
		if !strings.ContainsRune(" -_.", r) {
			return false
		}
	}
	return hasLetterOrDigit
}

func validKeyName(value string) bool {
	if len(value) == 0 || len(value) > 64 {
		return false
	}
	hasLetterOrDigit := false
	for _, r := range value {
		if isASCIIAlphaNumeric(r) {
			hasLetterOrDigit = true
			continue
		}
		if !strings.ContainsRune("-_.", r) {
			return false
		}
	}
	return hasLetterOrDigit
}

func isASCIIAlphaNumeric(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

func validBucket(value string) bool {
	if len(value) < 3 || len(value) > 63 || strings.Contains(value, "..") {
		return false
	}
	if !isASCIILowerAlphaNumeric(rune(value[0])) || !isASCIILowerAlphaNumeric(rune(value[len(value)-1])) {
		return false
	}
	for i, r := range value {
		if isASCIILowerAlphaNumeric(r) || r == '.' || r == '-' {
			if i > 0 && ((r == '.' && value[i-1] == '-') || (r == '-' && value[i-1] == '.')) {
				return false
			}
			continue
		}
		return false
	}
	return true
}

func validRelativePath(value string) bool {
	if !safeText(value) || strings.Contains(value, `\`) {
		return false
	}
	trimmed := strings.Trim(value, "/")
	if trimmed == "" {
		return true
	}
	for _, segment := range strings.Split(trimmed, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func validNetworkHost(value string) bool {
	if value == "" || len(value) > 253 || strings.Contains(value, "..") {
		return false
	}
	for _, r := range value {
		if isASCIIAlphaNumeric(r) || strings.ContainsRune(".-_:%[]", r) {
			continue
		}
		return false
	}
	return true
}

// validMSSQLHost accepts a network host, or a single named-instance form
// (HOST\INSTANCE or .\INSTANCE). Backslash is otherwise rejected.
func validMSSQLHost(value string) bool {
	if !strings.Contains(value, `\`) {
		return validNetworkHost(value)
	}
	if value == "" || len(value) > 253 || strings.Contains(value, "..") {
		return false
	}
	if strings.HasPrefix(value, `\`) || strings.HasSuffix(value, `\`) {
		return false
	}
	if strings.Count(value, `\`) != 1 {
		return false
	}
	for _, r := range value {
		if isASCIIAlphaNumeric(r) || strings.ContainsRune(`.-_:%[]\`, r) {
			continue
		}
		return false
	}
	return true
}

func isASCIILowerAlphaNumeric(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
}

func validateHooks(h Hooks) error {
	if err := validateHookList(h.RunBefore, "hooks.run_before"); err != nil {
		return err
	}
	return validateHookList(h.RunAfter, "hooks.run_after")
}

func validateHookList(commands StringList, field string) error {
	if len(commands) > maxHookCommands {
		return fmt.Errorf("%s cannot contain more than %d commands", field, maxHookCommands)
	}
	for _, command := range commands {
		if strings.TrimSpace(command) == "" {
			return fmt.Errorf("%s commands must be non-empty", field)
		}
		if len(command) > maxHookCommandLen {
			return fmt.Errorf("%s command exceeds %d characters", field, maxHookCommandLen)
		}
		if !safeText(command) {
			return fmt.Errorf("%s commands cannot contain control characters", field)
		}
	}
	return nil
}

func validArchivePath(value string) bool {
	if value == "" || !safeText(value) {
		return false
	}
	normalized := strings.ReplaceAll(value, `\`, `/`)
	var rest string
	switch {
	case isWindowsDrivePath(normalized):
		// Reject mixed separators that are not drive-letter Windows paths.
		rest = normalized[2:]
	case path.IsAbs(normalized) && !strings.Contains(value, `\`):
		rest = normalized
	default:
		return false
	}
	for _, segment := range strings.Split(rest, "/") {
		if segment == ".." {
			return false
		}
	}
	return true
}

func isWindowsDrivePath(normalized string) bool {
	if len(normalized) < 3 {
		return false
	}
	drive := normalized[0]
	if !((drive >= 'A' && drive <= 'Z') || (drive >= 'a' && drive <= 'z')) {
		return false
	}
	return normalized[1] == ':' && normalized[2] == '/'
}

func safeText(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// StableName normalizes a human label into a lowercase underscore token for
// generated keys and environment-variable path segments.
func StableName(value string) string {
	var b strings.Builder
	underscore := false
	for _, r := range strings.ToLower(value) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			underscore = false
			continue
		}
		if !underscore && b.Len() > 0 {
			b.WriteByte('_')
			underscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}

// JoinStoragePath joins optional prefix and suffix path segments without
// introducing empty or duplicated slashes.
func JoinStoragePath(prefix, suffix string) string {
	prefix = strings.Trim(prefix, "/")
	suffix = strings.Trim(suffix, "/")
	switch {
	case prefix == "":
		return suffix
	case suffix == "":
		return prefix
	default:
		return prefix + "/" + suffix
	}
}
