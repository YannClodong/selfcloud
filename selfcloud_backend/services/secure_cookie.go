package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
)

type ISecureCookie interface {
	AddCookie(w http.ResponseWriter, name, value string, maxAge int) error
	ReadCookie(r *http.Request, name string) (string, error)
	DeleteCookie(w http.ResponseWriter, name string)
}
type SecureCookie struct {
	cipher cipher.AEAD
	debug  bool
}

func NewSecureCookie(cookieKey []byte, debug bool) (ISecureCookie, error) {
	block, err := aes.NewCipher(cookieKey)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &SecureCookie{
		cipher: aead,
		debug:  debug,
	}, nil
}

func (s *SecureCookie) AddCookie(w http.ResponseWriter, name, value string, maxAge int) error {
	nonce := make([]byte, s.cipher.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}

	ciphered := s.cipher.Seal(nonce, nonce, []byte(value), nil)
	cookie := &http.Cookie{
		Name:     name,
		Value:    base64.RawURLEncoding.EncodeToString(ciphered),
		HttpOnly: true,
		Secure:   !s.debug,
		MaxAge:   maxAge,
	}
	http.SetCookie(w, cookie)
	return nil
}

func (s *SecureCookie) ReadCookie(r *http.Request, name string) (string, error) {
	cookie, err := r.Cookie(name)
	if err != nil {
		return "", err
	}

	ciphered, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return "", err
	}

	minimumSize := s.cipher.NonceSize() + s.cipher.Overhead()
	if len(ciphered) < minimumSize {
		return "", errors.New("invalid encrypted cookie")
	}

	nonce := ciphered[:s.cipher.NonceSize()]
	deciphered, err := s.cipher.Open(nil, nonce, ciphered[s.cipher.NonceSize():], nil)
	if err != nil {
		return "", err
	}

	return string(deciphered), nil
}

func (s *SecureCookie) DeleteCookie(w http.ResponseWriter, name string) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    "",
		HttpOnly: true,
		Secure:   !s.debug,
		MaxAge:   -1,
	}
	http.SetCookie(w, cookie)
}
