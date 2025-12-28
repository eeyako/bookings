package render

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"text/template"

	"github.com/eeyako/bookings/pkg/config"
	"github.com/eeyako/bookings/pkg/models"
)

var app *config.AppConfig

// AssignAppConfig sets the config for the template package
func AssignAppConfig(a *config.AppConfig) {
	app = a
}

func AddDefaultData(td *models.TemplateData) *models.TemplateData {

	return td
}

// RenderTemplate renders templates using html/template
func RenderTemplate(w http.ResponseWriter, templateName string, templateData *models.TemplateData) {
	// Get requested template from cache
	parsedTemplate, err := getTemplate(templateName)
	if err != nil {
		log.Println("ERROR parsing template:", err)
	}

	// Buffer the template
	buff := new(bytes.Buffer)
	err = parsedTemplate.Execute(buff, AddDefaultData(templateData))
	if err != nil {
		log.Println("ERROR buffering parsed template:", err)
	}

	// Render the template
	_, err = buff.WriteTo(w)
	if err != nil {
		log.Println("ERROR executing parsed template:", err)
	}

}

// getTemplate tries to get the requested template from the cache. Creates and caches it if not found
func getTemplate(templateName string) (*template.Template, error) {
	// Declare variables to return
	var parsedTemplate *template.Template
	var err error

	if app.UseCache {
		// Try to get parsed template from cache
		parsedTemplate, cached := app.TemplateCache[templateName]
		if cached {
			return parsedTemplate, nil
		}
	}

	// Create and add to cache
	parsedTemplate, err = createTemplateCache(templateName)
	if err != nil {
		log.Println("ERROR creating template cache:", err)
		return parsedTemplate, err
	}

	return parsedTemplate, nil
}

// createTemplateCache parses the template for the given template param and adds it to the app cache
func createTemplateCache(templateName string) (*template.Template, error) {
	// Declare variables to return
	var parsedTemplate *template.Template
	var err error

	// Parse template
	tmplPath := fmt.Sprintf("%s/%s", app.TemplatesDir, templateName)
	parsedTemplate, err = template.New(templateName).ParseFiles(tmplPath)
	if err != nil {
		log.Println("ERROR parsing template:", err)
		return parsedTemplate, err
	}

	// Get and parse layouts if they exist
	if len(app.LayoutMatches) > 0 {
		parsedTemplate, err = parsedTemplate.ParseGlob(app.LayoutGlob)
		if err != nil {
			log.Println("ERROR parsing layout:", err)
			return parsedTemplate, err
		}
	}

	// Add parsed template to cache
	app.TemplateCache[templateName] = parsedTemplate

	return parsedTemplate, nil
}
