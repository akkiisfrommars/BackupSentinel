package main

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

const ( 
	configDir = ".autobackup"
	configFile = configDir + "/config.txt"
)

type Config struct {
	WatchDir string
	BackupDir string
	IntervalSeconds int
}

func loadConfig() (*Config, error) {
	_, err := os.Stat(configDir)
	if os.IsNotExist(err) {
		log.Printf("Config directory '%s' not found. Creating it.", configDir)
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create config directory: %w", err)
		}
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("Config file '%s' not found. Creating a default one.", configFile)
			defaultConfig := &Config{
				WatchDir: ".",
				BackupDir: "./backups",
				IntervalSeconds: 300, // 5 minutes
			}
			if err := saveConfig(defaultConfig); err != nil {
				return nil, fmt.Errorf("failed to save default config: %w", err)
			}
			return defaultConfig, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	// Simple parsing: assumes format is WatchDir=...
	// BackupDir=...
	// IntervalSeconds=...
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			switch key {
			case "WatchDir":
				cfg.WatchDir = value
			case "BackupDir":
				cfg.BackupDir = value
			case "IntervalSeconds":
				interval, err := strconv.Atoi(value)
				if err == nil {
					cfg.IntervalSeconds = interval
				}
			}
		}
	}

	if cfg.WatchDir == "" {
		cfg.WatchDir = "."
	}
	if cfg.BackupDir == "" {
		cfg.BackupDir = "./backups"
	}
	if cfg.IntervalSeconds <= 0 {
		cfg.IntervalSeconds = 300
	}

	return &cfg, nil
}

func saveConfig(cfg *Config) error {
	content := fmt.Sprintf("WatchDir=%s\nBackupDir=%s\nIntervalSeconds=%d\n", cfg.WatchDir, cfg.BackupDir, cfg.IntervalSeconds)
	return os.WriteFile(configFile, []byte(content), 0644)
}

func createZipArchive(sourceDir, outputFilePath string) error {
	archive, err := os.Create(outputFilePath)
	if err != nil {
		return fmt.Errorf("failed to create archive file: %w", err)
	}
	defer archive.Close()

	zipWriter := zip.NewWriter(archive)
	defer zipWriter.Close()

	filepath.Walk(sourceDir, func(filePath string, fileInfo os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip the directory itself
		if filePath == sourceDir {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, filePath)
		if err != nil {
			return fmt.Errorf("failed to get relative path for %s: %w", filePath, err)
		}

		header, err := zip.FileInfoHeader(fileInfo)
		if err != nil {
			return fmt.Errorf("failed to create file header for %s: %w", filePath, err)
		}

		header.Name = filepath.ToSlash(relPath) // Use forward slashes in zip

		if fileInfo.IsDir() {
			header.Name += "/"
		} else {
			header.Method = zip.Deflate // Use compression
		}

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("failed to create entry in zip for %s: %w", filePath, err)
		}

		if !fileInfo.IsDir() {
			file, err := os.Open(filePath)
			if err != nil {
				return fmt.Errorf("failed to open file %s: %w", filePath, err)
			}
			defer file.Close()

			if _, err := io.Copy(writer, file); err != nil {
				return fmt.Errorf("failed to copy file content for %s: %w", filePath, err)
			}
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("error during zip walk: %w", err)
	}

	return nil
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	log.Printf("Starting AutoBackup Sentinel.")
	log.Printf("Monitoring directory: %s", cfg.WatchDir)
	log.Printf("Backups will be saved to: %s", cfg.BackupDir)
	log.Printf("Backup interval: %d seconds", cfg.IntervalSeconds)

	if err := os.MkdirAll(cfg.BackupDir, 0755); err != nil {
		log.Fatalf("Failed to create backup directory '%s': %v", cfg.BackupDir, err)
	}

	ticker := time.NewTicker(time.Duration(cfg.IntervalSeconds) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		log.Println("Performing backup...")
		timestamp := time.Now().Format("20060102_150405")
		backupFileName := fmt.Sprintf("backup_%s.zip", timestamp)
		backupFilePath := filepath.Join(cfg.BackupDir, backupFileName)

		if err := createZipArchive(cfg.WatchDir, backupFilePath); err != nil {
			log.Printf("Error creating backup: %v", err)
		} else {
			log.Printf("Backup created successfully: %s", backupFilePath)
		}
	}
}
