package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	cfg "redis-service/internal/config"
	"strings"
)

// Usage : encrypt <plaintext> <secret-key>
// Usage : decrypt <ciphertext> <secret-key>
// - ciphertext  : ENC(base64(nonce|ciphertext|tag)) 형식
// - secret-value: 평문 키 또는 ENC(base64(...)) 형식

func main() {
	if len(os.Args) != 4 {
		fmt.Println("Usage : encrypt <text> <secret-key> \n , decrypt <ciphertext> <secret-key> ")
		os.Exit(1)
	}

	cryptType := os.Args[1]

	text := os.Args[2]
	secret := os.Args[3]

	if cryptType == "encrypt" {

		key := sha256.Sum256([]byte(secret))
		block, err := aes.NewCipher(key[:])
		if err != nil {
			panic(err)
		}
		aesgcm, err := cipher.NewGCM(block)
		if err != nil {
			panic(err)
		}

		nonce := make([]byte, 12)
		if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
			panic(err)
		}
		ciphertext := aesgcm.Seal(nil, nonce, []byte(text), nil)

		combined := append(nonce, ciphertext...)
		encoding := base64.StdEncoding.EncodeToString(combined)

		fmt.Printf("ENC(%s)", encoding)
	} else if cryptType == "decrypt" {
		if strings.HasPrefix(secret, "ENC(") && strings.HasSuffix(secret, ")") {
			inner := strings.TrimSuffix(strings.TrimPrefix(secret, "ENC("), ")")
			keyByte, err := base64.StdEncoding.DecodeString(inner)
			if err != nil {
				fmt.Println("error : invalid ENC(...) for text : ", err)
				return
			}
			secret = string(keyByte)
		}

		plain, err := cfg.DecryptValue(text, secret)
		if err != nil {
			fmt.Println("decrypt error:", err)
			return
		}

		fmt.Println("decrypted:", plain)

	} else {
		fmt.Println("args type check : encrypt or decrypt ")
	}

}
