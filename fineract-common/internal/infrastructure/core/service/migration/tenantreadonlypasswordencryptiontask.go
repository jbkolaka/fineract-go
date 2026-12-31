package migration

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	selectReadOnlyPasswords = `
		SELECT id, readonly_schema_password
		FROM tenant_server_connections
		WHERE readonly_schema_password IS NOT NULL
		  AND readonly_schema_password <> ''`

	updateReadOnlyPassword = `
		UPDATE tenant_server_connections
		SET readonly_schema_password = ?,
		    master_password_hash = ?
		WHERE id = ?
		  AND readonly_schema_password IS NOT NULL
		  AND readonly_schema_password <> ''`
)

type TenantReadOnlyPasswordEncryptionTask struct{}

func NewTenantReadOnlyPasswordEncryptionTask() *TenantReadOnlyPasswordEncryptionTask {
	return &TenantReadOnlyPasswordEncryptionTask{}
}

func (t *TenantReadOnlyPasswordEncryptionTask) Execute(ctx context.Context, database LiquibaseDatabase) error {
	encryptor := getDatabasePasswordEncryptor()
	if encryptor == nil {
		return fmt.Errorf("DatabasePasswordEncryptor is not initialized")
	}

	if database == nil || database.GetConnection() == nil || database.GetConnection().UnderlyingDB() == nil {
		return fmt.Errorf("expected valid Liquibase SQL database connection")
	}

	db := database.GetConnection().UnderlyingDB()

	rows, err := db.QueryContext(ctx, selectReadOnlyPasswords)
	if err != nil {
		return fmt.Errorf("failed to query tenant read-only database passwords: %w", err)
	}
	defer rows.Close()

	updateStmt, err := db.PrepareContext(ctx, updateReadOnlyPassword)
	if err != nil {
		return fmt.Errorf("failed to prepare read-only password update statement: %w", err)
	}
	defer updateStmt.Close()

	masterPasswordHash := encryptor.GetMasterPasswordHash()

	for rows.Next() {
		var id int64
		var readOnlySchemaPassword sql.NullString

		if err := rows.Scan(&id, &readOnlySchemaPassword); err != nil {
			return fmt.Errorf("failed to scan tenant read-only password row: %w", err)
		}

		encryptedPassword, err := encryptor.Encrypt(readOnlySchemaPassword.String)
		if err != nil {
			return fmt.Errorf("unexpected error while encrypting tenant read-only database password for id %d: %w", id, err)
		}

		if _, err := updateStmt.ExecContext(ctx, encryptedPassword, masterPasswordHash, id); err != nil {
			return fmt.Errorf("failed to update encrypted tenant read-only database password for id %d: %w", id, err)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to encrypt tenant read-only database passwords: %w", err)
	}

	return nil
}

func (t *TenantReadOnlyPasswordEncryptionTask) GetConfirmationMessage() string {
	return "Tenant read-only database passwords encrypted"
}

func (t *TenantReadOnlyPasswordEncryptionTask) SetUp() error {
	return nil
}

func (t *TenantReadOnlyPasswordEncryptionTask) Validate(database LiquibaseDatabase) ValidationErrors {
	var validationErrors ValidationErrors
	if getDatabasePasswordEncryptor() == nil {
		validationErrors.Errors = append(validationErrors.Errors, "DatabasePasswordEncryptor is not initialized")
	}
	return validationErrors
}
