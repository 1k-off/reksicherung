package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/1k-off/reksicherung/configgen"
	"github.com/1k-off/reksicherung/internal/reksicherung/secrets"
)

func runConfiggen(args []string, stdout, stderr io.Writer) error {
	return runConfiggenContext(context.Background(), args, stdout, stderr)
}

func runConfiggenContext(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("configgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	inPath := fs.String("in", "", "path to I-CONFIGGEN YAML")
	provider := fs.String("provider", "", "gobackup or resticprofile")
	outPath := fs.String("out", "", "base path; writes <name>.safe.yml and <name>.unsafe.yml")
	bindingsPath := fs.String("bindings", "", "optional path to write bindings JSON (safe placeholders)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*inPath) == "" || strings.TrimSpace(*provider) == "" || strings.TrimSpace(*outPath) == "" {
		fmt.Fprintln(stderr, "usage: reksicherung configgen -provider gobackup|resticprofile -in <input.yaml> -out <base.yml> [-bindings <bindings.json>]")
		return errors.New("configgen requires -provider, -in, and -out")
	}

	file, err := os.Open(*inPath)
	if err != nil {
		return fmt.Errorf("open configgen input: %w", err)
	}
	defer file.Close()

	result, err := configgen.Generate(configgen.Provider(*provider), file)
	if err != nil {
		return err
	}

	bao, err := openBaoProvider(true)
	if err != nil {
		return fmt.Errorf("configgen unsafe render requires OpenBao: %w", err)
	}
	resolver := configgen.ResolverFunc(func(ctx context.Context, reference string) ([]byte, error) {
		ref, err := secrets.ParseReference(reference)
		if err != nil {
			return nil, err
		}
		return bao.Resolve(ctx, ref)
	})
	unsafe, err := configgen.ResolveUnsafe(ctx, result, resolver)
	if err != nil {
		return err
	}

	safePath, unsafePath := configgenOutputPaths(*outPath)
	outDir := filepath.Dir(safePath)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(safePath, result.SafeYAML, 0o644); err != nil {
		return fmt.Errorf("write safe config: %w", err)
	}
	if err := os.WriteFile(unsafePath, unsafe.UnsafeYAML, 0o600); err != nil {
		return fmt.Errorf("write unsafe config: %w", err)
	}
	unsafeByName := make(map[string][]byte, len(unsafe.Sidecars))
	for _, sc := range unsafe.Sidecars {
		unsafeByName[sc.Name] = sc.Content
	}
	for _, sc := range result.Sidecars {
		if err := configgen.ValidSidecarName(sc.Name); err != nil {
			return fmt.Errorf("refusing unsafe sidecar name %q", sc.Name)
		}
		path := filepath.Join(outDir, sc.Name)
		mode := os.FileMode(0o644)
		if strings.HasSuffix(sc.Name, ".sh") {
			mode = 0o755
		}
		if err := os.WriteFile(path, sc.Content, mode); err != nil {
			return fmt.Errorf("write hook sidecar: %w", err)
		}
		unsafeSidecar, ok := unsafeByName[sc.Name]
		if !ok {
			return fmt.Errorf("configgen unsafe sidecar %s: missing resolved content", sc.Name)
		}
		unsafeSidecarPath := filepath.Join(outDir, configgenUnsafeSidecarName(sc.Name))
		if err := os.WriteFile(unsafeSidecarPath, unsafeSidecar, 0o600); err != nil {
			return fmt.Errorf("write unsafe hook sidecar: %w", err)
		}
	}
	if strings.TrimSpace(*bindingsPath) != "" {
		if err := os.MkdirAll(filepath.Dir(*bindingsPath), 0o755); err != nil {
			return fmt.Errorf("create bindings directory: %w", err)
		}
		encoded, err := json.MarshalIndent(result.Bindings, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal bindings: %w", err)
		}
		encoded = append(encoded, '\n')
		if err := os.WriteFile(*bindingsPath, encoded, 0o644); err != nil {
			return fmt.Errorf("write bindings: %w", err)
		}
	}
	fmt.Fprintf(stdout, "wrote safe %s and unsafe %s (%d bindings", safePath, unsafePath, len(result.Bindings))
	if len(result.Sidecars) > 0 {
		fmt.Fprintf(stdout, ", %d hook scripts", len(result.Sidecars))
	}
	fmt.Fprintln(stdout, ")")
	return nil
}

func configgenOutputPaths(out string) (safePath, unsafePath string) {
	ext := filepath.Ext(out)
	stem := strings.TrimSuffix(out, ext)
	if ext == "" {
		ext = ".yml"
	}
	return stem + ".safe" + ext, stem + ".unsafe" + ext
}

func configgenUnsafeSidecarName(name string) string {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if ext == "" {
		return stem + ".unsafe"
	}
	return stem + ".unsafe" + ext
}
