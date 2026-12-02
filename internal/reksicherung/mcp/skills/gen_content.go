//go:build ignore

// Copies repo .agents/skills into ./content for //go:embed.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "..", ".agents", "skills"))
	if err != nil {
		fail(err)
	}
	dest, err := filepath.Abs("content")
	if err != nil {
		fail(err)
	}
	if err := os.RemoveAll(dest); err != nil {
		fail(err)
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		fail(err)
	}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		return copyFile(path, target)
	})
	if err != nil {
		fail(err)
	}
	fmt.Printf("copied skills from %s to %s\n", root, dest)
}

func copyFile(src, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "gen_content: %v\n", err)
	os.Exit(1)
}
