package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
)

// ENC(base64(nonce|ciphertest|tag)) 형태
func DecryptValue(enc string, key string) (string, error) {
	if !strings.HasPrefix(enc, "ENC(") || !strings.HasSuffix(enc, ")") {
		return enc, nil
	}

	inner := strings.TrimSuffix(strings.TrimPrefix(enc, "ENC("), ")")
	data, err := base64.StdEncoding.DecodeString(inner)

	if err != nil {
		return "", errors.New("failed to decode base64: " + err.Error())
	}

	if len(data) < 12 {
		return "", errors.New("invalid encrypted data, to short")
	}

	nonce := data[:12]
	ciphertext := data[12:]

	// Derive a 32-byte AES key from the string key using SHA-256
	hash := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(hash[:])
	if err != nil {
		return "", err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)

	if err != nil {
		return "", errors.New("fail to decrypt : " + err.Error())
	}

	return string(plaintext), nil
}

func WalkAndDecrypt(cfg interface{}, key string) error {
	v := reflect.ValueOf(cfg)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("cfg must be a non-nli pointer")
	}

	v = v.Elem()

	if v.Kind() != reflect.Struct {
		return errors.New("cfg must point to a struct")
	}

	return decryptAny(v, key)
}

func decryptAny(field reflect.Value, key string) error {
	switch field.Kind() {
	case reflect.String:
		str := field.String()
		if strings.HasPrefix(str, "ENC(") {
			decrypted, err := DecryptValue(str, key)
			if err != nil {
				return err
			}
			if field.CanSet() {

				field.SetString(decrypted)
			}

		}
	case reflect.Ptr:
		if !field.IsNil() {
			return decryptAny(field.Elem(), key)
		}
	case reflect.Struct:
		return decryptStructFields(field, key)

	case reflect.Slice, reflect.Array:
		for j := 0; j < field.Len(); j++ {
			elem := field.Index(j)
			if elem.Kind() == reflect.Struct {
				if err := decryptAny(elem, key); err != nil {
					return err
				}
			}
		}
	case reflect.Map:
		for _, mk := range field.MapKeys() {
			mv := field.MapIndex(mk)

			if mv.CanAddr() {
				if err := decryptAny(mv.Addr().Elem(), key); err != nil {
					return err
				}
			} else {
				nv := reflect.New(mv.Type()).Elem()
				nv.Set(mv)
				if err := decryptAny(nv, key); err != nil {
					return err
				}
				field.SetMapIndex(mk, nv)
			}

		}
	}
	return nil

}

func decryptStructFields(v reflect.Value, key string) error {
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)

		if err := decryptAny(field, key); err != nil {
			return err
		}

	}

	return nil
}
