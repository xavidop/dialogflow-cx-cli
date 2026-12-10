// Package types holds the input types of the agent commands.
package types

// CreateUpdateAgent holds the settings of an agent that the create and update commands accept.
type CreateUpdateAgent struct {
	Description              string
	TimeZone                 string
	DefaultLanguageCode      string
	SupportedLanguageCodes   []string
	AvatarURI                string
	EnableStackdriverLogging string
	EnableInteractionLogging string
	EnableSpellCorrection    string
	EnableSpeechAdaptation   string
}
