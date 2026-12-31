# accounting

> **Deployable Microservice** · **Wave 2 — Core Ledger** · Default port: `:8080 (configurable via `ADDR`)`

Owns the General Ledger chart of accounts (`acc_gl_account`), balanced double-entry journal entries (`acc_gl_journal_entry`), GL accounting period closures (`acc_gl_closure`), financial activity account mappings (`acc_gl_financial_activity_account`), accounting rules (`acc_accounting_rule`, `acc_rule_tags`), product-to-GL mappings (`acc_product_mapping`), periodic accruals, provisioning entries, and investor accounting integration.

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 278 |
| Implemented Go files | 33 |
| Scaffold Go files (entrypoint placeholder) | 0 |
| Stub Go files (awaiting port) | 245 |
| SQL files (migrations + sqlc queries) | 7 |
| API resource files (planned) | 7 |
| Job / COB step files | 4 |
| Unique permission codes discovered | 1 |

## Source Fineract Modules Mapped Here

- fineract-accounting (182 files — GL accounts, journal entries, closures, financial activities, rules, product mappings, accruals, provisioning)
- fineract-investor (`investor/accounting` — external asset owner journal postings)
- fineract-provider / fineract-core / fineract-loan (`accounting/*`)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/accounting/accrual/` | 9 |
| `internal/accounting/closure/` | 28 |
| `internal/accounting/common/` | 8 |
| `internal/accounting/financialactivityaccount/` | 24 |
| `internal/accounting/glaccount/` | 39 |
| `internal/accounting/jobs/` | 2 |
| `internal/accounting/journalentry/` | 80 |
| `internal/accounting/productaccountmapping/` | 2 |
| `internal/accounting/producttoaccountmapping/` | 17 |
| `internal/accounting/provisioning/` | 25 |
| `internal/accounting/retainedearning/` | 2 |
| `internal/accounting/rule/` | 26 |
| `internal/accounting/trialbalance/` | 1 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/middleware.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/httpapi/server_test.go/` | 1 |
| `internal/investor/accounting/` | 1 |
| `internal/store/postgres/` | 9 |
| `db/queries/` + `internal/store/postgres/migrations/` | 7 `.sql` |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Service | 63 |
| Data DTO | 48 |
| Domain / Repo | 44 |
| Exception / Error | 33 |
| API Resource | 21 |
| Command Handler | 20 |
| Store / sqlc | 9 |
| Module / Utility | 8 |
| Validator / Serialization | 8 |
| Command | 6 |
| Mapper | 6 |
| Job / COB | 4 |
| HTTP API | 2 |
| Wiring / DI | 2 |
| Config | 1 |
| Constants | 1 |
| Entrypoint | 1 |
| HTTP Test | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT verification, exact errors, command/validation helpers).

**External / Cross-service integration:**
- PostgreSQL (`accounting` DB). Receives journal posting commands/events from `loan`, `savings-shares`, `account-transfer`, and `client-organisation` (teller cash).

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string. |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification (`IDENTITY_JWT_SECRET`, `JWT_SECRET` fallbacks). |
| `ADDR` | no | Listen address (default `:8080`). |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Preserve existing working slice (GL accounts, journal entries, closures, financial activity mappings, accounting rules, `001_init.sql`, integration tests).
- [ ] **2.** Implement `producttoaccountmapping` (`acc_product_mapping`) API, validators, and read/write services for loan, savings, share, and fixed/recurring deposit products.
- [ ] **3.** Implement `journalentry` remaining commands: `updateRunningBalance`, `defineOpeningBalance`, batch/system-generated postings for loans, savings, shares, and `investor/accounting`.
- [ ] **4.** Implement `accrual` execution (`executePeriodicAccrualAccounting`, `addPeriodicAccrualAccounting`) and `jobs/` running balance recalculation.
- [ ] **5.** Implement `provisioning` entries (create, recalculate, post journal entries, read reports/criteria mappings).
- [ ] **6.** Implement trial balance, retained earnings, and opening balance validation queries.
- [ ] **7.** Wire asynchronous journal entry consumer (idempotent event consumption from `loan`, `savings-shares`, `account-transfer` via `notifications-events` / Kafka).
- [ ] **8.** Port `internal/investor/accounting` bridge once `account-transfer`'s `investor` domain is ready.
- [ ] **9.** Add tests verifying exact decimal balance invariants, GL closure date blocking, concurrent running balance updates, and reversal idempotency.

