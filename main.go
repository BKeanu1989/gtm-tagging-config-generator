package main

import (
	"archive/zip"
	"bufio"
	"embed"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"text/template"
	"time"
)

type ParserConfig struct {
	DockerHost string // 127.0.0.1
	DockerServerPort string // 8200
	DockerPreviewPort string // 8201
	Name string // kspp
	DomainUrl string // https://kunststoffplattenprofis.de
	ContainerConfig string
	PreviewServerUrl string
}

// walkFS recursively collects all files matching extensions
func walkFS(fs embed.FS, dir string, exts []string) []string {
	var files []string
	entries, _ := fs.ReadDir(dir)
	for _, e := range entries {
		path := dir + "/" + e.Name()
		if e.IsDir() {
			files = append(files, walkFS(fs, path, exts)...)
		} else {
			for _, ext := range exts {
				if strings.HasSuffix(path, ext) {
					files = append(files, path)
					break
				}
			}
		}
	}
	return files
}

//go:embed templates/**/*
var templatesFS embed.FS
// Detect default Downloads folder
func downloadsFolder() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "Downloads")
	case "darwin":
		return filepath.Join(home, "Downloads")
	default: // linux
		return filepath.Join(home, "Downloads")
	}
}

func currentDateTime() string {
	return time.Now().Format("2006-01-02--15-04")
}

func replaceID(filename string, c ParserConfig) string {
	return strings.ReplaceAll(filename, "{id}", c.Name)
}

func loadConfig(fileName string) (ParserConfig, error)  {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting current directory: %v", err)
	}

	file, err := os.Open(cwd + "/" + fileName)
	if err != nil {
		log.Fatalf("Error opening .ini file: %s, \nerror: %v",cwd + "/" + fileName, err)
		return ParserConfig{}, err
	}
	defer file.Close()

	cfg := ParserConfig{}

	// Use reflection
	v := reflect.ValueOf(&cfg).Elem() // get Value of the struct

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines or comments
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		field := v.FieldByNameFunc(func(name string) bool {
			return strings.EqualFold(name, key) // case-insensitive match
		})

		if field.IsValid() && field.CanSet() {
			switch field.Kind() {
			case reflect.String:
				field.SetString(value)
			case reflect.Int:
				if n, err := strconv.Atoi(value); err == nil {
					field.SetInt(int64(n))
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading .ini file: %v", err)
	}

	fmt.Printf("Loaded Config: %+v\n", cfg)
	return cfg, nil

}

func doWork(c ParserConfig) {
	exts := []string{".tpl", ".stpl", ".yml"}
	files := walkFS(templatesFS, "templates", exts)

	if len(files) == 0 {
		log.Fatal("No template files found!")
	}

	outputPath := filepath.Join(downloadsFolder(), currentDateTime() + "-gtm-tagging.zip")
	log.Println("Creating ZIP in:", outputPath)

	// Create ZIP file
	zipFile, err := os.Create(outputPath)
	if err != nil {
		log.Fatal("Failed to create ZIP file:", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	for _, f := range files {
		content, err := templatesFS.ReadFile(f)
		if err != nil {
			log.Println("Read error:", err)
			continue
		}

		// Parse template
		tmpl, err := template.New(f).Parse(string(content))
		if err != nil {
			log.Println("Parse error:", err)
			continue
		}

		// Keep relative path inside ZIP (mirror embedded structure)
		relPath := strings.TrimPrefix(f, "templates/")

		// Replace {id} in the filename
		relPath = replaceID(relPath, c)

		zipEntry, err := zipWriter.Create(relPath)
		if err != nil {
			log.Println("ZIP create error:", err)
			continue
		}

		err = tmpl.Execute(zipEntry, c)
		if err != nil {
			log.Println("Template execute error:", err)
			continue
		}

		log.Println("Added to ZIP:", relPath)
	}

	log.Println("ZIP file created successfully! Look inside your --- Downloads --- folder!")
}

func main() {
	iniPath := flag.String("ini", "config.ini", "ini file path")
	flag.Parse()

	c, err := loadConfig(*iniPath)
	if err != nil {
		log.Fatalf("error loading config", err)
	}
	
	doWork(c)
}
