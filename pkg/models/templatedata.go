package models

// TemplateData holds data set from handlers to tempaltes
type TemplateData struct {
	StringMap map[string]string
	IntMap    map[string]int
	FloatMap  map[string]float32
	Data      map[string]any
	CSRFToken string // Crossed Site Request Forgery Token
	Flash     string
	Warning   string
	Error     string
}
