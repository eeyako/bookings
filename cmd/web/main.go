package main

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"text/template"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/eeyako/bookings/pkg/config"
	"github.com/eeyako/bookings/pkg/handlers"
	"github.com/eeyako/bookings/pkg/render"
)

var app config.AppConfig
var session *scs.SessionManager

const portNumber string = ":8080"

// main is the main application function
func main() {
	var err error

	// Set application configs
	app.InProduction = true // Change to true when in production
	app.TemplateCache = make(map[string]*template.Template)
	app.UseCache = !app.InProduction
	app.TemplatesDir = "./templates"
	app.LayoutGlob = fmt.Sprintf("%s/*.layout.tmpl", app.TemplatesDir)
	app.LayoutMatches, err = filepath.Glob(app.LayoutGlob)
	if err != nil {
		log.Println("ERROR with layout glob search:", err)
	}

	// Create session, set configs and store it in the app config
	session = scs.New()
	session.Cookie.Secure = app.InProduction
	session.Lifetime = 24 * time.Hour
	session.Cookie.Persist = true
	session.Cookie.SameSite = http.SameSiteLaxMode
	app.Session = session

	// Assign app config
	render.AssignAppConfig(&app)

	// Create repo
	repo := handlers.NewRepo(&app)
	handlers.NewHandlers(repo)

	log.Printf("starting application at port '%s'", portNumber)
	srv := &http.Server{
		Addr:    portNumber,
		Handler: routes(&app),
	}

	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
