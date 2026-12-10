package profileconversation

// User is the input of the user in an interaction: a text, a prompt or an audio file.
type User struct {
	Type   string `yaml:"type"`
	Text   string `yaml:"text,omitempty"`
	Prompt string `yaml:"prompt,omitempty"`
	Audio  string `yaml:"audio,omitempty"`
}
