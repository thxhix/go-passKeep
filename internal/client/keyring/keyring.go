package keyring

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/thxhix/passKeep/internal/client/token"
	"github.com/zalando/go-keyring"
)

const (
	keyringService = "passkeeper"
	keyringUser    = "session"
)

type IKeyring interface {
	SaveTokens(tokens token.Tokens) error
	LoadTokens() (token.Tokens, error)
	DeleteTokens() error
}

type KeyringSystem struct{}

func (ks *KeyringSystem) SaveTokens(tokens token.Tokens) error {
	b, err := json.Marshal(tokens)
	if err != nil {
		return err
	}
	return keyring.Set(keyringService, keyringUser, string(b))
}

func (ks *KeyringSystem) LoadTokens() (token.Tokens, error) {
	var t token.Tokens
	s, err := keyring.Get(keyringService, keyringUser)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return t, nil
		}
		fmt.Println(err)
		return t, err
	}
	if err := json.Unmarshal([]byte(s), &t); err != nil {
		return t, err
	}
	return t, nil
}

func (ks *KeyringSystem) DeleteTokens() error {
	return keyring.Delete(keyringService, keyringUser)
}
