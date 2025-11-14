package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"strings"
	"text/template"
)

type TemplateParser struct {}

type ParserConfig struct {
	DockerHost string // 127.0.0.1
	DockerServerPort string // 8200
	DockerPreviewPort string // 8201
	Name string // kspp
	DomainUrl string // https://kunststoffplattenprofis.de
	ContainerConfig string
	PreviewServerUrl string
}

func (t *TemplateParser) New(c ParserConfig) {

}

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

func main() {
	exts := []string{".tpl", ".stpl", ".yml"}
	files := walkFS(templatesFS, "templates", exts)

	log.Println("Files to parse:", files)

	tmpl, err := template.ParseFS(templatesFS, files...)
	if err != nil {
		log.Fatalf("parse error: %v", err)
	}

	c := ParserConfig{
		DockerHost: "127.0.0.1",
		DockerServerPort: "8200",
		DockerPreviewPort: "8201",
		Name: "kspp",
		DomainUrl: "https://kunststoffplattenprofis.de",
		ContainerConfig: "ABC TTEST. BC",
		PreviewServerUrl: "https://preview.kunststoffplattenprofis.de",

	}

	fmt.Printf("%v", templatesFS)

	log.Printf("parser coonfig %v", c)
	log.Printf("ttmpl %v", tmpl)

	// err = tmpl.ExecuteTemplate(os.Stdout, "gtm-preview-{id}.tpl", c)

	for _, t := range tmpl.Templates() {
		log.Println("Template found", t.Name())

		err = tmpl.ExecuteTemplate(os.Stdout, t.Name(), c)
		if err != nil {
			log.Fatalf("error parsing %s:%v", t.Name(), err)
		}
	}
}