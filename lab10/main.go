package main

import (
	"bufio"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
	"time"
)

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 1. ХЭШИРОВАНИЕ
// ═════════════════════════════════════════════════════════════
func hashData(text, algo string) string {
	var hashBytes []byte
	switch strings.ToLower(algo) {
	case "md5":
		h := md5.Sum([]byte(text))
		hashBytes = h[:]
	case "sha256":
		h := sha256.Sum256([]byte(text))
		hashBytes = h[:]
	case "sha512":
		h := sha512.Sum512([]byte(text))
		hashBytes = h[:]
	default:
		return "Неизвестный алгоритм"
	}
	return hex.EncodeToString(hashBytes)
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 2. СИММЕТРИЧНОЕ ШИФРОВАНИЕ (AES-GCM)
// ═════════════════════════════════════════════════════════════
func encryptAES(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)
	// Шифруем и добавляем nonce в начало
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func decryptAES(ciphertextB64 string, key []byte) (string, error) {
	data, _ := base64.StdEncoding.DecodeString(ciphertextB64)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("неверный размер шифротекста")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 3. АСИММЕТРИЧНОЕ ШИФРОВАНИЕ (RSA)
// ═════════════════════════════════════════════════════════════
func demoRSA() {
	fmt.Println("  Генерация ключей RSA (2048 бит)...")
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	publicKey := &privateKey.PublicKey

	message := "Секретное сообщение"
	fmt.Println("  Исходное сообщение:", message)

	// Подпись закрытым ключом
	hashed := sha256.Sum256([]byte(message))
	signature, _ := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	fmt.Println("  Подпись (hex):", hex.EncodeToString(signature)[:64]+"...")

	// Проверка открытым ключом
	err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signature)
	if err == nil {
		fmt.Println("  ✅ Подпись верна! Сообщение подлинное.")
	} else {
		fmt.Println("  ❌ Подпись неверна!")
	}
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 4. TLS СЕРВЕР И КЛИЕНТ
// ═════════════════════════════════════════════════════════════
func generateTLSCert() tls.Certificate {
	priv, _ := rsa.GenerateKey(rand.Reader, 2048)
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{Organization: []string{"Lab10"}},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(1 * time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	derBytes, _ := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	cert, _ := tls.X509KeyPair(certPEM, keyPEM)
	return cert
}

func runTLS() {
	cert := generateTLSCert()
	config := &tls.Config{Certificates: []tls.Certificate{cert}}

	// 1. Запускаем TLS-сервер в фоне
	go func() {
		listener, _ := tls.Listen("tcp", "localhost:8443", config)
		defer listener.Close()
		conn, _ := listener.Accept()
		defer conn.Close()

		buf := make([]byte, 1024)
		n, _ := conn.Read(buf)
		fmt.Printf("\n  [TLS Сервер] Получено по защищенному каналу: %s", string(buf[:n]))
		conn.Write([]byte("Привет от TLS-сервера!\n"))
	}()

	time.Sleep(100 * time.Millisecond) // Ждём запуска

	// 2. Клиент подключается
	// InsecureSkipVerify: true нужен, потому что сертификат самоподписанный (для теста)
	conn, err := tls.Dial("tcp", "localhost:8443", &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		fmt.Println("  Ошибка TLS подключения:", err)
		return
	}
	defer conn.Close()

	fmt.Println("  [TLS Клиент] Соединение установлено (шифрование TLS)")
	conn.Write([]byte("Секретные данные\n"))

	reply := make([]byte, 1024)
	n, _ := conn.Read(reply)
	fmt.Printf("  [TLS Клиент] Ответ сервера: %s", string(reply[:n]))
}

// ═════════════════════════════════════════════════════════════
// МЕНЮ
// ═════════════════════════════════════════════════════════════
func cliMain() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n╔════════════════════════════════╗")
		fmt.Println("║      КРИПТОГРАФИЯ И СЕТИ       ║")
		fmt.Println("╠════════════════════════════════╣")
		fmt.Println("║ 1. Хэширование (Задание 1)     ║")
		fmt.Println("║ 2. AES Шифрование (Задание 2)  ║")
		fmt.Println("║ 3. RSA Подпись (Задание 3)     ║")
		fmt.Println("║ 4. TLS Соединение (Задание 4)  ║")
		fmt.Println("║ 0. Выход                       ║")
		fmt.Println("╚════════════════════════════════╝")
		fmt.Print("Выбор: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Введите текст: ")
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			fmt.Println("  MD5   :", hashData(text, "md5"))
			fmt.Println("  SHA256:", hashData(text, "sha256"))
			fmt.Println("  SHA512:", hashData(text, "sha512"))
		case "2":
			fmt.Print("Введите текст: ")
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			// Ключ должен быть 16, 24 или 32 байта (для AES-128, 192, 256)
			key := []byte("12345678901234567890123456789012") // 32 байта
			enc, _ := encryptAES(text, key)
			fmt.Println("  Зашифровано (Base64):", enc)
			dec, _ := decryptAES(enc, key)
			fmt.Println("  Расшифровано        :", dec)
		case "3":
			demoRSA()
		case "4":
			runTLS()
		case "0":
			return
		}
	}
}
