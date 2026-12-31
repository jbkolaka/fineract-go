package database

import (
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

// DefaultEncryption is the default encryption algorithm.
const DefaultEncryption = "AES/CBC/PKCS5Padding"

// DatabasePasswordEncryptor encrypts and decrypts database passwords.
type DatabasePasswordEncryptor struct {
	fineractProperties *FineractProperties
}

func NewDatabasePasswordEncryptor(fineractProperties *FineractProperties) *DatabasePasswordEncryptor {
	return &DatabasePasswordEncryptor{fineractProperties: fineractProperties}
}

// Main is the CLI entry point: encrypts the plainPassword with the masterPassword
// and prints the encrypted password + the master password hash.
func Main(args []string) {
	if len(args) < 2 {
		fmt.Println(
			"Usage: java -cp fineract-provider.jar -Dloader.main=org.apache.fineract.infrastructure.core.service.database.DatabasePasswordEncryptor org.springframework.boot.loader.launch.PropertiesLauncher <masterPassword> <plainPassword>")
		os.Exit(1)
	}
	masterPassword := args[0]
	plainPassword := args[1]
	encryptedPassword, _ := EncryptionUtilEncryptToBase64(DefaultEncryption, masterPassword, plainPassword)
	fmt.Printf("The encrypted password: %s\n", encryptedPassword)
	fmt.Printf("The master password hash is: %s\n", getPasswordHash(masterPassword))
}

func (e *DatabasePasswordEncryptor) Encrypt(plainPassword string) (string, error) {
	masterPassword := e.masterPassword()
	encryption := e.encryption()
	return EncryptionUtilEncryptToBase64(encryption, masterPassword, plainPassword)
}

func (e *DatabasePasswordEncryptor) Decrypt(encryptedPassword string) (string, error) {
	masterPassword := e.masterPassword()
	encryption := e.encryption()
	return EncryptionUtilDecryptFromBase64(encryption, masterPassword, encryptedPassword)
}

func (e *DatabasePasswordEncryptor) GetMasterPasswordHash() string {
	return getPasswordHash(e.masterPassword())
}

// IsMasterPasswordHashValid reports whether the given hash matches the master
// password.
func (e *DatabasePasswordEncryptor) IsMasterPasswordHashValid(hashed string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(e.masterPassword())) == nil
}

func (e *DatabasePasswordEncryptor) masterPassword() string {
	if e.fineractProperties.Tenant != nil && e.fineractProperties.Tenant.MasterPassword != "" {
		return e.fineractProperties.Tenant.MasterPassword
	}
	return e.fineractProperties.Database.DefaultMasterPassword
}

func (e *DatabasePasswordEncryptor) encryption() string {
	if e.fineractProperties.Tenant != nil && e.fineractProperties.Tenant.Encryption != "" {
		return e.fineractProperties.Tenant.Encryption
	}
	return DefaultEncryption
}

func getPasswordHash(masterPassword string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(masterPassword), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return string(hash)
}
