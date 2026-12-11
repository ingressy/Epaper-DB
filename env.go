package main

import (
	"fmt"
	"os"
	"strings"
)

// Liest ein Secret: aus <name>_FILE, sonst aus <name> selbst.
func GetSecret(name string) (string, error) {
	if p := os.Getenv(name + "_FILE"); p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("secret file %s: %w", p, err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	if v := os.Getenv(name); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("weder %s_FILE noch %s gesetzt", name, name)

}
