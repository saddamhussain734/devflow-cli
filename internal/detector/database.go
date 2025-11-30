package detector

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// DatabaseStack represents detected database configuration
type DatabaseStack struct {
	Type         string `json:"type"`          // "mysql", "postgresql", "sqlite", "sqlserver"
	Host         string `json:"host"`          // "127.0.0.1"
	Port         string `json:"port"`          // "3306"
	Database     string `json:"database"`      // "laravel_dev"
	HasSeeding   bool   `json:"has_seeding"`   // Has seeders
	HasFactories bool   `json:"has_factories"` // Has factories
	SeedersCount int    `json:"seeders_count"` // Number of seeder files
	FactoriesCount int  `json:"factories_count"` // Number of factory files
}

// detectDatabase detects database type and configuration from .env
func (d *Detector) detectDatabase() (*DatabaseStack, error) {
	stack := &DatabaseStack{
		Type: "mysql", // Default to MySQL
	}

	// Read .env file
	envVars, err := d.readEnvFile()
	if err != nil {
		// .env might not exist, use defaults
		stack.Type = "mysql"
	} else {
		// Parse database configuration
		if dbType, exists := envVars["DB_CONNECTION"]; exists {
			stack.Type = dbType
		}
		if host, exists := envVars["DB_HOST"]; exists {
			stack.Host = host
		}
		if port, exists := envVars["DB_PORT"]; exists {
			stack.Port = port
		}
		if database, exists := envVars["DB_DATABASE"]; exists {
			stack.Database = database
		}
	}

	// Check for seeders
	seedersPath := filepath.Join(d.projectPath, "database", "seeders")
	if info, err := os.Stat(seedersPath); err == nil && info.IsDir() {
		files, err := os.ReadDir(seedersPath)
		if err == nil {
			count := 0
			for _, file := range files {
				if !file.IsDir() && strings.HasSuffix(file.Name(), ".php") {
					count++
				}
			}
			if count > 0 {
				stack.HasSeeding = true
				stack.SeedersCount = count
			}
		}
	}

	// Check for factories
	factoriesPath := filepath.Join(d.projectPath, "database", "factories")
	if info, err := os.Stat(factoriesPath); err == nil && info.IsDir() {
		files, err := os.ReadDir(factoriesPath)
		if err == nil {
			count := 0
			for _, file := range files {
				if !file.IsDir() && strings.HasSuffix(file.Name(), ".php") {
					count++
				}
			}
			if count > 0 {
				stack.HasFactories = true
				stack.FactoriesCount = count
			}
		}
	}

	return stack, nil
}

// readEnvFile reads and parses the .env file
func (d *Detector) readEnvFile() (map[string]string, error) {
	envPath := filepath.Join(d.projectPath, ".env")
	file, err := os.Open(envPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	envVars := make(map[string]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// Remove quotes if present
			value = strings.Trim(value, `"'`)

			envVars[key] = value
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return envVars, nil
}
