package encrypt

import (
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/chacha20poly1305"
)

// ChaCha20Encrypt ChaCha20-Poly1305 加密算法结构体
type ChaCha20Encrypt struct {
	aead cipher.AEAD
}

// NewChaCha20Encrypt 从原始密钥字节创建 ChaCha20-Poly1305 加密实例
func NewChaCha20Encrypt(key []byte) (*ChaCha20Encrypt, error) {
	if len(key) != chacha20poly1305.KeySize {
		return nil, fmt.Errorf("ChaCha20-Poly1305 密钥必须为 %d 字节，当前 %d 字节", chacha20poly1305.KeySize, len(key))
	}
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, fmt.Errorf("创建 ChaCha20-Poly1305 失败: %v", err)
	}
	return &ChaCha20Encrypt{aead: aead}, nil
}

// GenerateChaCha20Key 生成 32 字节随机 ChaCha20-Poly1305 密钥
func GenerateChaCha20Key() ([]byte, error) {
	key := make([]byte, chacha20poly1305.KeySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("生成 ChaCha20-Poly1305 密钥失败: %v", err)
	}
	return key, nil
}

// Encrypt 加密明文，输出格式：base64(nonce + ciphertext)
func (c *ChaCha20Encrypt) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("生成 nonce 失败: %v", err)
	}
	ciphertext := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt 解密密文，输入格式：base64(nonce + ciphertext)
func (c *ChaCha20Encrypt) Decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("Base64 解码失败: %v", err)
	}
	nonceSize := c.aead.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("密文长度不足")
	}
	nonce, ct := data[:nonceSize], data[nonceSize:]
	plain, err := c.aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", fmt.Errorf("ChaCha20-Poly1305 解密失败: %v", err)
	}
	return string(plain), nil
}

// ParseChaCha20KeyFromString 从 16 进制字符串解析 ChaCha20-Poly1305 密钥
func ParseChaCha20KeyFromString(hexKey string) ([]byte, error) {
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, fmt.Errorf("解析 ChaCha20-Poly1305 密钥失败: %v", err)
	}
	return key, nil
}
