package config

import (
	"os"
	"strings"
)

// EnvFile is the dotenv file loaded when present.
const EnvFile = ".env"

// loadEnvFile reads a dotenv file and exposes its values through os env vars.
//
// Rules:
//   - existing environment variables are never overwritten, so real secrets
//     and CI values always win over file contents;
//   - blank lines and lines starting with # are ignored;
//   - optional surrounding quotes are stripped from values.
//
// A missing file is not an error: configuration may come entirely from the
// process environment (containers, CI).
func loadEnvFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue // ignore malformed lines rather than failing startup
		}
		key = strings.TrimSpace(key)
		if key == "" || strings.HasPrefix(key, "export ") {
			key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		}
		if key == "" {
			continue
		}

		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}

		// Never clobber a value already present in the environment.
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return nil
}
