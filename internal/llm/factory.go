package llm

import "fmt"

// New creates an LLM instance based on the engine type.
// Supported engines: ollama, openai, groq, glockfest
func New(engine, model, endpoint, apiKey string) (Interface, error) {
	switch engine {
	case "ollama":
		return NewOllama(endpoint, model)
	case "openai":
		return NewOpenAI(apiKey, model, endpoint)
	case "groq":
		return NewGroq(apiKey, model)
	case "glockfest":
		return NewGlockFest(apiKey, model)
	default:
		return nil, fmt.Errorf("unsupported LLM engine: %s", engine)
	}
}