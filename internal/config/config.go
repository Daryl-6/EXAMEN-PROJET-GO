package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	DefaultFile string
	BaseDir     string
	OutDir      string
	DefaultExt  string
}

func LoadConfig(path string) Config {
	cfg := Config{
		DefaultFile: "data/input.txt",
		BaseDir:     "data",
		OutDir:      "out",
		DefaultExt:  ".txt",
	}

	file, err := os.Open(path)
	if err != nil {
		return cfg
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		switch parts[0] {
		case "default_file":
			cfg.DefaultFile = parts[1]
		case "base_dir":
			cfg.BaseDir = parts[1]
		case "out_dir":
			cfg.OutDir = parts[1]
		case "default_ext":
			cfg.DefaultExt = parts[1]
		}
	}

	return cfg
}
