package ai

import "encoding/json"

// ChatRequest is the request for the AI chat assistant.
type ChatRequest struct {
	Message string        `json:"message"`
	History []ChatMessage `json:"history,omitempty"`
}

// ChatMessage represents a message in the chat history.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse is the response from the AI chat assistant.
type ChatResponse struct {
	Reply string `json:"reply"`
}

// Chat sends a message to the AI assistant and returns the reply.
func Chat(req ChatRequest) (*ChatResponse, error) {
	userPrompt := req.Message

	// If there's conversation history, prepend it for context
	if len(req.History) > 0 {
		historyJSON, _ := json.Marshal(req.History)
		userPrompt = string(historyJSON) + "\n\n最新问题：" + req.Message
	}

	result, err := Complete(PromptChatAssistant, userPrompt)
	if err != nil {
		return nil, err
	}

	return &ChatResponse{Reply: result}, nil
}
