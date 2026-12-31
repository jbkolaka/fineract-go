package migration

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
)

type DatabasePasswordEncryptor interface {
	GetMasterPasswordHash() string
	Encrypt(plainText string) (string, error)
}

type DatabaseConnection interface {
	UnderlyingDB() *sql.DB
}

type LiquibaseDatabase interface {
	GetConnection() DatabaseConnection
}

type CustomTaskChange interface {
	Execute(ctx context.Context, database LiquibaseDatabase) error
	GetConfirmationMessage() string
	SetUp() error
	Validate(database LiquibaseDatabase) ValidationErrors
}

var (
	passwordEncryptorMu       sync.RWMutex
	databasePasswordEncryptor DatabasePasswordEncryptor
)

func SetDatabasePasswordEncryptor(encryptor DatabasePasswordEncryptor) {
	passwordEncryptorMu.Lock()
	defer passwordEncryptorMu.Unlock()
	databasePasswordEncryptor = encryptor
}

func getDatabasePasswordEncryptor() DatabasePasswordEncryptor {
	passwordEncryptorMu.RLock()
	defer passwordEncryptorMu.RUnlock()
	return databasePasswordEncryptor
}

const (
	selectUnencryptedPasswords = `
		SELECT id, schema_password
		FROM tenant_server_connections
		WHERE master_password_hash IS NULL
		   OR master_password_hash = ''`

	updatePassword = `
		UPDATE tenant_server_connections
		SET schema_password = ?,
		    master_password_hash = ?
		WHERE id = ?
		  AND (master_password_hash IS NULL OR master_password_hash = '')`
)

type TenantPasswordEncryptionTask struct{}

func NewTenantPasswordEncryptionTask() *TenantPasswordEncryptionTask {
	return &TenantPasswordEncryptionTask{}
}

func (t *TenantPasswordEncryptionTask) Execute(ctx context.Context, database LiquibaseDatabase) error {
	encryptor := getDatabasePasswordEncryptor()
	if encryptor == nil {
		return fmt.Errorf("DatabasePasswordEncryptor is not initialized")
	}

	if database == nil || database.GetConnection() == nil || database.GetConnection().UnderlyingDB() == nil {
		return fmt.Errorf("expected valid Liquibase SQL database connection")
	}

	db := database.GetConnection().UnderlyingDB()

	rows, err := db.QueryContext(ctx, selectUnencryptedPasswords)
	if err != nil {
		return fmt.Errorf("failed to query unencrypted tenant database passwords: %w", err)
	}
	defer rows.Close()

	updateStmt, err := db.PrepareContext(ctx, updatePassword)
	if err != nil {
		return fmt.Errorf("failed to prepare password update statement: %w", err)
	}
	defer updateStmt.Close()

	masterPasswordHash := encryptor.GetMasterPasswordHash()

	for rows.Next() {
		var id int64
		var schemaPassword sql.NullString

		if err := rows.Scan(&id, &schemaPassword); err != nil {
			return fmt.Errorf("failed to scan tenant password row: %w", err)
		}

		encryptedPassword, err := encryptor.Encrypt(schemaPassword.String)
		if err != nil {
			return fmt.Errorf("unexpected error while encrypting tenant database password for id %d: %w", id, err)
		}

		if _, err := updateStmt.ExecContext(ctx, encryptedPassword, masterPasswordHash, id); err != nil {
			return fmt.Errorf("failed to update encrypted tenant database password for id %d: %w", id, err)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to encrypt tenant database passwords: %w", err)
	}

	return nil
}

func (t *TenantPasswordEncryptionTask) GetConfirmationMessage() string {
	return "Tenant database passwords encrypted"
}

func (t *TenantPasswordEncryptionTask) SetUp() error {
	return nil
}

func (t *TenantPasswordEncryptionTask) Validate(database LiquibaseDatabase) ValidationErrors {
	var validationErrors ValidationErrors
	if getDatabasePasswordEncryptor() == nil {
		validationErrors.Errors = append(validationErrors.Errors, "DatabasePasswordEncryptor is not initialized")
	}
	return validationErrors
}