## HTTP API Endpoints

### Currently Implemented Routes

- `GET /healthz`
- `GET /readyz`
- `GET /v1/glaccounts`
- `GET /v1/glaccounts/template`
- `POST /v1/glaccounts`
- `GET /v1/glaccounts/{glAccountId}`
- `PUT /v1/glaccounts/{glAccountId}`
- `DELETE /v1/glaccounts/{glAccountId}`
- `GET /v1/glclosures`
- `POST /v1/glclosures`
- `GET /v1/glclosures/{glClosureId}`
- `PUT /v1/glclosures/{glClosureId}`
- `DELETE /v1/glclosures/{glClosureId}`
- `GET /v1/financialactivityaccounts`
- `GET /v1/financialactivityaccounts/template`
- `POST /v1/financialactivityaccounts`
- `GET /v1/financialactivityaccounts/{mappingId}`
- `PUT /v1/financialactivityaccounts/{mappingId}`
- `DELETE /v1/financialactivityaccounts/{mappingId}`
- `GET /v1/accountingrules`
- `GET /v1/accountingrules/template`
- `POST /v1/accountingrules`
- `GET /v1/accountingrules/{accountingRuleId}`
- `PUT /v1/accountingrules/{accountingRuleId}`
- `DELETE /v1/accountingrules/{accountingRuleId}`
- `GET /v1/journalentries`
- `POST /v1/journalentries`
- `GET /v1/journalentries/{journalEntryId}`
- `POST /v1/journalentries/{transactionId}`

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/accounting/accrual/api/accrualaccountingapiresource.go` | `fineract-accounting/src/main/java/org/apache/fineract/accounting/accrual/api/AccrualAccountingApiResource.java` | `/v1/runaccruals` |
| `internal/accounting/closure/api/glclosuresapiresource.go` | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/api/GLClosuresApiResource.java` | `/v1/glclosures`, `{glClosureId}` |
| `internal/accounting/financialactivityaccount/api/financialactivityaccountsapiresource.go` | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/api/FinancialActivityAccountsApiResource.java` | `/v1/financialactivityaccounts`, `template`, `{mappingId}` |
| `internal/accounting/glaccount/api/glaccountsapiresource.go` | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/api/GLAccountsApiResource.java` | `/v1/glaccounts`, `template`, `{glAccountId}`, `downloadtemplate`, `uploadtemplate` |
| `internal/accounting/journalentry/api/journalentriesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/api/JournalEntriesApiResource.java` | `/v1/journalentries`, `{journalEntryId}`, `{transactionId}`, `provisioning`, `openingbalance`, `downloadtemplate` (+1 more) |
| `internal/accounting/provisioning/api/provisioningentriesapiresource.go` | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/api/ProvisioningEntriesApiResource.java` | `/v1/provisioningentries`, `{entryId}`, `entries` |
| `internal/accounting/rule/api/accountingruleapiresource.go` | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/api/AccountingRuleApiResource.java` | `/v1/accountingrules`, `template`, `{accountingRuleId}` |

## Database Tables & Migrations

### Already Migrated Tables

`m_office`, `m_appuser`, `m_currency`, `m_code`, `m_code_value`, `m_payment_type`, `m_payment_detail`, `acc_gl_account`, `acc_gl_closure`, `acc_gl_journal_entry`, `acc_gl_financial_activity_account`, `acc_accounting_rule`, `acc_rule_tags`, `acc_product_mapping`

### Existing SQL Files

- `db/queries/accountingrules.sql`
- `db/queries/financialactivityaccounts.sql`
- `db/queries/glaccounts.sql`
- `db/queries/glclosures.sql`
- `db/queries/journalentries.sql`
- `db/queries/support.sql`
- `internal/store/postgres/migrations/001_init.sql`

### Fineract Liquibase Tables to Review / Port (10 matched)

`acc_accounting_rule`, `acc_gl_account`, `acc_gl_closure`, `acc_gl_financial_activity_account`, `acc_gl_journal_entry`, `acc_gl_journal_entry_annual_summary`, `acc_product_mapping`, `acc_rule_tags`, `m_loanproduct_provisioning_entry`, `m_loanproduct_provisioning_mapping`

## Permissions Discovered (1)

`CREATE_JOURNAL_ENTRY`

## Background Jobs & COB Business Steps (4)

