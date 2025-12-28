package config

import (
	"log"
	"text/template"

	"github.com/alexedwards/scs/v2"
)

// AppConfig holds the application config
type AppConfig struct {
	InfoLog       *log.Logger
	InProduction  bool
	LayoutGlob    string
	LayoutMatches []string
	Session       *scs.SessionManager
	TemplateCache map[string]*template.Template
	TemplatesDir  string
	UseCache      bool
}
