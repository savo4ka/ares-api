package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

// EncryptionService предоставляет методы для шифрования и расшифровки данных
type EncryptionService struct {
	key []byte
}

// EncryptedData содержит зашифрованные данные и nonce для GCM
type EncryptedData struct {
	Ciphertext string // base64-закодированный шифртекст (включает authentication tag)
	Nonce      string // base64-закодированный 12-byte nonce для AES-256-GCM
}

// NewEncryptionService создаёт новый сервис шифрования с заданным ключом
func NewEncryptionService(key string) (*EncryptionService, error) {
	keyBytes := []byte(key)

	// Проверяем длину ключа для AES-256 (32 байта)
	if len(keyBytes) != 32 {
		return nil, fmt.Errorf("encryption key must be exactly 32 bytes for AES-256, got %d bytes", len(keyBytes))
	}

	return &EncryptionService{
		key: keyBytes,
	}, nil
}

// Encrypt шифрует plaintext с использованием AES-256-GCM
func (e *EncryptionService) Encrypt(plaintext string) (*EncryptedData, error) {
	plaintextBytes := []byte(plaintext)

	// Создаём AES cipher block
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Создаём GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Генерируем случайный 12-byte nonce (рекомендация NIST для GCM)
	nonce := make([]byte, gcm.NonceSize()) // NonceSize() возвращает 12 для стандартного GCM
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Шифруем данные с использованием Seal
	// Seal автоматически добавляет 16-byte authentication tag в конец ciphertext
	ciphertext := gcm.Seal(nil, nonce, plaintextBytes, nil)

	// Кодируем в base64 для хранения
	return &EncryptedData{
		Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
	}, nil
}

// Decrypt расшифровывает данные с использованием AES-256-GCM
func (e *EncryptionService) Decrypt(encrypted *EncryptedData) (string, error) {
	// Декодируем из base64
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted.Ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	nonce, err := base64.StdEncoding.DecodeString(encrypted.Nonce)
	if err != nil {
		return "", fmt.Errorf("failed to decode nonce: %w", err)
	}

	// Создаём AES cipher block
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// Создаём GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	// Проверяем длину nonce
	if len(nonce) != gcm.NonceSize() {
		return "", fmt.Errorf("invalid nonce length: got %d, expected %d", len(nonce), gcm.NonceSize())
	}

	// Проверяем минимальный размер ciphertext (должен включать auth tag)
	if len(ciphertext) < gcm.Overhead() {
		return "", fmt.Errorf("ciphertext too short: must be at least %d bytes", gcm.Overhead())
	}

	// Расшифровываем данные с использованием Open
	// Open автоматически проверяет authentication tag
	// Если данные были изменены или tag неверен, вернёт ошибку
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decryption failed (authentication failed or corrupted data): %w", err)
	}

	return string(plaintext), nil
}
