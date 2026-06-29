package security

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
)

const pgpMessageType = "PGP MESSAGE"

// PGPManager encrypts and decrypts card data using a persisted PGP keypair.
type PGPManager struct {
	entity *openpgp.Entity
}

// LoadOrCreatePGP loads an armored private key from path, generating and
// persisting a new keypair when the file does not yet exist.
func LoadOrCreatePGP(path string) (*PGPManager, error) {
	if data, err := os.ReadFile(path); err == nil {
		entity, err := readArmoredKey(data)
		if err != nil {
			return nil, fmt.Errorf("read pgp key: %w", err)
		}
		return &PGPManager{entity: entity}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("stat pgp key: %w", err)
	}

	entity, err := openpgp.NewEntity("Bank Card Encryption", "card data", "noreply@bank.local", nil)
	if err != nil {
		return nil, fmt.Errorf("generate pgp key: %w", err)
	}
	if err := saveArmoredKey(path, entity); err != nil {
		return nil, fmt.Errorf("persist pgp key: %w", err)
	}
	return &PGPManager{entity: entity}, nil
}

func readArmoredKey(data []byte) (*openpgp.Entity, error) {
	block, err := armor.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	el, err := openpgp.ReadKeyRing(block.Body)
	if err != nil {
		return nil, err
	}
	if len(el) == 0 {
		return nil, errors.New("empty pgp keyring")
	}
	return el[0], nil
}

func saveArmoredKey(path string, entity *openpgp.Entity) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	aw, err := armor.Encode(f, openpgp.PrivateKeyType, nil)
	if err != nil {
		return err
	}
	if err := entity.SerializePrivate(aw, nil); err != nil {
		_ = aw.Close()
		return err
	}
	return aw.Close()
}

// Encrypt PGP-encrypts plaintext and returns an ASCII-armored message.
func (m *PGPManager) Encrypt(plaintext string) (string, error) {
	buf := new(bytes.Buffer)
	aw, err := armor.Encode(buf, pgpMessageType, nil)
	if err != nil {
		return "", err
	}
	w, err := openpgp.Encrypt(aw, []*openpgp.Entity{m.entity}, nil, nil, nil)
	if err != nil {
		_ = aw.Close()
		return "", err
	}
	if _, err := w.Write([]byte(plaintext)); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	if err := aw.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// Decrypt reverses Encrypt for the keypair owner.
func (m *PGPManager) Decrypt(armored string) (string, error) {
	block, err := armor.Decode(strings.NewReader(armored))
	if err != nil {
		return "", err
	}
	md, err := openpgp.ReadMessage(block.Body, openpgp.EntityList{m.entity}, nil, nil)
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(md.UnverifiedBody)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
