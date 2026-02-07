package dotenv

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
)

// Load reads dotenv files and sets variables into the process environment.
// Existing environment variables are not overwritten.
//
// This is intentionally a minimal parser:
// - supports lines like KEY=VALUE (optionally prefixed with "export ")
// - ignores blank lines and comments (# at beginning of line)
// - supports quoted values ("..." or '...') on a single line
func Load(paths ...string) error {
	for _, p := range paths {
		if p == "" {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("dotenv: read %s: %w", p, err)
		}
		if err := loadBytes(b); err != nil {
			return fmt.Errorf("dotenv: parse %s: %w", p, err)
		}
	}
	return nil
}

func loadBytes(b []byte) error {
	s := bufio.NewScanner(bytes.NewReader(b))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}

		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}

		// Do not overwrite explicitly set variables.
		if _, exists := os.LookupEnv(k); exists {
			continue
		}

		v = strings.TrimSpace(v)
		if len(v) >= 2 {
			if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
				v = v[1 : len(v)-1]
			}
		}
		_ = os.Setenv(k, v)
	}
	if err := s.Err(); err != nil {
		return err
	}
	return nil
}
