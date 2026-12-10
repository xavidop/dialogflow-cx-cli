package profileconversation

// Interaction is a turn of a conversation: what the user says and what the agent must
// answer.
type Interaction struct {
	ID    string `yaml:"id"`
	User  *User  `yaml:"user"`
	Agent *Agent `yaml:"agent"`
}
