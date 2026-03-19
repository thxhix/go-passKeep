package mocks

import (
	"encoding/json"
	"errors"
	"github.com/thxhix/passKeep/internal/client/token"
)

type MockKeyring struct {
	Store map[string]string
}

func (m *MockKeyring) SaveTokens(tokens token.Tokens) error {
	b, _ := json.Marshal(tokens)
	m.Store["tokens"] = string(b)
	return nil
}

func (m *MockKeyring) LoadTokens() (token.Tokens, error) {
	var t token.Tokens
	s, ok := m.Store["tokens"]
	if !ok {
		return t, nil
	}
	if s == "invalid" {
		return t, errors.New("invalid json")
	}
	_ = json.Unmarshal([]byte(s), &t)
	return t, nil
}

func (m *MockKeyring) DeleteTokens() error {
	delete(m.Store, "tokens")
	return nil
}