| Go File | Java Source |
| --- | --- |
| `internal/accounting/glaccount/jobs/updatetrialbalancedetails/updatetrialbalancedetailsconfig.go` | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/jobs/updatetrialbalancedetails/UpdateTrialBalanceDetailsConfig.java` |
| `internal/accounting/glaccount/jobs/updatetrialbalancedetails/updatetrialbalancedetailstasklet.go` | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/jobs/updatetrialbalancedetails/UpdateTrialBalanceDetailsTasklet.java` |
| `internal/accounting/jobs/accountrunningbalanceupdate/accountrunningbalanceupdateconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/accounting/jobs/accountrunningbalanceupdate/AccountRunningBalanceUpdateConfig.java` |
| `internal/accounting/jobs/accountrunningbalanceupdate/accountrunningbalanceupdatetasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/accounting/jobs/accountrunningbalanceupdate/AccountRunningBalanceUpdateTasklet.java` |

## Notes & Scope Guidance

Keep all debit/credit comparisons in exact decimal arithmetic (never `float64`). `m_office`, `m_appuser`, `m_currency`, `m_code`, `m_code_value`, `m_payment_type`, and `m_payment_detail` currently exist as minimal support tables in `001_init.sql`.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (278 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `cmd/server/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `main.go` | implemented | Entrypoint | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/accounting/accrual/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accrualaccountingapiresource.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/accrual/api/AccrualAccountingApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `accrualaccountingapiresourceswagger.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/accrual/api/AccrualAccountingApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `accrualaccountingconstants.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/accrual/api/AccrualAccountingConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/accounting/accrual/handler/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `executeperiodicaccrualcommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/accrual/handler/ExecutePeriodicAccrualCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/accounting/accrual/request/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accrualaccountrequest.go` | stub | Module / Utility | `fineract-accounting/src/main/java/org/apache/fineract/accounting/accrual/request/AccrualAccountRequest.java` | Translate Java class logic to idiomatic Go |

### `internal/accounting/accrual/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accrualaccountingdatavalidator.go` | stub | Validator / Serialization | `fineract-accounting/src/main/java/org/apache/fineract/accounting/accrual/serialization/AccrualAccountingDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/accounting/accrual/service/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accrualaccountingwriteplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/accrual/service/AccrualAccountingWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accrualaccountingwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/accrual/service/AccrualAccountingWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/accounting/accrual/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingaccrualconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/accounting/accrual/starter/AccountingAccrualConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/accounting/closure/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glclosuresapiresource.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/api/GLClosuresApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `glclosuresapiresourceswagger.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/api/GLClosuresApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/accounting/closure/command/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glclosurecreatecommand.go` | stub | Command | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/command/GLClosureCreateCommand.java` | Define Go command struct & JSON parsing |
| `glclosuredeletecommand.go` | stub | Command | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/command/GLClosureDeleteCommand.java` | Define Go command struct & JSON parsing |
| `glclosureupdatecommand.go` | stub | Command | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/command/GLClosureUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/accounting/closure/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glclosurecreaterequest.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/data/GLClosureCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `glclosurecreateresponse.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/data/GLClosureCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `glclosuredata.go` | implemented | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/data/GLClosureData.java` | Implemented (maintain & expand to full Fineract parity) |
| `glclosuredeleterequest.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/data/GLClosureDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `glclosuredeleteresponse.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/data/GLClosureDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `glclosureupdaterequest.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/data/GLClosureUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `glclosureupdateresponse.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/data/GLClosureUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/closure/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glclosure.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/domain/GLClosure.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `glclosureprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/domain/GLClosureProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `glclosurerepository.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/domain/GLClosureRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/closure/exception/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `errors.go` | implemented | Exception / Error | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `glclosureduplicateexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/exception/GLClosureDuplicateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glclosureinvaliddeleteexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/exception/GLClosureInvalidDeleteException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glclosureinvalidexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/exception/GLClosureInvalidException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glclosurenotfoundexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/exception/GLClosureNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/accounting/closure/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glclosurecreatecommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/handler/GLClosureCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `glclosuredeletecommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/handler/GLClosureDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `glclosureupdatecommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/handler/GLClosureUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/accounting/closure/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glclosurereadplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/service/GLClosureReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glclosurereadplatformserviceimpl.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/service/GLClosureReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glclosureservice.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `glclosurewriteplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/service/GLClosureWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glclosurewriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/closure/service/GLClosureWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/common/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingconstants.go` | implemented | Constants | `fineract-core/src/main/java/org/apache/fineract/accounting/common/AccountingConstants.java` | Implemented (maintain & expand to full Fineract parity) |
| `accountingdropdownreadplatformservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/accounting/common/AccountingDropdownReadPlatformService.java` | Translate Java class logic to idiomatic Go |
| `accountingdropdownreadplatformserviceimpl.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/accounting/common/AccountingDropdownReadPlatformServiceImpl.java` | Translate Java class logic to idiomatic Go |
| `accountingenumerations.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/accounting/common/AccountingEnumerations.java` | Translate Java class logic to idiomatic Go |
| `accountingruletype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/accounting/common/AccountingRuleType.java` | Translate Java class logic to idiomatic Go |
| `accountingvalidations.go` | stub | Module / Utility | `fineract-accounting/src/main/java/org/apache/fineract/accounting/common/AccountingValidations.java` | Translate Java class logic to idiomatic Go |
| `data.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `savingsinterestpostinglegs.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/accounting/common/SavingsInterestPostingLegs.java` | Translate Java class logic to idiomatic Go |

### `internal/accounting/financialactivityaccount/api/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `financialactivityaccountsapiresource.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/api/FinancialActivityAccountsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `financialactivityaccountsapiresourceswagger.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/api/FinancialActivityAccountsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `financialactivityaccountsconstants.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/api/FinancialActivityAccountsConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `financialactivityaccountsjsoninputparams.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/api/FinancialActivityAccountsJsonInputParams.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/accounting/financialactivityaccount/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `financialactivityaccountdata.go` | implemented | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/data/FinancialActivityAccountData.java` | Implemented (maintain & expand to full Fineract parity) |
| `financialactivitydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/accounting/financialactivityaccount/data/FinancialActivityData.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/financialactivityaccount/data/request/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `financialactivityaccrequest.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/data/request/FinancialActivityAccRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/financialactivityaccount/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `financialactivityaccount.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/domain/FinancialActivityAccount.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `financialactivityaccountprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/domain/FinancialActivityAccountProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `financialactivityaccountrepository.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/domain/FinancialActivityAccountRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `financialactivityaccountrepositorywrapper.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/domain/FinancialActivityAccountRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/financialactivityaccount/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `duplicatefinancialactivityaccountfoundexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/exception/DuplicateFinancialActivityAccountFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `errors.go` | implemented | Exception / Error | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `financialactivityaccountinvalidexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/exception/FinancialActivityAccountInvalidException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `financialactivityaccountnotfoundexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/exception/FinancialActivityAccountNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/accounting/financialactivityaccount/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createfinancialactivityaccounthandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/handler/CreateFinancialActivityAccountHandler.java` | Implement permission check & dispatch to write service |
| `deletefinancialactivityaccountcommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/handler/DeleteFinancialActivityAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatefinancialactivityaccountcommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/handler/UpdateFinancialActivityAccountCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/accounting/financialactivityaccount/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `financialactivityaccountdatavalidator.go` | stub | Validator / Serialization | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/serialization/FinancialActivityAccountDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/accounting/financialactivityaccount/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `financialactivityaccountreadplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/service/FinancialActivityAccountReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `financialactivityaccountreadplatformserviceimpl.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/service/FinancialActivityAccountReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `financialactivityaccountservice.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `financialactivityaccountwriteplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/service/FinancialActivityAccountWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `financialactivityaccountwriteplatformserviceimpl.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/financialactivityaccount/service/FinancialActivityAccountWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/accounting/glaccount/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glaccountjsoninputparams.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/api/GLAccountJsonInputParams.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `glaccountsapiresource.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/api/GLAccountsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `glaccountsapiresourceswagger.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/api/GLAccountsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/accounting/glaccount/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glaccountcommand.go` | implemented | Command | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/command/GLAccountCommand.java` | Implemented (maintain & expand to full Fineract parity) |

### `internal/accounting/glaccount/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glaccountdata.go` | implemented | Data DTO | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/data/GLAccountData.java` | Implemented (maintain & expand to full Fineract parity) |
| `glaccountdataforlookup.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/data/GLAccountDataForLookup.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/glaccount/domain/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glaccount.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/domain/GLAccount.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `glaccountlookupprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/domain/GLAccountLookupProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `glaccountprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/domain/GLAccountProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `glaccountrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/domain/GLAccountRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `glaccountrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/domain/GLAccountRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `glaccounttype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/domain/GLAccountType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `glaccountusage.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/domain/GLAccountUsage.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `trialbalance.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/domain/TrialBalance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `trialbalancerepository.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/domain/TrialBalanceRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `trialbalancerepositorywrapper.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/domain/TrialBalanceRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/glaccount/exception/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `errors.go` | implemented | Exception / Error | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `glaccountdisableexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/exception/GLAccountDisableException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glaccountduplicateexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/exception/GLAccountDuplicateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glaccountinvalidclassificationexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/exception/GLAccountInvalidClassificationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glaccountinvaliddeleteexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/exception/GLAccountInvalidDeleteException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glaccountinvalidparentexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/exception/GLAccountInvalidParentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glaccountinvalidupdateexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/exception/GLAccountInvalidUpdateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `glaccountnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/exception/GLAccountNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidparentglaccountheadexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/exception/InvalidParentGLAccountHeadException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/accounting/glaccount/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createglaccountcommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/handler/CreateGLAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteglaccountcommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/handler/DeleteGLAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateglaccountcommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/handler/UpdateGLAccountCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/accounting/glaccount/jobs/updatetrialbalancedetails/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `updatetrialbalancedetailsconfig.go` | stub | Job / COB | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/jobs/updatetrialbalancedetails/UpdateTrialBalanceDetailsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updatetrialbalancedetailstasklet.go` | stub | Job / COB | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/jobs/updatetrialbalancedetails/UpdateTrialBalanceDetailsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/accounting/glaccount/mapper/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glaccountmapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/mapper/GlAccountMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `glaccounttypemapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/mapper/GlAccountTypeMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `glaccountusagemapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/accounting/glaccount/mapper/GlAccountUsageMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/accounting/glaccount/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glaccountcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/serialization/GLAccountCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/accounting/glaccount/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `glaccountreadplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/service/GLAccountReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glaccountreadplatformserviceimpl.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/service/GLAccountReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glaccountservice.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `glaccountwriteplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/service/GLAccountWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glaccountwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/glaccount/service/GLAccountWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/jobs/accountrunningbalanceupdate/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountrunningbalanceupdateconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/accounting/jobs/accountrunningbalanceupdate/AccountRunningBalanceUpdateConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `accountrunningbalanceupdatetasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/accounting/jobs/accountrunningbalanceupdate/AccountRunningBalanceUpdateTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/accounting/journalentry/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentrymapper.go` | stub | Mapper | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/JournalEntryMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/accounting/journalentry/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentriesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/api/JournalEntriesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `journalentriesapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/api/JournalEntriesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `journalentryjsoninputparams.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/api/JournalEntryJsonInputParams.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/accounting/journalentry/command/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentrycommand.go` | implemented | Command | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/command/JournalEntryCommand.java` | Implemented (maintain & expand to full Fineract parity) |
| `singledebitorcreditentrycommand.go` | stub | Command | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/command/SingleDebitOrCreditEntryCommand.java` | Define Go command struct & JSON parsing |

### `internal/accounting/journalentry/data/` (29 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingbridgedatadto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/AccountingBridgeDataDTO.java` | Port response/template struct with `encoding/json` tags |
| `accountingbridgeloantransactiondto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/AccountingBridgeLoanTransactionDTO.java` | Port response/template struct with `encoding/json` tags |
| `advancedmappingtdto.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/accounting/journalentry/data/AdvancedMappingtDTO.java` | Port response/template struct with `encoding/json` tags |
| `chargepaymentdto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/ChargePaymentDTO.java` | Port response/template struct with `encoding/json` tags |
| `chargetaxdetaildto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/ChargeTaxDetailDTO.java` | Port response/template struct with `encoding/json` tags |
| `chargetaxpaymentdto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/ChargeTaxPaymentDTO.java` | Port response/template struct with `encoding/json` tags |
| `clientchargepaymentdto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/ClientChargePaymentDTO.java` | Port response/template struct with `encoding/json` tags |
| `clienttransactiondto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/ClientTransactionDTO.java` | Port response/template struct with `encoding/json` tags |
| `creditdebit.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/CreditDebit.java` | Port response/template struct with `encoding/json` tags |
| `glaccountbalanceholder.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/GLAccountBalanceHolder.java` | Port response/template struct with `encoding/json` tags |
| `journalentryassociationparametersdata.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/JournalEntryAssociationParametersData.java` | Port response/template struct with `encoding/json` tags |
| `journalentrydata.go` | implemented | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/JournalEntryData.java` | Implemented (maintain & expand to full Fineract parity) |
| `journalentrydatavalidator.go` | stub | Validator / Serialization | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/JournalEntryDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `journalentrysource.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/JournalEntrySource.java` | Port response/template struct with `encoding/json` tags |
| `loanchargedto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/LoanChargeDTO.java` | Port response/template struct with `encoding/json` tags |
| `loanchargepaidbydto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/LoanChargePaidByDTO.java` | Port response/template struct with `encoding/json` tags |
| `loandto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/LoanDTO.java` | Port response/template struct with `encoding/json` tags |
| `loantransactiondto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/LoanTransactionDTO.java` | Port response/template struct with `encoding/json` tags |
| `loantransactiontypedto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/LoanTransactionTypeDTO.java` | Port response/template struct with `encoding/json` tags |
| `officeaccountopeningbalance.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/data/OfficeAccountOpeningBalance.java` | Port response/template struct with `encoding/json` tags |
| `officeopeningbalancesdata.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/OfficeOpeningBalancesData.java` | Port response/template struct with `encoding/json` tags |
| `savingsdto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/SavingsDTO.java` | Port response/template struct with `encoding/json` tags |
| `savingstransactiondto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/SavingsTransactionDTO.java` | Port response/template struct with `encoding/json` tags |
| `shareaccounttransactiontypedto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/ShareAccountTransactionTypeDTO.java` | Port response/template struct with `encoding/json` tags |
| `sharesdto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/SharesDTO.java` | Port response/template struct with `encoding/json` tags |
| `sharestransactiondto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/SharesTransactionDTO.java` | Port response/template struct with `encoding/json` tags |
| `taxpaymentdto.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/TaxPaymentDTO.java` | Port response/template struct with `encoding/json` tags |
| `transactiondetaildata.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/TransactionDetailData.java` | Port response/template struct with `encoding/json` tags |
| `transactiontypeenumdata.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/data/TransactionTypeEnumData.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/journalentry/domain/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentry.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/domain/JournalEntry.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `journalentryrepository.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/domain/JournalEntryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `journalentrytype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/accounting/journalentry/domain/JournalEntryType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `officeaccountopeningbalanceprojection.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/domain/OfficeAccountOpeningBalanceProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `officeopeningbalance.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/domain/OfficeOpeningBalance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `officeopeningbalanceprojection.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/domain/OfficeOpeningBalanceProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/journalentry/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `errors.go` | implemented | Exception / Error | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `journalentriesnotfoundexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/exception/JournalEntriesNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `journalentryinvalidexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/exception/JournalEntryInvalidException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `journalentryruntimeexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/exception/JournalEntryRuntimeException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/accounting/journalentry/handler/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createjournalentrycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/handler/CreateJournalEntryCommandHandler.java` | Implement permission check & dispatch to write service |
| `defineopeningbalancecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/handler/DefineOpeningBalanceCommandHandler.java` | Implement permission check & dispatch to write service |
| `reversejournalentrycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/handler/ReverseJournalEntryCommandHandler.java` | Implement permission check & dispatch to write service |
| `updaterunningbalancecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/handler/UpdateRunningBalanceCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/accounting/journalentry/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentrycommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/serialization/JournalEntryCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/accounting/journalentry/service/` (30 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingprocessorforclienttransactions.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorForClientTransactions.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingprocessorforloan.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorForLoan.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingprocessorforloanfactory.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorForLoanFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingprocessorforsavings.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorForSavings.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingprocessorforsavingsfactory.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorForSavingsFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingprocessorforshares.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorForShares.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingprocessorforsharesfactory.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorForSharesFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingprocessorhelper.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingprocessorhelperimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccountingProcessorHelperImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accrualbasedaccountingprocessorforloan.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccrualBasedAccountingProcessorForLoan.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accrualbasedaccountingprocessorforsavings.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccrualBasedAccountingProcessorForSavings.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accrualwithdeferredrevenueamortizationaccountingprocessorforworkingcapitalloan.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/AccrualWithDeferredRevenueAmortizationAccountingProcessorForWorkingCapitalLoan.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `cashbasedaccountingprocessorforclienttransactions.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/CashBasedAccountingProcessorForClientTransactions.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `cashbasedaccountingprocessorforloan.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/CashBasedAccountingProcessorForLoan.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `cashbasedaccountingprocessorforsavings.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/CashBasedAccountingProcessorForSavings.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `cashbasedaccountingprocessorforshares.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/CashBasedAccountingProcessorForShares.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalownerjournalentrywriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/ExternalOwnerJournalEntryWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalownerjournalentrywriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/ExternalOwnerJournalEntryWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `journalamountholder.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/service/JournalAmountHolder.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `journalentryreadplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/service/JournalEntryReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `journalentryreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/JournalEntryReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `journalentryrunningbalanceupdateservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/service/JournalEntryRunningBalanceUpdateService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `journalentryrunningbalanceupdateserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/JournalEntryRunningBalanceUpdateServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `journalentryservice.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `journalentrytransactionidgenerator.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/service/JournalEntryTransactionIdGenerator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `journalentrywriteplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/service/JournalEntryWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `journalentrywriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/JournalEntryWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancommonaccountinghelper.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/journalentry/service/LoanCommonAccountingHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisionjournalentrywriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/ProvisionJournalEntryWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisionjournalentrywriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/journalentry/service/ProvisionJournalEntryWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/accounting/productaccountmapping/service/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproducttoglaccountmappinghelper.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/accounting/productaccountmapping/service/LoanProductToGLAccountMappingHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `producttoglaccountmappingwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/accounting/productaccountmapping/service/ProductToGLAccountMappingWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/accounting/producttoaccountmapping/data/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `advancedmappingtoexpenseaccountdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/data/AdvancedMappingToExpenseAccountData.java` | Port response/template struct with `encoding/json` tags |
| `chargetoglaccountmapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/data/ChargeToGLAccountMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `classificationtoglaccountdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/data/ClassificationToGLAccountData.java` | Port response/template struct with `encoding/json` tags |
| `paymenttypetoglaccountmapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/data/PaymentTypeToGLAccountMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/accounting/producttoaccountmapping/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `producttoglaccountmapping.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/domain/ProductToGLAccountMapping.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `producttoglaccountmappingrepository.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/domain/ProductToGLAccountMappingRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/producttoaccountmapping/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `producttoglaccountmappinginvalidexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/exception/ProductToGLAccountMappingInvalidException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `producttoglaccountmappingnotfoundexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/exception/ProductToGLAccountMappingNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/accounting/producttoaccountmapping/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `producttoglaccountmappingfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/serialization/ProductToGLAccountMappingFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/accounting/producttoaccountmapping/service/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingchargereadservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/service/AccountingChargeReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `producttoglaccountmappinghelper.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/service/ProductToGLAccountMappingHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `producttoglaccountmappingreadplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/service/ProductToGLAccountMappingReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `producttoglaccountmappingreadplatformserviceimpl.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/service/ProductToGLAccountMappingReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `producttoglaccountmappingwriteplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/service/ProductToGLAccountMappingWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsproducttoglaccountmappinghelper.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/service/SavingsProductToGLAccountMappingHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproducttoglaccountmappinghelper.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/service/ShareProductToGLAccountMappingHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanproductadvancedaccountingreadhelper.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/producttoaccountmapping/service/WorkingCapitalLoanProductAdvancedAccountingReadHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/accounting/provisioning/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningentriesapiresource.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/api/ProvisioningEntriesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `provisioningentriesapiresourceswagger.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/api/ProvisioningEntriesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/accounting/provisioning/constant/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningentriesapiconstants.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/constant/ProvisioningEntriesApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/accounting/provisioning/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproductprovisioningentrydata.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/data/LoanProductProvisioningEntryData.java` | Port response/template struct with `encoding/json` tags |
| `provisioningentrydata.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/data/ProvisioningEntryData.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/provisioning/data/request/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisionentryrequest.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/data/request/ProvisionEntryRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/provisioning/domain/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproductprovisioningdataprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/domain/LoanProductProvisioningDataProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductprovisioningentry.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/accounting/provisioning/domain/LoanProductProvisioningEntry.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductprovisioningentryprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/domain/LoanProductProvisioningEntryProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningentry.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/accounting/provisioning/domain/ProvisioningEntry.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningentryiddateprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/domain/ProvisioningEntryIdDateProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningentryprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/domain/ProvisioningEntryProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningentryrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/accounting/provisioning/domain/ProvisioningEntryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/provisioning/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `noprovisioningcriteriadefinitionfound.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/exception/NoProvisioningCriteriaDefinitionFound.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `provisioningentryalreadycreatedexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/exception/ProvisioningEntryAlreadyCreatedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `provisioningentrynotfoundexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/exception/ProvisioningEntryNotfoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `provisioningjournalentriescannotbecreatedexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/exception/ProvisioningJournalEntriesCannotbeCreatedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/accounting/provisioning/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createprovisioningentriesrequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/accounting/provisioning/handler/CreateProvisioningEntriesRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `createprovisioningjournalentriesrequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/accounting/provisioning/handler/CreateProvisioningJournalEntriesRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `recreateprovisioningentryrequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/accounting/provisioning/handler/ReCreateProvisioningEntryRequestCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/accounting/provisioning/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningentriesdefinitionjsondeserializer.go` | stub | Validator / Serialization | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/serialization/ProvisioningEntriesDefinitionJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/accounting/provisioning/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningentriesreadplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/service/ProvisioningEntriesReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningentriesreadplatformserviceimpl.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/provisioning/service/ProvisioningEntriesReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningentrieswriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/accounting/provisioning/service/ProvisioningEntriesWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningentrieswriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/accounting/provisioning/service/ProvisioningEntriesWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/retainedearning/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountgljournalentryannualsummary.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/retainedearning/domain/AccountGLJournalEntryAnnualSummary.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountgljournalentryannualsummaryrepository.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/retainedearning/domain/AccountGLJournalEntryAnnualSummaryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/rule/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingruleapiresource.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/api/AccountingRuleApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `accountingruleapiresourceswagger.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/api/AccountingRuleApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `accountingrulejsoninputparams.go` | stub | API Resource | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/api/AccountingRuleJsonInputParams.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/accounting/rule/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingruledata.go` | implemented | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/data/AccountingRuleData.java` | Implemented (maintain & expand to full Fineract parity) |
| `accountingtagruledata.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/data/AccountingTagRuleData.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/rule/data/request/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountrulerequest.go` | stub | Data DTO | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/data/request/AccountRuleRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/accounting/rule/domain/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingrule.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/domain/AccountingRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountingruleprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/domain/AccountingRuleProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountingrulerepository.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/domain/AccountingRuleRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountingrulerepositorywrapper.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/domain/AccountingRuleRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountingtagrule.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/domain/AccountingTagRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountingtagruleprojection.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/domain/AccountingTagRuleProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/rule/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingruledataexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/exception/AccountingRuleDataException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `accountingruleduplicateexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/exception/AccountingRuleDuplicateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `accountingrulenotfoundexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/exception/AccountingRuleNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `errors.go` | implemented | Exception / Error | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/accounting/rule/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createaccountingrulecommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/handler/CreateAccountingRuleCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteaccountingrulecommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/handler/DeleteAccountingRuleCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateaccountingrulecommandhandler.go` | stub | Command Handler | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/handler/UpdateAccountingRuleCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/accounting/rule/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingrulecommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/serialization/AccountingRuleCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/accounting/rule/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingrulereadplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/service/AccountingRuleReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingrulereadplatformserviceimpl.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/service/AccountingRuleReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingruleservice.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `accountingrulewriteplatformservice.go` | stub | Service | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/service/AccountingRuleWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountingrulewriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/service/AccountingRuleWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/accounting/rule/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingruleconfiguration.go` | stub | Wiring / DI | `fineract-accounting/src/main/java/org/apache/fineract/accounting/rule/starter/AccountingRuleConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/accounting/trialbalance/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `trialbalancenotfoundexception.go` | stub | Exception / Error | `fineract-accounting/src/main/java/org/apache/fineract/accounting/trialbalance/exception/TrialBalanceNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/config/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `config.go` | implemented | Config | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/httpapi/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `middleware.go` | implemented | HTTP API | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `server.go` | implemented | HTTP API | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `server_test.go` | implemented | HTTP Test | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/investor/accounting/journalentry/service/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `investoraccountinghelper.go` | stub | Service | `fineract-investor/src/main/java/org/apache/fineract/investor/accounting/journalentry/service/InvestorAccountingHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/store/postgres/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingrules.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `db.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `financialactivityaccounts.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `glaccounts.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `glclosures.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `journalentries.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `models.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `store.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `support.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

