# charges-pricing

> **Deployable Microservice (skeleton)** · **Wave 2 — Reference & Pricing** · Default port: `:8080 (configurable via `ADDR`)`

Owns charges & fees (`m_charge`), interest/floating rates (`m_rate`, `m_floating_rates`), tax components & tax groups (`m_tax_component`, `m_tax_group`), and payment types (`m_payment_type`).

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 196 |
| Implemented Go files | 0 |
| Scaffold Go files (entrypoint placeholder) | 1 |
| Stub Go files (awaiting port) | 195 |
| SQL files (migrations + sqlc queries) | 0 |
| API resource files (planned) | 6 |
| Job / COB step files | 0 |
| Unique permission codes discovered | 0 |

## Source Fineract Modules Mapped Here

- fineract-charge (56 files — charges CRUD, calculation types, time types, exceptions, validators)
- fineract-rates (29 files — rates module)
- fineract-tax (29 files — tax components & tax groups)
- fineract-provider (`portfolio/floatingrates`, `portfolio/paymenttype`, `portfolio/paymentdetail`)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/portfolio/charge/` | 69 |
| `internal/portfolio/floatingrates/` | 29 |
| `internal/portfolio/paymentdetail/` | 8 |
| `internal/portfolio/paymenttype/` | 24 |
| `internal/portfolio/portfolioproducttype.go/` | 1 |
| `internal/portfolio/rate/` | 19 |
| `internal/portfolio/tax/` | 41 |
| `internal/portfolio/transactionentrytype.go/` | 1 |
| `internal/store/postgres/` | 1 |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Service | 36 |
| Domain / Repo | 35 |
| Data DTO | 31 |
| Exception / Error | 24 |
| Command Handler | 14 |
| API Resource | 12 |
| Module / Utility | 12 |
| Command | 8 |
| Validator / Serialization | 8 |
| Wiring / DI | 6 |
| Mapper | 5 |
| Config | 1 |
| Constants | 1 |
| Entrypoint | 1 |
| HTTP API | 1 |
| Store / sqlc | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT verification, validation, errors, enums).

**External / Cross-service integration:**
- PostgreSQL (`charges_pricing` DB). Consumed by `loan`, `savings-shares`, `accounting`, and `account-transfer` for charge/fee calculation, tax splits, floating rate lookup, and payment type validation.

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string (to be wired in `internal/config`). |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification. |
| `ADDR` | no | Listen address (default `:8080`). |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Wire `cmd/server/main.go`, `internal/config/config.go`, `internal/httpapi/server.go`, `internal/store/postgres/store.go`, and `sqlc.yaml` following `accounting`/`client-organisation` conventions.
- [ ] **2.** Port Liquibase schema migrations for `m_charge`, `m_tax_component`, `m_tax_component_history`, `m_tax_group`, `m_tax_group_mappings`, `m_rate`, `m_floating_rates`, `m_floating_rates_periods`, `m_payment_type`, `m_payment_detail`.
- [ ] **3.** Create `db/queries/*.sql` and run `sqlc generate`.
- [ ] **4.** Port `portfolio/charge` (domain enums: applies-to, calculation type, time type, payment mode; validators; read/write services; handlers).
- [ ] **5.** Port `portfolio/tax` (tax component & tax group CRUD, date-effective percentage history, charge linkage).
- [ ] **6.** Port `portfolio/rate` and `portfolio/floatingrates` (base lending rate, differential rates, effective date periods, validation).
- [ ] **7.** Port `portfolio/paymenttype` and `portfolio/paymentdetail` (cash/bank/cheque metadata, ordering, cash flags).
- [ ] **8.** Expose `/v1/charges`, `/v1/taxes/component`, `/v1/taxes/group`, `/v1/rates`, `/v1/floatingrates`, `/v1/paymenttypes` + `/healthz` & `/readyz`.
- [ ] **9.** Add unit tests for exact decimal charge/tax calculation rules and integration tests against PostgreSQL.

## HTTP API Endpoints

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/portfolio/charge/api/chargesapiresource.go` | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/api/ChargesApiResource.java` | `/v1/charges`, `{chargeId}`, `template` |
| `internal/portfolio/floatingrates/api/floatingratesapiresource.go` | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/api/FloatingRatesApiResource.java` | `/v1/floatingrates`, `{floatingRateId}` |
| `internal/portfolio/paymenttype/api/paymenttypeapiresource.go` | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/api/PaymentTypeApiResource.java` | `/v1/paymenttypes`, `{paymentTypeId}` |
| `internal/portfolio/rate/api/rateapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/api/RateApiResource.java` | `/v1/rates`, `{rateId}` |
| `internal/portfolio/tax/api/taxcomponentapiresource.go` | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/api/TaxComponentApiResource.java` | `/v1/taxes/component`, `{taxComponentId}`, `template` |
| `internal/portfolio/tax/api/taxgroupapiresource.go` | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/api/TaxGroupApiResource.java` | `/v1/taxes/group`, `{taxGroupId}`, `template` |

## Database Tables & Migrations

### Fineract Liquibase Tables to Review / Port (10 matched)

`m_charge`, `m_floating_rates`, `m_floating_rates_periods`, `m_payment_detail`, `m_payment_type`, `m_rate`, `m_tax_component`, `m_tax_component_history`, `m_tax_group`, `m_tax_group_mappings`

## Notes & Scope Guidance

Currently a complete skeleton (0 implemented domain files). Implementing this in Wave 2 unblocks full charge/tax/floating-rate support in `loan` and `savings-shares`.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (196 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `cmd/server/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `main.go` | scaffold | Entrypoint | — (Go-native) | Wire DB pool, config, routes, graceful shutdown |

### `internal/config/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `config.go` | stub | Config | — (Go-native) | Load and validate env vars (`DATABASE_URL`, JWT secret, `ADDR`) |

### `internal/httpapi/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `server.go` | stub | HTTP API | — (Go-native) | Register `net/http` routes, JWT auth middleware, RBAC checks, error mapper |

### `internal/portfolio/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `portfolioproducttype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/PortfolioProductType.java` | Translate Java class logic to idiomatic Go |
| `transactionentrytype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/TransactionEntryType.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/charge/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargesapiconstants.go` | stub | API Resource | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/api/ChargesApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `chargesapiresource.go` | stub | API Resource | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/api/ChargesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/charge/command/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargecreatecommand.go` | stub | Command | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/command/ChargeCreateCommand.java` | Define Go command struct & JSON parsing |
| `chargedeletecommand.go` | stub | Command | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/command/ChargeDeleteCommand.java` | Define Go command struct & JSON parsing |
| `chargeupdatecommand.go` | stub | Command | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/command/ChargeUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/charge/data/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargecreaterequest.go` | stub | Data DTO | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/data/ChargeCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `chargecreateresponse.go` | stub | Data DTO | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/data/ChargeCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `chargedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/data/ChargeData.java` | Port response/template struct with `encoding/json` tags |
| `chargedeleterequest.go` | stub | Data DTO | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/data/ChargeDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `chargedeleteresponse.go` | stub | Data DTO | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/data/ChargeDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `chargesummarydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/data/ChargeSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `chargeupdaterequest.go` | stub | Data DTO | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/data/ChargeUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `chargeupdateresponse.go` | stub | Data DTO | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/data/ChargeUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/charge/domain/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `charge.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/Charge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargeamortizationcalculationtype.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeAmortizationCalculationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargeamortizationincometype.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeAmortizationIncomeType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargeamortizationperiodtype.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeAmortizationPeriodType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargeappliesto.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeAppliesTo.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargecalculationtype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeCalculationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargecalculationtypeconverter.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeCalculationTypeConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargepaymentmode.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargePaymentMode.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargepaymentmodeconverter.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargePaymentModeConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargerepository.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargerepositorywrapper.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargetimetype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeTimeType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargetimetypeconverter.go` | stub | Domain / Repo | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/domain/ChargeTimeTypeConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/charge/exception/` (18 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargecannotbeappliedtoexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/exception/ChargeCannotBeAppliedToException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `chargecannotbedeletedexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/ChargeCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `chargecannotbeupdatedexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/ChargeCannotBeUpdatedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `chargedueatdisbursementcannotbepenaltyexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/ChargeDueAtDisbursementCannotBePenaltyException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `chargeisnotactiveexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/ChargeIsNotActiveException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `chargemustbepenaltyexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/ChargeMustBePenaltyException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `chargenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/exception/ChargeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `chargeparameterupdatenotsupportedexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/exception/ChargeParameterUpdateNotSupportedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargecannotbeaddedexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/LoanChargeCannotBeAddedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargecannotbedeletedexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/LoanChargeCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargecannotbepayedexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/LoanChargeCannotBePayedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargecannotbeupdatedexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/LoanChargeCannotBeUpdatedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargecannotbewaivedexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/LoanChargeCannotBeWaivedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargenotfoundexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/LoanChargeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargewaivecannotbereversedexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/LoanChargeWaiveCannotBeReversedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargewithoutmandatoryfieldexception.go` | stub | Exception / Error | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/exception/LoanChargeWithoutMandatoryFieldException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccountchargenotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/charge/exception/SavingsAccountChargeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccountchargewithoutmandatoryfieldexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/charge/exception/SavingsAccountChargeWithoutMandatoryFieldException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/charge/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargecreatecommandhandler.go` | stub | Command Handler | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/handler/ChargeCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `chargedeletecommandhandler.go` | stub | Command Handler | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/handler/ChargeDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `chargeupdatecommandhandler.go` | stub | Command Handler | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/handler/ChargeUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/charge/service/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingchargereadserviceimpl.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/AccountingChargeReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `chargedropdownreadplatformservice.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/ChargeDropdownReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `chargedropdownreadplatformserviceimpl.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/ChargeDropdownReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `chargeenumerations.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/charge/service/ChargeEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `chargereadservice.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/ChargeReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `chargereadserviceimpl.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/ChargeReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `chargewriteservice.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/ChargeWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `chargewriteserviceimpl.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/ChargeWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientapplicablechargereadserviceimpl.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/ClientApplicableChargeReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientchargereadserviceimpl.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/ClientChargeReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanofficeidprovider.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/LoanOfficeIdProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductchargeusagechecker.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/LoanProductChargeUsageChecker.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountofficeidprovider.go` | stub | Service | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/service/SavingsAccountOfficeIdProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/charge/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargeconfiguration.go` | stub | Wiring / DI | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/starter/ChargeConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/charge/util/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `convertchargedatatospecificchargedata.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/portfolio/charge/util/ConvertChargeDataToSpecificChargeData.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/charge/validation/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargeamortizationvalidator.go` | stub | Validator / Serialization | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/validation/ChargeAmortizationValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `chargecreatevalidator.go` | stub | Validator / Serialization | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/validation/ChargeCreateValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `chargedefinitionvalidator.go` | stub | Validator / Serialization | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/validation/ChargeDefinitionValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `chargeruleschecker.go` | stub | Module / Utility | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/validation/ChargeRulesChecker.java` | Translate Java class logic to idiomatic Go |
| `chargeupdatevalidator.go` | stub | Validator / Serialization | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/validation/ChargeUpdateValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `validchargecreate.go` | stub | Module / Utility | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/validation/ValidChargeCreate.java` | Translate Java class logic to idiomatic Go |
| `validchargeupdate.go` | stub | Module / Utility | `fineract-charge/src/main/java/org/apache/fineract/portfolio/charge/validation/ValidChargeUpdate.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/floatingrates/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingratesapiresource.go` | stub | API Resource | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/api/FloatingRatesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/floatingrates/command/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingratecreatecommand.go` | stub | Command | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/command/FloatingRateCreateCommand.java` | Define Go command struct & JSON parsing |
| `floatingrateupdatecommand.go` | stub | Command | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/command/FloatingRateUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/floatingrates/data/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingratecreaterequest.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/FloatingRateCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `floatingratecreateresponse.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/FloatingRateCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `floatingratedata.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/FloatingRateData.java` | Port response/template struct with `encoding/json` tags |
| `floatingratedto.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/FloatingRateDTO.java` | Port response/template struct with `encoding/json` tags |
| `floatingrateperioddata.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/FloatingRatePeriodData.java` | Port response/template struct with `encoding/json` tags |
| `floatingrateperiodrequest.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/FloatingRatePeriodRequest.java` | Port response/template struct with `encoding/json` tags |
| `floatingrateupdaterequest.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/FloatingRateUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `floatingrateupdateresponse.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/FloatingRateUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `interestrateperioddata.go` | stub | Data DTO | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/data/InterestRatePeriodData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/floatingrates/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingrate.go` | stub | Domain / Repo | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/domain/FloatingRate.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `floatingrateperiod.go` | stub | Domain / Repo | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/domain/FloatingRatePeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `floatingraterepository.go` | stub | Domain / Repo | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/domain/FloatingRateRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `floatingraterepositorywrapper.go` | stub | Domain / Repo | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/domain/FloatingRateRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/floatingrates/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingratenotfoundexception.go` | stub | Exception / Error | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/exception/FloatingRateNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/floatingrates/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingratecreatecommandhandler.go` | stub | Command Handler | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/handler/FloatingRateCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `floatingrateupdatecommandhandler.go` | stub | Command Handler | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/handler/FloatingRateUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/floatingrates/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingratesreadservice.go` | stub | Service | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/service/FloatingRatesReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `floatingratesreadserviceimpl.go` | stub | Service | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/service/FloatingRatesReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `floatingratewriteservice.go` | stub | Service | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/service/FloatingRateWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `floatingratewriteserviceimpl.go` | stub | Service | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/service/FloatingRateWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/floatingrates/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingratesconfiguration.go` | stub | Wiring / DI | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/starter/FloatingRatesConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/floatingrates/validation/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `floatingratecreatevalidator.go` | stub | Validator / Serialization | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/validation/FloatingRateCreateValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `floatingraterateperiodschecker.go` | stub | Module / Utility | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/validation/FloatingRateRatePeriodsChecker.java` | Translate Java class logic to idiomatic Go |
| `floatingrateupdatevalidator.go` | stub | Validator / Serialization | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/validation/FloatingRateUpdateValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `validfloatingratecreate.go` | stub | Module / Utility | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/validation/ValidFloatingRateCreate.java` | Translate Java class logic to idiomatic Go |
| `validfloatingrateupdate.go` | stub | Module / Utility | `fineract-rates/src/main/java/org/apache/fineract/portfolio/floatingrates/validation/ValidFloatingRateUpdate.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/paymentdetail/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymentdetailconstants.go` | stub | Constants | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymentdetail/PaymentDetailConstants.java` | Port exported Go constants & typed enums |

### `internal/portfolio/paymentdetail/data/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymentdetaildata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymentdetail/data/PaymentDetailData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/paymentdetail/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymentdetail.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymentdetail/domain/PaymentDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `paymentdetailassembler.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymentdetail/domain/PaymentDetailAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `paymentdetailrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymentdetail/domain/PaymentDetailRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/paymentdetail/service/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymentdetailwriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymentdetail/service/PaymentDetailWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `paymentdetailwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymentdetail/service/PaymentDetailWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/paymentdetail/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymentdetailconfiguration.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymentdetail/starter/PaymentDetailConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/paymenttype/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttypeapiresource.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/api/PaymentTypeApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/paymenttype/command/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttypecreatecommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/command/PaymentTypeCreateCommand.java` | Define Go command struct & JSON parsing |
| `paymenttypedeletecommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/command/PaymentTypeDeleteCommand.java` | Define Go command struct & JSON parsing |
| `paymenttypeupdatecommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/command/PaymentTypeUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/paymenttype/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttypecreaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/data/PaymentTypeCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `paymenttypecreateresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/data/PaymentTypeCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `paymenttypedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/data/PaymentTypeData.java` | Port response/template struct with `encoding/json` tags |
| `paymenttypedeleterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/data/PaymentTypeDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `paymenttypedeleteresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/data/PaymentTypeDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `paymenttypeupdaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/data/PaymentTypeUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `paymenttypeupdateresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/data/PaymentTypeUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/paymenttype/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/domain/PaymentType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `paymenttyperepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/domain/PaymentTypeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/paymenttype/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttypenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/exception/PaymentTypeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/paymenttype/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttypecreatecommandhandler.go` | stub | Command Handler | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/handler/PaymentTypeCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `paymenttypedeletecommandhandler.go` | stub | Command Handler | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/handler/PaymentTypeDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `paymenttypeupdatecommandhandler.go` | stub | Command Handler | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/handler/PaymentTypeUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/paymenttype/mapper/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttypecreaterequestmapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/mapper/PaymentTypeCreateRequestMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `paymenttypemapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/mapper/PaymentTypeMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/paymenttype/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttypereadservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/service/PaymentTypeReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `paymenttypereadserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/service/PaymentTypeReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `paymenttypewriteservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/service/PaymentTypeWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `paymenttypewriteserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/service/PaymentTypeWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/paymenttype/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `paymenttypeconfiguration.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/portfolio/paymenttype/starter/PaymentTypeConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/rate/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `rateapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/api/RateApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `rateapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/api/RateApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `raterequest.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/api/RateRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/rate/data/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `ratedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/rate/data/RateData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/rate/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `rate.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/rate/domain/Rate.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `rateappliesto.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/rate/domain/RateAppliesTo.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `raterepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/domain/RateRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `raterepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/domain/RateRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/rate/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `ratenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/exception/RateNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/rate/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createratecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/handler/CreateRateCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateratecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/handler/UpdateRateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/rate/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `ratedefinitioncommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/serialization/RateDefinitionCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/rate/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `rateassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/service/RateAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `rateenumerations.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/service/RateEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `ratereadservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/rate/service/RateReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `ratereadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/service/RateReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `ratewriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/service/RateWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `ratewriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/service/RateWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/rate/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `rateconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/rate/starter/RateConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/tax/api/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `taxapiconstants.go` | stub | API Resource | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/api/TaxApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `taxcomponentapiresource.go` | stub | API Resource | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/api/TaxComponentApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `taxcomponentapiresourceswagger.go` | stub | API Resource | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/api/TaxComponentApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `taxgroupapiresource.go` | stub | API Resource | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/api/TaxGroupApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `taxgroupapiresourceswagger.go` | stub | API Resource | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/api/TaxGroupApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/tax/data/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `taxcomponentdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/tax/data/TaxComponentData.java` | Port response/template struct with `encoding/json` tags |
| `taxcomponenthistorydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/tax/data/TaxComponentHistoryData.java` | Port response/template struct with `encoding/json` tags |
| `taxdetailsdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/tax/data/TaxDetailsData.java` | Port response/template struct with `encoding/json` tags |
| `taxgroupdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/tax/data/TaxGroupData.java` | Port response/template struct with `encoding/json` tags |
| `taxgroupmappingsdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/tax/data/TaxGroupMappingsData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/tax/domain/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `taxcomponent.go` | stub | Domain / Repo | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/domain/TaxComponent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `taxcomponenthistory.go` | stub | Domain / Repo | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/domain/TaxComponentHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `taxcomponentrepository.go` | stub | Domain / Repo | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/domain/TaxComponentRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `taxcomponentrepositorywrapper.go` | stub | Domain / Repo | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/domain/TaxComponentRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `taxgroup.go` | stub | Domain / Repo | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/domain/TaxGroup.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `taxgroupmappings.go` | stub | Domain / Repo | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/domain/TaxGroupMappings.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `taxgrouprepository.go` | stub | Domain / Repo | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/domain/TaxGroupRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `taxgrouprepositorywrapper.go` | stub | Domain / Repo | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/domain/TaxGroupRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/tax/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `taxcomponentnotfoundexception.go` | stub | Exception / Error | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/exception/TaxComponentNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `taxgroupnotfoundexception.go` | stub | Exception / Error | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/exception/TaxGroupNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `taxmappingnotfoundexception.go` | stub | Exception / Error | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/exception/TaxMappingNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/tax/handler/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createtaxcomponentcommandhandler.go` | stub | Command Handler | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/handler/CreateTaxComponentCommandHandler.java` | Implement permission check & dispatch to write service |
| `createtaxgroupcommandhandler.go` | stub | Command Handler | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/handler/CreateTaxGroupCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatetaxcomponentcommandhandler.go` | stub | Command Handler | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/handler/UpdateTaxComponentCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatetaxgroupcommandhandler.go` | stub | Command Handler | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/handler/UpdateTaxGroupCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/tax/mapper/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `taxcomponentmapper.go` | stub | Mapper | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/mapper/TaxComponentMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `taxgroupmapper.go` | stub | Mapper | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/mapper/TaxGroupMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `taxgroupmappingsmapper.go` | stub | Mapper | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/mapper/TaxGroupMappingsMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/tax/request/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `taxcomponentrequest.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/tax/request/TaxComponentRequest.java` | Translate Java class logic to idiomatic Go |
| `taxgroupcomponent.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/tax/request/TaxGroupComponent.java` | Translate Java class logic to idiomatic Go |
| `taxgrouprequest.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/tax/request/TaxGroupRequest.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/tax/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `taxvalidator.go` | stub | Validator / Serialization | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/serialization/TaxValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/tax/service/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargetaxapplicationservice.go` | stub | Service | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/service/ChargeTaxApplicationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `chargetaxapplicationserviceimpl.go` | stub | Service | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/service/ChargeTaxApplicationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `taxassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/tax/service/TaxAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `taxreadplatformservice.go` | stub | Service | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/service/TaxReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `taxreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/tax/service/TaxReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `taxutils.go` | stub | Service | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/service/TaxUtils.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `taxwriteplatformservice.go` | stub | Service | `fineract-tax/src/main/java/org/apache/fineract/portfolio/tax/service/TaxWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `taxwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/tax/service/TaxWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/tax/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `taxconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/tax/starter/TaxConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/store/postgres/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `store.go` | stub | Store / sqlc | — (Go-native) | Implement `pgx/v5` store wrapper and generate `sqlc` queries |

