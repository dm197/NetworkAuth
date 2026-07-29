package services

import (
	"NetworkAuth/models"
	"NetworkAuth/utils/encrypt"
	"encoding/hex"
	"errors"
)

// APICodec 基于算法和密钥的编解码器
type APICodec struct {
	algorithm int
	key       string
}

// NewAppCodec 根据应用和算法构造编解码器
// algorithm: 0=不加密, 1=AES-256-GCM, 2=ChaCha20-Poly1305
func NewAppCodec(app *models.App, algorithm int) *APICodec {
	var key string
	switch algorithm {
	case models.AlgorithmAESGCM:
		key = app.KeyAES
	case models.AlgorithmChaCha20:
		key = app.KeyChaCha20
	}
	return &APICodec{algorithm: algorithm, key: key}
}

// DecryptRequest 解密客户端上报的密文
func (co *APICodec) DecryptRequest(cipher string) (string, error) {
	return decodeByAlgorithm(co.algorithm, co.key, cipher)
}

// EncryptResponse 加密服务端返回的明文
func (co *APICodec) EncryptResponse(plain string) (string, error) {
	return encodeByAlgorithm(co.algorithm, co.key, plain)
}

func encodeByAlgorithm(algorithm int, privateKey, plain string) (string, error) {
	switch algorithm {
	case models.AlgorithmNone:
		return plain, nil
	case models.AlgorithmAESGCM:
		enc, err := aesGCMCodec(privateKey)
		if err != nil {
			return "", err
		}
		return enc.Encrypt(plain)
	case models.AlgorithmChaCha20:
		enc, err := chacha20Codec(privateKey)
		if err != nil {
			return "", err
		}
		return enc.Encrypt(plain)
	default:
		return "", errors.New("不支持的算法")
	}
}

func decodeByAlgorithm(algorithm int, privateKey, cipher string) (string, error) {
	switch algorithm {
	case models.AlgorithmNone:
		return cipher, nil
	case models.AlgorithmAESGCM:
		enc, err := aesGCMCodec(privateKey)
		if err != nil {
			return "", err
		}
		return enc.Decrypt(cipher)
	case models.AlgorithmChaCha20:
		enc, err := chacha20Codec(privateKey)
		if err != nil {
			return "", err
		}
		return enc.Decrypt(cipher)
	default:
		return "", errors.New("不支持的算法")
	}
}

func aesGCMCodec(hexKey string) (*encrypt.AESGCMEncrypt, error) {
	if hexKey == "" {
		return nil, errors.New("AES-256-GCM 密钥为空")
	}
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, errors.New("AES-256-GCM 密钥格式无效")
	}
	return encrypt.NewAESGCMEncrypt(key)
}

func chacha20Codec(hexKey string) (*encrypt.ChaCha20Encrypt, error) {
	if hexKey == "" {
		return nil, errors.New("ChaCha20-Poly1305 密钥为空")
	}
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, errors.New("ChaCha20-Poly1305 密钥格式无效")
	}
	return encrypt.NewChaCha20Encrypt(key)
}
