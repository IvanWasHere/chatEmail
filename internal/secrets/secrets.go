// Package secrets keeps account credentials in the OS-native secret store
// (macOS Keychain, Windows Credential Manager, libsecret on Linux). Nothing is written to disk in plaintext.
package secrets

import (
	"encoding/json"
	"errors"

	"github.com/zalando/go-keyring"
)

const service = "MintMail"

type Secret struct {
	Password     string `json:"password,omitempty"`
	RefreshToken string `json:"refreshToken,omitempty"`
}

var ErrNotFound = errors.New("no stored credentials for this account")

func Save(accountID string, s Secret) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return keyring.Set(service, accountID, string(b))
}

func Load(accountID string) (Secret, error) {
	var s Secret
	v, err := keyring.Get(service, accountID)
	if errors.Is(err, keyring.ErrNotFound) {
		return s, ErrNotFound
	}
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal([]byte(v), &s)
}

func Delete(accountID string) error {
	err := keyring.Delete(service, accountID)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
