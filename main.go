package main

import (
	"archive/zip"
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"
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


func main() {
		c := ParserConfig{
		DockerHost: "127.0.0.1",
		DockerServerPort: "8200",
		DockerPreviewPort: "8201",
		Name: "kspp",
		DomainUrl: "https://kunststoffplattenprofis.de",
		ContainerConfig: "ABC TTEST. BC",
		PreviewServerUrl: "https://preview.kunststoffplattenprofis.de",

	}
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
