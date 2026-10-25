package main

import "logbook/internal/ai"

func (a *App) languageService() *ai.LanguageService {
	if a.language != nil {
		return a.language
	}
	if a.workspaces == nil {
		return ai.NewLanguageService(nil)
	}
	return ai.NewLanguageService(a.workspaces)
}
func (a *App) GetAILanguage() (ai.LanguageSettings, error) { return a.languageService().Settings() }
func (a *App) SetAILanguage(code string) error             { return a.languageService().Save(code) }
func (a *App) outputLanguage() string {
	code, err := a.languageService().Resolved()
	if err != nil {
		return "en"
	}
	return code
}
