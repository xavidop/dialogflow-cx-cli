package profilenlu

// Parameter is a parameter that the matched intent must have, with its expected value.
type Parameter struct {
	Parameter string `yaml:"parameter"`
	Value     string `yaml:"value"`
}
