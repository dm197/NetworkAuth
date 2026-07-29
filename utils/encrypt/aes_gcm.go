package encrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// AESGCMEncrypt AES-256-GCM 加密算法结构体
type AESGCMEncrypt struct {
	aead cipher.AEAD
}

// NewAESGCMEncrypt 从原始密钥字节创建 AES-256-GCM 加密实例
func NewAESGCMEncrypt(key []byte) (*AESGCMEncrypt, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("AES-256-GCM 密钥必须为 32 字节，当前 %d 字节", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("创建 AES cipher 失败: %v", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("创建 GCM 失败: %v", err)
	}
	return &AESGCMEncrypt{aead: aead}, nil
}

// GenerateAESGCMKey 生成 32 字节随机 AES-256-GCM 密钥
func GenerateAESGCMKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("生成 AES-256-GCM 密钥失败: %v", err)
	}
	return key, nil
}

// Encrypt 加密明文，输出格式：base64(nonce + ciphertext)
func (a *AESGCMEncrypt) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, a.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("生成 nonce 失败: %v", err)
	}
	ciphertext := a.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt 解密密文，输入格式：base64(nonce + ciphertext)
func (a *AESGCMEncrypt) Decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("Base64 解码失败: %v", err)
	}
	nonceSize := a.aead.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("密文长度不足")
	}
	nonce, ct := data[:nonceSize], data[nonceSize:]
	plain, err := a.aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", fmt.Errorf("AES-256-GCM 解密失败: %v", err)
	}
	return string(plain), nil
}

// ParseAESGCMKeyFromString 从 16 进制字符串解析 AES-256-GCM 密钥
func ParseAESGCMKeyFromString(hexKey string) ([]byte, error) {
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, fmt.Errorf("解析 AES-256-GCM 密钥失败: %v", err)
	}
	return key, nil
}
