package database

import (
	"fmt"
	"os"
)

// DatabasePasswordDecryptor decrypts a base64 password with the master password.
func MainDecrypt(args []string) {
	if len(args) < 2 {
		fmt.Println(
			"Usage: java -cp fineract-provider.jar -Dloader.main=org.apache.fineract.infrastructure.core.service.database.DatabasePasswordDecryptor org.springframework.boot.loader.launch.PropertiesLauncher <masterPassword> <base64Password>")
		os.Exit(1)
	}
	masterPassword := args[0]
	base64Password := args[1]
	decryptedPassword, _ := EncryptionUtilDecryptFromBase64(DefaultEncryption, masterPassword, base64Password)
	fmt.Printf("The decrypted password: %s\n", decryptedPassword)
}
