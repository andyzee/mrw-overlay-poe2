package session

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"

	"github.com/keybase/go-keychain"
)

// Keep the files used by Store and ProtectSecret portable within this
// installation. Only the per-user encryption key belongs in Keychain.
func localCipher(create bool) (cipher.AEAD, error) {
	const service = "com.kadir.poe2filter"
	const account = "local-storage-key-v1"
	const label = "MrW Overlay local storage"
	read := func() ([]byte, error) { return keychain.GetGenericPassword(service, account, label, "") }
	key, err := read()
	if err != nil {
		return nil, err
	}
	if len(key) == 0 && create {
		key = make([]byte, 32)
		rand.Read(key)
		item := keychain.NewGenericPassword(service, account, label, key, "")
		item.SetAccessible(keychain.AccessibleWhenUnlockedThisDeviceOnly)
		if err := keychain.AddItem(item); err == keychain.ErrorDuplicateItem {
			key, err = read()
			if err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}
	}
	if len(key) != 32 {
		return nil, errors.New("local storage key unavailable in Keychain")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func protect(data []byte) ([]byte, error) {
	a, err := localCipher(true)
	if err != nil {
		return nil, err
	}
	return a.Seal(nil, nil, data, nil), nil
}

func unprotect(data []byte) ([]byte, error) {
	a, err := localCipher(false)
	if err != nil {
		return nil, err
	}
	return a.Open(nil, nil, data, nil)
}
