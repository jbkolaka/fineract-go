# client-organisation

> **Deployable Microservice** · **Wave 1 — Core Platform** · Default port: `:8080 (configurable via `ADDR`)`

Owns organizational hierarchy (`office`, `staff`, `holiday`, `workingdays`, `monetary` currencies, `teller`/cashier branch operations) and customer/KYC master data (`client`, `client/non-person`, `group`, `center`, `calendar`, `meeting`, `note`, `collateral`, `identifier`, `familymembers`, `address`, `transfer`).

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 710 |
| Implemented Go files | 22 |
| Scaffold Go files (entrypoint placeholder) | 0 |
| Stub Go files (awaiting port) | 688 |
| SQL files (migrations + sqlc queries) | 5 |
| API resource files (planned) | 27 |
| Job / COB step files | 0 |
| Unique permission codes discovered | 14 |

## Source Fineract Modules Mapped Here

- fineract-branch (41 files — teller/cashier/branch cash management + Liquibase)
- fineract-core (`organisation/*`, `portfolio/client/*`, `portfolio/group/*`, `portfolio/calendar/*`, etc.)
- fineract-provider (`organisation/*`, `portfolio/client/*`, `portfolio/group/*`, `portfolio/address/*`, `portfolio/note/*`, `portfolio/collateral*`, `portfolio/search/*`, etc.)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/middleware.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/httpapi/server_test.go/` | 1 |
| `internal/organisation/holiday/` | 23 |
| `internal/organisation/monetary/` | 29 |
| `internal/organisation/office/` | 36 |
| `internal/organisation/provisioning/` | 38 |
| `internal/organisation/staff/` | 32 |
| `internal/organisation/teller/` | 44 |
| `internal/organisation/workingdays/` | 23 |
| `internal/portfolio/address/` | 25 |
| `internal/portfolio/calendar/` | 46 |
| `internal/portfolio/client/` | 185 |
| `internal/portfolio/group/` | 132 |
| `internal/portfolio/meeting/` | 41 |
| `internal/portfolio/note/` | 25 |
| `internal/portfolio/portfolioproducttype.go/` | 1 |
| `internal/portfolio/search/` | 18 |
| `internal/portfolio/transactionentrytype.go/` | 1 |
| `internal/store/postgres/` | 6 |
| `db/queries/` + `internal/store/postgres/migrations/` | 5 `.sql` |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Data DTO | 137 |
| Domain / Repo | 134 |
| Service | 112 |
| Command Handler | 81 |
| Exception / Error | 73 |
| API Resource | 55 |
| Command | 43 |
| Module / Utility | 24 |
| Validator / Serialization | 14 |
| Wiring / DI | 12 |
| Mapper | 11 |
| Store / sqlc | 6 |
| Constants | 3 |
| HTTP API | 2 |
| Config | 1 |
| Entrypoint | 1 |
| HTTP Test | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT auth, validation, external IDs, errors).

**External / Cross-service integration:**
- PostgreSQL (`client_organisation` DB). Coordinates with `loan` and `savings-shares` on client/group closure checks & transfers, `accounting` on branch teller cash journal entries, and `notifications-events` on client/office events.

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string. |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification (`IDENTITY_JWT_SECRET`, `JWT_SECRET` fallbacks). |
| `ADDR` | no | Listen address (default `:8080`). |
| `TEST_DATABASE_URL` | test | Disposable PostgreSQL database for integration tests. |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Preserve existing working slice (offices + clients CRUD & lifecycle, `001_init.sql`, `002_client_non_person.sql`, `internal/httpapi/server_test.go`).
- [ ] **2.** Complete remaining `organisation/office/*` (API v1/swagger, command, exception, handler, mapper, serialization, starter).
- [ ] **3.** Complete remaining `portfolio/client/*` (identifiers, addresses, family members, charges hooks, images/documents via `notifications-events`/contentstore, transfers, v2 search, non-person validation, handlers, mappers, contracts).
- [ ] **4.** Port `organisation/staff`, `organisation/monetary`, `organisation/holiday`, `organisation/workingdays`, `organisation/provisioning` (category defs), `organisation/teller` (from `fineract-branch`).
- [ ] **5.** Port `portfolio/group` (groups, centers, roles, hierarchy, activation, transfers), `portfolio/calendar`, `portfolio/meeting`, `portfolio/note`, `portfolio/address`, `portfolio/collateralmanagement`.
- [ ] **6.** Port `portfolio/search` (global entity search across clients/groups/loans/savings) and client/office bulk import handlers (coordinating with `batch-cob`).
- [ ] **7.** Add Liquibase-parity SQL migrations + `db/queries/*.sql` + `sqlc generate` for every table above.
- [ ] **8.** Add cross-service closure checks (HTTP/gRPC clients to `loan` & `savings-shares` so active accounts block client/group closure).
- [ ] **9.** Publish Avro-compatible domain events (`client/v1`, `group/v1`, `office/v1`) via transactional outbox.
- [ ] **10.** Add comprehensive unit + integration tests for hierarchy traversal, office transfers, KYC validation, teller balances, and group/center rules.

## HTTP API Endpoints

### Currently Implemented Routes

- `GET /healthz`
- `GET /readyz`
- `GET /v1/offices`
- `GET /v1/offices/template`
- `POST /v1/offices`
- `GET /v1/offices/{officeId}`
- `GET /v1/offices/external-id/{externalId}`
- `PUT /v1/offices/{officeId}`
- `PUT /v1/offices/external-id/{externalId}`
- `GET /v1/clients/template`
- `GET /v1/clients`
- `POST /v1/clients`
- `GET /v1/clients/{clientId}`
- `GET /v1/clients/external-id/{externalId}`
- `PUT /v1/clients/{clientId}`
- `DELETE /v1/clients/{clientId}`
- `POST /v1/clients/{clientId}`
- `PUT /v1/clients/external-id/{externalId}`
- `DELETE /v1/clients/external-id/{externalId}`
- `POST /v1/clients/external-id/{externalId}`

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/organisation/holiday/api/holidaysapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/api/HolidaysApiResource.java` | `/v1/holidays`, `{holidayId}`, `/template` |
| `internal/organisation/monetary/api/currenciesapiresource.go` | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/api/CurrenciesApiResource.java` | `/v1/currencies` |
| `internal/organisation/office/api/officesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/api/OfficesApiResource.java` | `/v1/offices`, `template`, `{officeId}`, `/external-id/{externalId}`, `downloadtemplate`, `uploadtemplate` |
| `internal/organisation/office/api/officetransactionsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/api/OfficeTransactionsApiResource.java` | `/v1/officetransactions`, `template`, `{transactionId}` |
| `internal/organisation/provisioning/api/provisioningcategoryapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/api/ProvisioningCategoryApiResource.java` | `/v1/provisioningcategory`, `{categoryId}` |
| `internal/organisation/provisioning/api/provisioningcriteriaapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/api/ProvisioningCriteriaApiResource.java` | `/v1/provisioningcriteria`, `template`, `{criteriaId}` |
| `internal/organisation/staff/api/staffapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/api/StaffApiResource.java` | `/v1/staff`, `{staffId}`, `downloadtemplate`, `uploadtemplate` |
| `internal/organisation/teller/api/tellerapiresource.go` | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/api/TellerApiResource.java` | `/v1/tellers`, `{tellerId}`, `{tellerId}/cashiers`, `{tellerId}/cashiers/{cashierId}`, `{tellerId}/cashiers/template`, `{tellerId}/cashiers/{cashierId}/allocate` (+4 more) |
| `internal/organisation/workingdays/api/workingdaysapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/api/WorkingDaysApiResource.java` | `/v1/workingdays`, `/template` |
| `internal/portfolio/address/api/entityfieldconfigurationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/api/EntityFieldConfigurationApiResource.java` | `/v1/fieldconfiguration/{entity}` |
| `internal/portfolio/calendar/api/calendarsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/api/CalendarsApiResource.java` | `/v1/{entityType}/{entityId}/calendars`, `{calendarId}`, `template` |
| `internal/portfolio/client/api/clientaddressapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientAddressApiResource.java` | `/v1/client`, `addresses/template`, `/{clientid}/addresses` |
| `internal/portfolio/client/api/clientchargesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientChargesApiResource.java` | `/v1/clients/{clientId}/charges`, `template`, `{chargeId}` |
| `internal/portfolio/client/api/clientfamilymembersapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientFamilyMembersApiResource.java` | `/v1/clients/{clientId}/familymembers`, `/{familyMemberId}`, `/template` |
| `internal/portfolio/client/api/clientidentifiersapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientIdentifiersApiResource.java` | `/v1/clients/{clientId}/identifiers`, `template`, `{identifierId}` |
| `internal/portfolio/client/api/clientsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientsApiResource.java` | `/v1/clients`, `template`, `{clientId}`, `{clientId}/accounts`, `downloadtemplate`, `uploadtemplate` (+6 more) |
| `internal/portfolio/client/api/clienttransactionsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientTransactionsApiResource.java` | `/v1/clients`, `{clientId}/transactions`, `{clientId}/transactions/{transactionId}`, `external-id/{clientExternalId}/transactions`, `external-id/{clientExternalId}/transactions/{transactionId}`, `{clientId}/transactions/external-id/{transactionExternalId}` (+1 more) |
| `internal/portfolio/client/api/internalclientinformationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/InternalClientInformationApiResource.java` | `/v1/internal/client`, `{clientId}/audit` |
| `internal/portfolio/client/api/v2/search/clientsearchv2apiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/v2/search/ClientSearchV2ApiResource.java` | `/v2/clients`, `search` |
| `internal/portfolio/group/api/centersapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/CentersApiResource.java` | `/v1/centers`, `template`, `{centerId}`, `{centerId}/accounts`, `downloadtemplate`, `uploadtemplate` |
| `internal/portfolio/group/api/groupsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/GroupsApiResource.java` | `/v1/groups`, `template`, `{groupId}`, `{groupId}/command/unassign_staff`, `{groupId}/accounts`, `downloadtemplate` (+3 more) |
| `internal/portfolio/group/api/groupslevelapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/GroupsLevelApiResource.java` | `/v1/grouplevels` |
| `internal/portfolio/group/api/v2/centersv2apiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/v2/CentersV2ApiResource.java` | `/v2/centers` |
| `internal/portfolio/group/api/v2/groupsv2apiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/v2/GroupsV2ApiResource.java` | `/v2/groups` |
| `internal/portfolio/meeting/api/meetingsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/api/MeetingsApiResource.java` | `/v1/{entityType}/{entityId}/meetings`, `template`, `{meetingId}` |
| `internal/portfolio/note/api/notesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/api/NotesApiResource.java` | `/v1/{resourceType:.+}/{resourceId}/notes`, `{noteId}` |
| `internal/portfolio/search/api/searchapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/search/api/SearchApiResource.java` | `/v1/search`, `/template`, `/advance` |

## Database Tables & Migrations

### Already Migrated Tables

`m_office`, `m_code`, `m_code_value`, `m_staff`, `m_client`, `m_client_non_person`

### Existing SQL Files

- `db/queries/clients.sql`
- `db/queries/codes.sql`
- `db/queries/offices.sql`
- `internal/store/postgres/migrations/001_init.sql`
- `internal/store/postgres/migrations/002_client_non_person.sql`

### Fineract Liquibase Tables to Review / Port (35 matched)

`m_address`, `m_calendar`, `m_calendar_history`, `m_calendar_instance`, `m_cashier_transactions`, `m_cashiers`, `m_client`, `m_client_address`, `m_client_attendance`, `m_client_charge`, `m_client_charge_paid_by`, `m_client_collateral_management`, `m_client_identifier`, `m_client_non_person`, `m_client_transaction`, `m_client_transfer_details`, `m_collateral_management`, `m_entity_to_entity_access`, `m_entity_to_entity_mapping`, `m_family_members`, `m_group`, `m_group_client`, `m_group_level`, `m_group_roles`, `m_holiday`, `m_holiday_office`, `m_meeting`, `m_note`, `m_office`, `m_office_transaction`, `m_organisation_currency`, `m_staff`, `m_staff_assignment_history`, `m_tellers`, `m_working_days`

## Permissions Discovered (14)

`ASSIGNROLE_GROUP`, `ASSIGNSTAFF_GROUP`, `ASSIGN_ROLE`, `ASSIGN_STAFF`, `CREATE_CENTER`, `CREATE_GROUP`, `TRANSFER_CLIENTS`, `UNASSIGNROLE_GROUP`, `UNASSIGNSTAFF_GROUP`, `UNASSIGN_ROLE`, `UNASSIGN_STAFF`, `UPDATE_CENTER`, `UPDATE_GROUP`, `UPDATE_ROLE`

## Notes & Scope Guidance

Existing migrations already include minimal `m_code`, `m_code_value`, and `m_staff` support tables. Full `m_staff` ownership moves into this service as `organisation/staff` is implemented.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (710 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `cmd/server/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `main.go` | implemented | Entrypoint | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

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

### `internal/organisation/holiday/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `holidayapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/organisation/holiday/api/HolidayApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `holidaysapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/api/HolidaysApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `holidaysapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/api/HolidaysApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/organisation/holiday/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `holidaydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/data/HolidayData.java` | Port response/template struct with `encoding/json` tags |
| `holidaydatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/data/HolidayDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/organisation/holiday/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `holiday.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/holiday/domain/Holiday.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `holidayrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/holiday/domain/HolidayRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `holidayrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/holiday/domain/HolidayRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `holidaystatustype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/holiday/domain/HolidayStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `rescheduletype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/holiday/domain/RescheduleType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/holiday/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `holidaydateexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/exception/HolidayDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `holidaynotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/holiday/exception/HolidayNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/organisation/holiday/handler/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activateholidaycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/handler/ActivateHolidayCommandHandler.java` | Implement permission check & dispatch to write service |
| `createholidaycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/handler/CreateHolidayCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteholidaycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/handler/DeleteHolidayCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateholidaycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/handler/UpdateHolidayCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/organisation/holiday/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `holidayenumerations.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/service/HolidayEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `holidayreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/service/HolidayReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `holidayreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/service/HolidayReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `holidayutil.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/holiday/service/HolidayUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `holidaywriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/service/HolidayWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `holidaywriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/service/HolidayWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/holiday/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `organisationholidayconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/organisation/holiday/starter/OrganisationHolidayConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/organisation/monetary/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `currenciesapiresource.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/api/CurrenciesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/organisation/monetary/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `currencyupdatecommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/command/CurrencyUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/organisation/monetary/data/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `currencyconfigurationdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/data/CurrencyConfigurationData.java` | Port response/template struct with `encoding/json` tags |
| `currencydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/data/CurrencyData.java` | Port response/template struct with `encoding/json` tags |
| `currencyupdaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/data/CurrencyUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `currencyupdateresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/data/CurrencyUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/organisation/monetary/domain/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `applicationcurrency.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/ApplicationCurrency.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `applicationcurrencyrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/ApplicationCurrencyRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `applicationcurrencyrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/ApplicationCurrencyRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `currencydataprojection.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/CurrencyDataProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `monetarycurrency.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/MonetaryCurrency.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `money.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/Money.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `moneyhelper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/MoneyHelper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `organisationcurrency.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/OrganisationCurrency.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `organisationcurrencyrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/OrganisationCurrencyRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `organisationcurrencyrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/domain/OrganisationCurrencyRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/monetary/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `currencyinuseexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/exception/CurrencyInUseException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `currencynotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/exception/CurrencyNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidcurrencyexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/exception/InvalidCurrencyException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `organizationalcurrencynotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/exception/OrganizationalCurrencyNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/organisation/monetary/handler/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `currencyupdatecommandhandler.go` | stub | Command Handler | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/handler/CurrencyUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/organisation/monetary/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `currencymapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/mapper/CurrencyMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/organisation/monetary/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `currencyreadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/service/CurrencyReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `currencyreadplatformserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/service/CurrencyReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `currencywriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/service/CurrencyWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `currencywriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/monetary/service/CurrencyWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `organisationcurrencyreadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/service/OrganisationCurrencyReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `organisationcurrencyreadplatformserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/monetary/service/OrganisationCurrencyReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/organisation/monetary/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `organisationmonetaryconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/organisation/monetary/starter/OrganisationMonetaryConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/organisation/office/api/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `officesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/api/OfficesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `officesapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/api/OfficesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `officeswaggermapper.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/api/OfficeSwaggerMapper.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `officetransactionsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/api/OfficeTransactionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/organisation/office/command/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `officecreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/command/OfficeCreateCommand.java` | Define Go command struct & JSON parsing |
| `officeupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/command/OfficeUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/organisation/office/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `office.go` | implemented | Data DTO | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `officecreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/data/OfficeCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `officecreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/data/OfficeCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `officedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/office/data/OfficeData.java` | Port response/template struct with `encoding/json` tags |
| `officetransactiondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/office/data/OfficeTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `officeupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/data/OfficeUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `officeupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/data/OfficeUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/organisation/office/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `office.go` | implemented | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/office/domain/Office.java` | Implemented (maintain & expand to full Fineract parity) |
| `officerepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/office/domain/OfficeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `officerepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/office/domain/OfficeRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `officetransaction.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/domain/OfficeTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `officetransactionrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/domain/OfficeTransactionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/office/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cannotupdateofficewithparentofficesameasself.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/office/exception/CannotUpdateOfficeWithParentOfficeSameAsSelf.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidofficeexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/exception/InvalidOfficeException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `officenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/office/exception/OfficeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `rootofficeparentcannotbeupdated.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/office/exception/RootOfficeParentCannotBeUpdated.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/organisation/office/handler/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createofficecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/handler/CreateOfficeCommandHandler.java` | Implement permission check & dispatch to write service |
| `createofficetransactioncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/handler/CreateOfficeTransactionCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteofficetransactioncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/handler/DeleteOfficeTransactionCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateofficecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/handler/UpdateOfficeCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/organisation/office/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `officedatamapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/organisation/office/mapper/OfficeDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/organisation/office/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `officetransactioncommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/serialization/OfficeTransactionCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/organisation/office/service/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `office.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `officereadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/office/service/OfficeReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `officereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/service/OfficeReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `officewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/service/OfficeWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `officewriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/service/OfficeWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `officewriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/service/OfficeWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `officewriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/service/OfficeWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/organisation/office/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `organisationofficeconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/organisation/office/starter/OrganisationOfficeConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/organisation/provisioning/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningcategoryapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/api/ProvisioningCategoryApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `provisioningcriteriaapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/api/ProvisioningCriteriaApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `provisioningcriteriaapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/api/ProvisioningCriteriaApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/organisation/provisioning/constants/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningcriteriaconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/constants/ProvisioningCriteriaConstants.java` | Port exported Go constants & typed enums |

### `internal/organisation/provisioning/data/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningcategorydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/provisioning/data/ProvisioningCategoryData.java` | Port response/template struct with `encoding/json` tags |
| `provisioningcriteriadata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/organisation/provisioning/data/ProvisioningCriteriaData.java` | Port response/template struct with `encoding/json` tags |
| `provisioningcriteriadefinitiondata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/organisation/provisioning/data/ProvisioningCriteriaDefinitionData.java` | Port response/template struct with `encoding/json` tags |

### `internal/organisation/provisioning/domain/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproductprovisioncriteria.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/domain/LoanProductProvisionCriteria.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningcategory.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/organisation/provisioning/domain/ProvisioningCategory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningcategoryrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/domain/ProvisioningCategoryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningcriteria.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/domain/ProvisioningCriteria.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningcriteriadefinition.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/domain/ProvisioningCriteriaDefinition.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningcriteriadefinitionrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/domain/ProvisioningCriteriaDefinitionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningcriteriarepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/domain/ProvisioningCriteriaRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/provisioning/exception/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningcategorycannotbedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/exception/ProvisioningCategoryCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `provisioningcategorynotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/exception/ProvisioningCategoryNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `provisioningcriteriacannotbecreatedexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/provisioning/exception/ProvisioningCriteriaCannotBeCreatedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `provisioningcriteriacannotbedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/exception/ProvisioningCriteriaCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `provisioningcriterianotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/provisioning/exception/ProvisioningCriteriaNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `provisioningcriteriaoverlappingdefinitionexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/exception/ProvisioningCriteriaOverlappingDefinitionException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/organisation/provisioning/handler/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createprovisioningcategoryrequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/handler/CreateProvisioningCategoryRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `createprovisioningcriteriarequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/handler/CreateProvisioningCriteriaRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteprovisioningcategoryrequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/handler/DeleteProvisioningCategoryRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteprovisioningcriteriarequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/handler/DeleteProvisioningCriteriaRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateprovisioningcategoryrequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/handler/UpdateProvisioningCategoryRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateprovisioningcriteriarequestcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/handler/UpdateProvisioningCriteriaRequestCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/organisation/provisioning/serialization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningcategorydefinitionjsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/serialization/ProvisioningCategoryDefinitionJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `provisioningcriteriadefinitionjsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/serialization/ProvisioningCriteriaDefinitionJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/organisation/provisioning/service/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `provisioningcategoryreadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCategoryReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningcategoryreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCategoryReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningcategorywriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCategoryWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningcategorywriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCategoryWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `provisioningcriteriaassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCriteriaAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningcriteriareadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCriteriaReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningcriteriareadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCriteriaReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningcriteriawriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCriteriaWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `provisioningcriteriawriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/service/ProvisioningCriteriaWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/provisioning/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `organisationprovisioningconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/organisation/provisioning/starter/OrganisationProvisioningConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/organisation/staff/adapter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffimageidadapter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/adapter/StaffImageIdAdapter.java` | Translate Java class logic to idiomatic Go |

### `internal/organisation/staff/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/api/StaffApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/organisation/staff/command/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffcreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/command/StaffCreateCommand.java` | Define Go command struct & JSON parsing |
| `staffupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/command/StaffUpdateCommand.java` | Define Go command struct & JSON parsing |
| `staffuploadcommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/command/StaffUploadCommand.java` | Define Go command struct & JSON parsing |

### `internal/organisation/staff/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffcreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/data/StaffCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `staffcreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/data/StaffCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `staffdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/staff/data/StaffData.java` | Port response/template struct with `encoding/json` tags |
| `staffupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/data/StaffUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `staffupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/data/StaffUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `staffuploadrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/data/StaffUploadRequest.java` | Port response/template struct with `encoding/json` tags |
| `staffuploadresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/data/StaffUploadResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/organisation/staff/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staff.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/staff/domain/Staff.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `staffenumerations.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/staff/domain/StaffEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `stafforganisationalroletype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/staff/domain/StaffOrganisationalRoleType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `staffrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/staff/domain/StaffRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `staffrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/staff/domain/StaffRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/staff/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/staff/exception/StaffNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `staffroleexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/exception/StaffRoleException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/organisation/staff/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffcreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/handler/StaffCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `staffupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/handler/StaffUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `staffuploadcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/handler/StaffUploadCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/organisation/staff/mapper/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffcreaterequestmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/mapper/StaffCreateRequestMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `staffdatamapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/mapper/StaffDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `staffdatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/mapper/StaffDateMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/organisation/staff/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffreadservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/staff/service/StaffReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `staffreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/service/StaffReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `staffwriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/service/StaffWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `staffwriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/service/StaffWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/organisation/staff/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/starter/StaffConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/organisation/staff/validation/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffforcestatus.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/validation/StaffForceStatus.java` | Translate Java class logic to idiomatic Go |
| `staffforcestatusvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/organisation/staff/validation/StaffForceStatusValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/organisation/teller/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `tellerapiresource.go` | stub | API Resource | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/api/TellerApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `tellerapiresourceswagger.go` | stub | API Resource | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/api/TellerApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/organisation/teller/data/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cashierdata.go` | stub | Data DTO | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/data/CashierData.java` | Port response/template struct with `encoding/json` tags |
| `cashiertransactiondata.go` | stub | Data DTO | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/data/CashierTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `cashiertransactiondatavalidator.go` | stub | Validator / Serialization | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/data/CashierTransactionDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `cashiertransactionswithsummarydata.go` | stub | Data DTO | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/data/CashierTransactionsWithSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `cashiertransactiontypetotalsdata.go` | stub | Data DTO | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/data/CashierTransactionTypeTotalsData.java` | Port response/template struct with `encoding/json` tags |
| `tellerdata.go` | stub | Data DTO | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/data/TellerData.java` | Port response/template struct with `encoding/json` tags |

### `internal/organisation/teller/domain/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cashier.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/Cashier.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `cashierrepository.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/CashierRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `cashierrepositorywrapper.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/CashierRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `cashiertransaction.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/CashierTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `cashiertransactionrepository.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/CashierTransactionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `cashiertxntype.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/CashierTxnType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `teller.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/Teller.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tellerrepository.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/TellerRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tellerrepositorywrapper.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/TellerRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tellerstatus.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/TellerStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/teller/domain/model/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cashiersforteller.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/model/CashiersForTeller.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/teller/domain/model/request/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cashierrequest.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/model/request/CashierRequest.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `cashiertransactionrequest.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/model/request/CashierTransactionRequest.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tellerrequest.go` | stub | Domain / Repo | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/domain/model/request/TellerRequest.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/teller/exception/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cashieralreadyallocated.go` | stub | Exception / Error | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/exception/CashierAlreadyAllocated.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `cashierdaterangeoutoftellerdaterangeexception.go` | stub | Exception / Error | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/exception/CashierDateRangeOutOfTellerDateRangeException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `cashierexistfortellerexception.go` | stub | Exception / Error | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/exception/CashierExistForTellerException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `cashierinsufficientamountexception.go` | stub | Exception / Error | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/exception/CashierInsufficientAmountException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `cashiernotfoundexception.go` | stub | Exception / Error | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/exception/CashierNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invaliddateinputexception.go` | stub | Exception / Error | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/exception/InvalidDateInputException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `tellernotfoundexception.go` | stub | Exception / Error | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/exception/TellerNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/organisation/teller/handler/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `allocatecashiertotellercommandhandler.go` | stub | Command Handler | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/handler/AllocateCashierToTellerCommandHandler.java` | Implement permission check & dispatch to write service |
| `allocatecashtocashiercommandhandler.go` | stub | Command Handler | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/handler/AllocateCashToCashierCommandHandler.java` | Implement permission check & dispatch to write service |
| `createtellercommandhandler.go` | stub | Command Handler | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/handler/CreateTellerCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletecashierallocationcommandhandler.go` | stub | Command Handler | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/handler/DeleteCashierAllocationCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletetellercommandhandler.go` | stub | Command Handler | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/handler/DeleteTellerCommandHandler.java` | Implement permission check & dispatch to write service |
| `settlecashfromcashiercommandhandler.go` | stub | Command Handler | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/handler/SettleCashFromCashierCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatecashierallocationcommandhandler.go` | stub | Command Handler | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/handler/UpdateCashierAllocationCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatetellercommandhandler.go` | stub | Command Handler | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/handler/UpdateTellerCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/organisation/teller/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `tellercommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/serialization/TellerCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/organisation/teller/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `tellermanagementreadplatformservice.go` | stub | Service | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/service/TellerManagementReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tellermanagementreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/teller/service/TellerManagementReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tellerwriteplatformservice.go` | stub | Service | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/service/TellerWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tellerwriteplatformservicejpaimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/teller/service/TellerWritePlatformServiceJpaImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/organisation/teller/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `organisationtellerconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/organisation/teller/starter/OrganisationTellerConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/organisation/teller/util/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `daterange.go` | stub | Module / Utility | `fineract-branch/src/main/java/org/apache/fineract/organisation/teller/util/DateRange.java` | Translate Java class logic to idiomatic Go |

### `internal/organisation/workingdays/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingdaysapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/api/WorkingDaysApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingdaysapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/api/WorkingDaysApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingdaysapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/api/WorkingDaysApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/organisation/workingdays/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingdaysupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/command/WorkingDaysUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/organisation/workingdays/data/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adjusteddatedetailsdto.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/data/AdjustedDateDetailsDTO.java` | Port response/template struct with `encoding/json` tags |
| `workingdaysdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/data/WorkingDaysData.java` | Port response/template struct with `encoding/json` tags |
| `workingdaysupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/data/WorkingDaysUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `workingdaysupdaterequestvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/data/WorkingDaysUpdateRequestValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingdaysupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/data/WorkingDaysUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `workingdayvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/data/WorkingDayValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/organisation/workingdays/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `repaymentrescheduletype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/domain/RepaymentRescheduleType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingdays.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/domain/WorkingDays.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingdaysenumerations.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/domain/WorkingDaysEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingdaysrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/domain/WorkingDaysRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingdaysrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/domain/WorkingDaysRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/workingdays/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingdaysnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/exception/WorkingDaysNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/organisation/workingdays/handler/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `updateworkingdayscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/handler/UpdateWorkingDaysCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/organisation/workingdays/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingdaysreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/service/WorkingDaysReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingdaysreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/service/WorkingDaysReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingdaysutil.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/organisation/workingdays/service/WorkingDaysUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingdayswriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/service/WorkingDaysWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingdayswriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/service/WorkingDaysWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/organisation/workingdays/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `organisationworkingdaysconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/organisation/workingdays/starter/OrganisationWorkingDaysConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `portfolioproducttype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/PortfolioProductType.java` | Translate Java class logic to idiomatic Go |
| `transactionentrytype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/TransactionEntryType.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/address/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `entityfieldconfigurationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/api/EntityFieldConfigurationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/address/command/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addresscreatecommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/command/AddressCreateCommand.java` | Define Go command struct & JSON parsing |
| `addressupdatecommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/command/AddressUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/address/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addresscreaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/data/AddressCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `addresscreateresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/data/AddressCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `addressdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/data/AddressData.java` | Port response/template struct with `encoding/json` tags |
| `addressupdaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/data/AddressUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `addressupdateresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/data/AddressUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `clientaddressdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/data/ClientAddressData.java` | Port response/template struct with `encoding/json` tags |
| `fieldconfigurationdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/data/FieldConfigurationData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/address/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `address.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/domain/Address.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `addressrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/domain/AddressRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fieldconfiguration.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/domain/FieldConfiguration.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fieldconfigurationrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/domain/FieldConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/address/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addressnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/exception/AddressNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/address/filter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientaddresssearchparam.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/filter/ClientAddressSearchParam.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/address/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addresscreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/handler/AddressCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `addressupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/handler/AddressUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/address/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addressmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/mapper/AddressMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/address/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addressdomainservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/service/AddressDomainService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `addressdomainserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/service/AddressDomainServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `addressreadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/address/service/AddressReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `addressreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/service/AddressReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fieldconfigurationreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/service/FieldConfigurationReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fieldconfigurationreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/address/service/FieldConfigurationReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/calendar/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendarconstants.go` | stub | Constants | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/CalendarConstants.java` | Port exported Go constants & typed enums |

### `internal/portfolio/calendar/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendarsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/api/CalendarsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/calendar/command/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendarcreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/command/CalendarCreateCommand.java` | Define Go command struct & JSON parsing |
| `calendardeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/command/CalendarDeleteCommand.java` | Define Go command struct & JSON parsing |
| `calendarupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/command/CalendarUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/calendar/data/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendarcreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/data/CalendarCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `calendarcreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/data/CalendarCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `calendardata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/data/CalendarData.java` | Port response/template struct with `encoding/json` tags |
| `calendardeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/data/CalendarDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `calendardeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/data/CalendarDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `calendarhistorydatawrapper.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/data/CalendarHistoryDataWrapper.java` | Port response/template struct with `encoding/json` tags |
| `calendarupdaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/data/CalendarUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `calendarupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/data/CalendarUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/calendar/domain/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendar.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/Calendar.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarentitytype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarEntityType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarfrequencytype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarFrequencyType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarhistory.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarhistoryrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarHistoryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarinstance.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarInstance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarinstancerepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarInstanceRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarinstancerepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarInstanceRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarremindby.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarRemindBy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendartype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `calendarweekdaystype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/domain/CalendarWeekDaysType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/calendar/exception/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendardateexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/exception/CalendarDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `calendardeletenotallowedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/exception/CalendarDeleteNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `calendarentitytypenotsupportedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/exception/CalendarEntityTypeNotSupportedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `calendarinstancenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/exception/CalendarInstanceNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `calendarnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/exception/CalendarNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `calendarparameterupdatenotsupportedexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/exception/CalendarParameterUpdateNotSupportedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `meetingfrequencymismatchexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/exception/MeetingFrequencyMismatchException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `notvalidrecurringdateexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/exception/NotValidRecurringDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/calendar/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendarcreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/handler/CalendarCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `calendardeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/handler/CalendarDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `calendarupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/handler/CalendarUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/calendar/service/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendardropdownreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/service/CalendarDropdownReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `calendardropdownreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/service/CalendarDropdownReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `calendarenumerations.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/service/CalendarEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `calendarreadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/service/CalendarReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `calendarreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/service/CalendarReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `calendarutils.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/calendar/service/CalendarUtils.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `calendarwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/service/CalendarWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `calendarwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/service/CalendarWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/calendar/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `calendarconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/calendar/starter/CalendarConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/client/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `package-info.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/package-info.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/client/adapter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientimageidadapter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/adapter/ClientImageIdAdapter.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/client/api/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientaddressapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientAddressApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/api/ClientApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientchargesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientChargesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientchargesapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientChargesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientfamilymembersapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientFamilyMembersApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientidentifiersapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientIdentifiersApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientidentifiersapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientIdentifiersApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clienttransactionsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientTransactionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clienttransactionsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/ClientTransactionsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `constants.go` | implemented | API Resource | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `internalclientinformationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/InternalClientInformationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/client/api/v2/search/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientsearchv2api.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/v2/search/ClientSearchV2Api.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientsearchv2apidelegate.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/v2/search/ClientSearchV2ApiDelegate.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `clientsearchv2apiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/api/v2/search/ClientSearchV2ApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/client/command/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientidentifiercreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/command/ClientIdentifierCreateCommand.java` | Define Go command struct & JSON parsing |
| `clientidentifierdeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/command/ClientIdentifierDeleteCommand.java` | Define Go command struct & JSON parsing |
| `clientidentifierupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/command/ClientIdentifierUpdateCommand.java` | Define Go command struct & JSON parsing |
| `familymembercreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/command/FamilyMemberCreateCommand.java` | Define Go command struct & JSON parsing |
| `familymemberdeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/command/FamilyMemberDeleteCommand.java` | Define Go command struct & JSON parsing |
| `familymemberupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/command/FamilyMemberUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/client/contract/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientaccountsummaryreadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientAccountSummaryReadService.java` | Translate Java class logic to idiomatic Go |
| `clientapplicablechargereadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientApplicableChargeReadService.java` | Translate Java class logic to idiomatic Go |
| `clientchargedefinitiondata.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientChargeDefinitionData.java` | Translate Java class logic to idiomatic Go |
| `clientchargereadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientChargeReadService.java` | Translate Java class logic to idiomatic Go |
| `clientchargesavingsfundingservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientChargeSavingsFundingService.java` | Translate Java class logic to idiomatic Go |
| `clientdatatablechecksreadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientDatatableChecksReadService.java` | Translate Java class logic to idiomatic Go |
| `clientjournalentrywriteservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientJournalEntryWriteService.java` | Translate Java class logic to idiomatic Go |
| `clientloanreadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientLoanReadService.java` | Translate Java class logic to idiomatic Go |
| `clientnotewriteservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientNoteWriteService.java` | Translate Java class logic to idiomatic Go |
| `clientobligeereadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientObligeeReadService.java` | Translate Java class logic to idiomatic Go |
| `clientsavingsaccountlookupreadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientSavingsAccountLookupReadService.java` | Translate Java class logic to idiomatic Go |
| `clientsavingsactivationservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientSavingsActivationService.java` | Translate Java class logic to idiomatic Go |
| `clientsavingsproductlookupreadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientSavingsProductLookupReadService.java` | Translate Java class logic to idiomatic Go |
| `clientsavingsreadservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/contract/ClientSavingsReadService.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/client/data/` (28 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `client.go` | implemented | Data DTO | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `clientaddressrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientAddressRequest.java` | Port response/template struct with `encoding/json` tags |
| `clientapicollectionconstants.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientApiCollectionConstants.java` | Port response/template struct with `encoding/json` tags |
| `clientchargedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientChargeData.java` | Port response/template struct with `encoding/json` tags |
| `clientchargedatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientChargeDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `clientcollateralmanagementdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/data/ClientCollateralManagementData.java` | Port response/template struct with `encoding/json` tags |
| `clientdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/data/ClientData.java` | Port response/template struct with `encoding/json` tags |
| `clientdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `clientfamilymemberrequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/data/ClientFamilyMemberRequest.java` | Port response/template struct with `encoding/json` tags |
| `clientfamilymembersdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/data/ClientFamilyMembersData.java` | Port response/template struct with `encoding/json` tags |
| `clientidentifiercreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientIdentifierCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `clientidentifiercreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientIdentifierCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `clientidentifierdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientIdentifierData.java` | Port response/template struct with `encoding/json` tags |
| `clientidentifierdeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientIdentifierDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `clientidentifierdeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientIdentifierDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `clientidentifierupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientIdentifierUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `clientidentifierupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientIdentifierUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `clientloanstatusdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/data/ClientLoanStatusData.java` | Port response/template struct with `encoding/json` tags |
| `clientnonpersondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/data/ClientNonPersonData.java` | Port response/template struct with `encoding/json` tags |
| `clienttimelinedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/data/ClientTimelineData.java` | Port response/template struct with `encoding/json` tags |
| `clienttransactiondata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/ClientTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `familymembercreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/FamilyMemberCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `familymembercreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/FamilyMemberCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `familymemberdeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/FamilyMemberDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `familymemberdeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/FamilyMemberDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `familymemberupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/FamilyMemberUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `familymemberupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/data/FamilyMemberUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `validator.go` | implemented | Validator / Serialization | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/portfolio/client/domain/` (28 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `client.go` | implemented | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/Client.java` | Implemented (maintain & expand to full Fineract parity) |
| `clientaddress.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/ClientAddress.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientaddressrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientAddressRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientaddressrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientAddressRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientcharge.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientchargepaidby.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientChargePaidBy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientchargerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientChargeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientchargerepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientChargeRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientenumerations.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientfamilymembers.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientFamilyMembers.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientfamilymembersrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientFamilyMembersRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientidentifier.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/ClientIdentifier.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientidentifierrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/ClientIdentifierRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientidentifierstatus.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/ClientIdentifierStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientnonperson.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientNonPerson.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientnonpersonrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientNonPersonRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientnonpersonrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientNonPersonRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/ClientRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/ClientRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientstatus.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/ClientStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clienttransaction.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clienttransactionrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientTransactionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clienttransactionrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientTransactionRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clienttransactiontype.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientTransactionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clienttransferdetails.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientTransferDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clienttransferdetailsrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientTransferDetailsRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clienttransferdetailsrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/domain/ClientTransferDetailsRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `legalform.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/LegalForm.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/client/domain/search/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `postgresqlclienttextsearch.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/search/PostgreSQLClientTextSearch.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `searchedclient.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/search/SearchedClient.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `searchedclientprojection.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/search/SearchedClientProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `searchingclientrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/search/SearchingClientRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `searchingclientrepositoryimpl.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/domain/search/SearchingClientRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/client/exception/` (16 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientactiveforupdateexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientActiveForUpdateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientchargenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientChargeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clienthasbeenclosedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientHasBeenClosedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clienthasnostaffexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientHasNoStaffException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientidentifiernotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientIdentifierNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientmustbependingtobedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientMustBePendingToBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientnonpersonnotfoundbyclientidexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientNonPersonNotFoundByClientIdException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientnonpersonnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientNonPersonNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientnotactiveexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/exception/ClientNotActiveException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/exception/ClientNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clienttransactioncannotbeundoneexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientTransactionCannotBeUndoneException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clienttransactionnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/ClientTransactionNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `duplicateclientidentifierexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/DuplicateClientIdentifierException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `familymembernotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/FamilyMemberNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidclientsavingproductexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/InvalidClientSavingProductException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidclientstatetransitionexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/exception/InvalidClientStateTransitionException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/client/handler/` (24 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activateclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/ActivateClientCommandHandler.java` | Implement permission check & dispatch to write service |
| `assignclientstaffcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/AssignClientStaffCommandHandler.java` | Implement permission check & dispatch to write service |
| `clientidentifiercreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/ClientIdentifierCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `clientidentifierdeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/ClientIdentifierDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `clientidentifierupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/ClientIdentifierUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `closeclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/CloseClientCommandHandler.java` | Implement permission check & dispatch to write service |
| `createclientchargecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/CreateClientChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `createclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/CreateClientCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteclientchargecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/DeleteClientChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/DeleteClientCommandHandler.java` | Implement permission check & dispatch to write service |
| `familymembercreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/FamilyMemberCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `familymemberdeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/FamilyMemberDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `familymemberupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/FamilyMemberUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `payclientchargecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/PayClientChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `reactivateclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/ReActivateClientCommandHandler.java` | Implement permission check & dispatch to write service |
| `rejectclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/RejectClientCommandHandler.java` | Implement permission check & dispatch to write service |
| `unassignclientstaffcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/UnassignClientStaffCommandHandler.java` | Implement permission check & dispatch to write service |
| `undoclienttransactioncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/UndoClientTransactionCommandHandler.java` | Implement permission check & dispatch to write service |
| `undorejectclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/UndoRejectClientCommandHandler.java` | Implement permission check & dispatch to write service |
| `undowithdrawalcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/UndoWithdrawalCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/UpdateClientCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateclientsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/UpdateClientSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `waiveclientchargecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/WaiveClientChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `withdrawclientcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/handler/WithdrawClientCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/client/mapper/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/mapper/ClientMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `familymembercreaterequestmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/mapper/FamilyMemberCreateRequestMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/client/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientfamilymembercommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/serialization/ClientFamilyMemberCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/client/service/` (37 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientactivationhelper.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientActivationHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientaddressreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientAddressReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientaddressreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientAddressReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientassignmentwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientAssignmentWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientchargedefinitionresolver.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientChargeDefinitionResolver.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientchargereadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientChargeReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientchargereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientChargeReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientchargewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientChargeWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientchargewriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientChargeWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientcreateupdatewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientCreateUpdateWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientdataintegrityissuehandler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientDataIntegrityIssueHandler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientfamilymembersreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientFamilyMembersReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientfamilymembersreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientFamilyMembersReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientfamilymemberswriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientFamilyMembersWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientfamilymemberswriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientFamilyMembersWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientidentifierreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientIdentifierReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientidentifierreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientIdentifierReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientidentifierwriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientIdentifierWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientidentifierwriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientIdentifierWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientlifecyclewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientLifecycleWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientreadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/client/service/ClientReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clienttemplatereadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientTemplateReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clienttemplatereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientTemplateReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clienttransactionreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientTransactionReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clienttransactionreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientTransactionReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clienttransactionwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientTransactionWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clienttransactionwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientTransactionWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/ClientWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `create_update.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `familymemberwriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/FamilyMemberWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `familymemberwriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/FamilyMemberWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `helpers.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `lifecycle.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loanstatusmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/LoanStatusMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `read.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/portfolio/client/service/search/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientsearchservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/search/ClientSearchService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/client/service/search/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientsearchdata.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/search/domain/ClientSearchData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clienttextsearch.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/search/domain/ClientTextSearch.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/client/service/search/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientsearchdatamapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/service/search/mapper/ClientSearchDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/client/starter/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientidentifierconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/starter/ClientIdentifierConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `familymemberconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/client/starter/FamilyMemberConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/group/api/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centercommand.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/CenterCommand.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `centersapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/CentersApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `centersapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/CentersApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupcommand.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/GroupCommand.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupingtypesapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/api/GroupingTypesApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupingtypesrequestparser.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/GroupingTypesRequestParser.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/GroupsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/GroupsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupslevelapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/GroupsLevelApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/group/api/v2/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centersv2api.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/v2/CentersV2Api.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `centersv2apidelegate.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/v2/CentersV2ApiDelegate.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `centersv2apiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/v2/CentersV2ApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupsv2api.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/v2/GroupsV2Api.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupsv2apidelegate.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/v2/GroupsV2ApiDelegate.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `groupsv2apiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/api/v2/GroupsV2ApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/group/command/` (18 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centerassociategroupscommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/CenterAssociateGroupsCommand.java` | Define Go command struct & JSON parsing |
| `centercreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/CenterCreateCommand.java` | Define Go command struct & JSON parsing |
| `centerdisassociategroupscommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/CenterDisassociateGroupsCommand.java` | Define Go command struct & JSON parsing |
| `centerupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/CenterUpdateCommand.java` | Define Go command struct & JSON parsing |
| `groupactivatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupActivateCommand.java` | Define Go command struct & JSON parsing |
| `groupassignrolecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupAssignRoleCommand.java` | Define Go command struct & JSON parsing |
| `groupassignstaffcommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupAssignStaffCommand.java` | Define Go command struct & JSON parsing |
| `groupassociateclientscommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupAssociateClientsCommand.java` | Define Go command struct & JSON parsing |
| `groupclosecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupCloseCommand.java` | Define Go command struct & JSON parsing |
| `groupcreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupCreateCommand.java` | Define Go command struct & JSON parsing |
| `groupdeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupDeleteCommand.java` | Define Go command struct & JSON parsing |
| `groupdisassociateclientscommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupDisassociateClientsCommand.java` | Define Go command struct & JSON parsing |
| `groupsavecollectionsheetcommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupSaveCollectionSheetCommand.java` | Define Go command struct & JSON parsing |
| `grouptransferclientscommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupTransferClientsCommand.java` | Define Go command struct & JSON parsing |
| `groupunassignrolecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupUnassignRoleCommand.java` | Define Go command struct & JSON parsing |
| `groupunassignstaffcommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupUnassignStaffCommand.java` | Define Go command struct & JSON parsing |
| `groupupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupUpdateCommand.java` | Define Go command struct & JSON parsing |
| `groupupdaterolecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/command/GroupUpdateRoleCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/group/data/` (37 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centerassociategroupsrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/CenterAssociateGroupsRequest.java` | Port response/template struct with `encoding/json` tags |
| `centercreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/CenterCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `centerdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/data/CenterData.java` | Port response/template struct with `encoding/json` tags |
| `centerdisassociategroupsrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/CenterDisassociateGroupsRequest.java` | Port response/template struct with `encoding/json` tags |
| `centerupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/CenterUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `collectionsheetattendanceitem.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/CollectionSheetAttendanceItem.java` | Port response/template struct with `encoding/json` tags |
| `collectionsheetloantransactionitem.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/CollectionSheetLoanTransactionItem.java` | Port response/template struct with `encoding/json` tags |
| `collectionsheetsavingstransactionitem.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/CollectionSheetSavingsTransactionItem.java` | Port response/template struct with `encoding/json` tags |
| `datatableentry.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/DatatableEntry.java` | Port response/template struct with `encoding/json` tags |
| `groupactivaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupActivateRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupactivateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupActivateResponse.java` | Port response/template struct with `encoding/json` tags |
| `groupassignrolerequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupAssignRoleRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupassignstaffrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupAssignStaffRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupassignstaffresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupAssignStaffResponse.java` | Port response/template struct with `encoding/json` tags |
| `groupassociateclientsrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupAssociateClientsRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupcloserequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupCloseRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupcommandresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupCommandResponse.java` | Port response/template struct with `encoding/json` tags |
| `groupcreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupcreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `groupdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `groupdeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupdeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `groupdisassociateclientsrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupDisassociateClientsRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupgeneraldata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/data/GroupGeneralData.java` | Port response/template struct with `encoding/json` tags |
| `groupleveldata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupLevelData.java` | Port response/template struct with `encoding/json` tags |
| `grouproledata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/data/GroupRoleData.java` | Port response/template struct with `encoding/json` tags |
| `groupsavecollectionsheetrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupSaveCollectionSheetRequest.java` | Port response/template struct with `encoding/json` tags |
| `grouptimelinedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/data/GroupTimelineData.java` | Port response/template struct with `encoding/json` tags |
| `grouptransferclientitem.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupTransferClientItem.java` | Port response/template struct with `encoding/json` tags |
| `grouptransferclientsrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupTransferClientsRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupunassignrolerequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupUnassignRoleRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupunassignstaffrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupUnassignStaffRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupunassignstaffresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupUnassignStaffResponse.java` | Port response/template struct with `encoding/json` tags |
| `groupupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `groupupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `groupupdaterolerequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/GroupUpdateRoleRequest.java` | Port response/template struct with `encoding/json` tags |
| `staffcenterdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/data/StaffCenterData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/group/domain/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `group.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/domain/Group.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `groupingtypeenumerations.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/domain/GroupingTypeEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `groupingtypestatus.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/domain/GroupingTypeStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouplevel.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/domain/GroupLevel.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouplevelrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/domain/GroupLevelRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouprepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/domain/GroupRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouprepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/domain/GroupRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouprole.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/domain/GroupRole.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouprolerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/domain/GroupRoleRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouprolerepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/domain/GroupRoleRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouptypes.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/domain/GroupTypes.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `staffassignmenthistory.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/domain/StaffAssignmentHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/group/exception/` (17 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centernotactiveexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/CenterNotActiveException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `centernotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/CenterNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientexistingroupexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/exception/ClientExistInGroupException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientnotingroupexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/exception/ClientNotInGroupException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `groupaccountexistsexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/GroupAccountExistsException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `groupexistsincenterexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/exception/GroupExistsInCenterException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `grouphasnostaffexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/GroupHasNoStaffException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `grouplevelnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/GroupLevelNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `groupmembercountnotinpermissiblerangeexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/exception/GroupMemberCountNotInPermissibleRangeException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `groupmembernotfoundingsimexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/GroupMemberNotFoundInGSIMException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `groupmustbependingtobedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/GroupMustBePendingToBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `groupnotactiveexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/exception/GroupNotActiveException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `groupnotexistsincenterexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/exception/GroupNotExistsInCenterException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `groupnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/exception/GroupNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `grouprolenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/GroupRoleNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidgrouplevelexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/exception/InvalidGroupLevelException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidgroupstatetransitionexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/group/exception/InvalidGroupStateTransitionException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/group/handler/` (18 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centerassociategroupscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/CenterAssociateGroupsCommandHandler.java` | Implement permission check & dispatch to write service |
| `centercreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/CenterCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `centerdisassociategroupscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/CenterDisassociateGroupsCommandHandler.java` | Implement permission check & dispatch to write service |
| `centerupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/CenterUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupactivatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupActivateCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupassignrolecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupAssignRoleCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupassignstaffcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupAssignStaffCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupassociateclientscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupAssociateClientsCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupclosecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupCloseCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupcreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupdeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupdisassociateclientscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupDisassociateClientsCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupsavecollectionsheetcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupSaveCollectionSheetCommandHandler.java` | Implement permission check & dispatch to write service |
| `grouptransferclientscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupTransferClientsCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupunassignrolecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupUnassignRoleCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupunassignstaffcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupUnassignStaffCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `groupupdaterolecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/handler/GroupUpdateRoleCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/group/service/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `allgrouptypesdatamapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/AllGroupTypesDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `centerreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/CenterReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `centerreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/CenterReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `groupingtypeswriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupingTypesWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `groupingtypeswriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupingTypesWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouplevelreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupLevelReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `grouplevelreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupLevelReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `groupmakercheckerguard.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupMakerCheckerGuard.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `groupreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `groupreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `grouprolesreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupRolesReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `grouprolesreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupRolesReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `grouproleswriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupRolesWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `grouproleswriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/service/GroupRolesWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/group/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `groupconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/group/starter/GroupConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/meeting/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `meetingapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/MeetingApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/meeting/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `meetingsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/api/MeetingsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/meeting/command/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `meetingattendanceupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/command/MeetingAttendanceUpdateCommand.java` | Define Go command struct & JSON parsing |
| `meetingcreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/command/MeetingCreateCommand.java` | Define Go command struct & JSON parsing |
| `meetingdeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/command/MeetingDeleteCommand.java` | Define Go command struct & JSON parsing |
| `meetingupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/command/MeetingUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/meeting/data/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `meetingattendancedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingAttendanceData.java` | Port response/template struct with `encoding/json` tags |
| `meetingattendanceenumerations.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingAttendanceEnumerations.java` | Port response/template struct with `encoding/json` tags |
| `meetingattendancetype.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingAttendanceType.java` | Port response/template struct with `encoding/json` tags |
| `meetingattendanceupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingAttendanceUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `meetingattendanceupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingAttendanceUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `meetingcreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `meetingcreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `meetingdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingData.java` | Port response/template struct with `encoding/json` tags |
| `meetingdeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `meetingdeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `meetingupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `meetingupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/data/MeetingUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/meeting/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `meeting.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/domain/Meeting.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `meetingattendance.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/domain/MeetingAttendance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `meetingattendancerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/domain/MeetingAttendanceRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `meetingrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/domain/MeetingRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `meetingrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/domain/MeetingRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/meeting/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `meetingdateexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/exception/MeetingDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `meetingnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/exception/MeetingNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `meetingnotsupportedresourceexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/exception/MeetingNotSupportedResourceException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/meeting/handler/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `meetingattendanceupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/handler/MeetingAttendanceUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `meetingcreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/handler/MeetingCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `meetingdeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/handler/MeetingDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `meetingupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/handler/MeetingUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/meeting/listener/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `legacymeetingattendancelistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/listener/LegacyMeetingAttendanceListener.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/meeting/service/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `meetingattendancedropdownreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingAttendanceDropdownReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingattendancedropdownreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingAttendanceDropdownReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingattendancereadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingAttendanceReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingattendancereadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingAttendanceReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingattendancewriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingAttendanceWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingattendancewriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingAttendanceWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingwriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `meetingwriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/meeting/service/MeetingWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/note/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/api/NotesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/note/command/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notecreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/command/NoteCreateCommand.java` | Define Go command struct & JSON parsing |
| `notedeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/command/NoteDeleteCommand.java` | Define Go command struct & JSON parsing |
| `noteupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/command/NoteUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/note/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notecreaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/data/NoteCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `notecreateresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/data/NoteCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `notedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/data/NoteData.java` | Port response/template struct with `encoding/json` tags |
| `notedeleterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/data/NoteDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `notedeleteresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/data/NoteDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `noteupdaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/data/NoteUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `noteupdateresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/data/NoteUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/note/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `note.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/domain/Note.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `noterepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/domain/NoteRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notetype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/domain/NoteType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/note/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/exception/NoteNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `noteresourcenotsupportedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/exception/NoteResourceNotSupportedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/note/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notecreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/handler/NoteCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `notedeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/handler/NoteDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `noteupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/handler/NoteUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/note/listener/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notelistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/listener/NoteListener.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/note/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientnotewriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/service/ClientNoteWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notereadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/service/NoteReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/service/NoteReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notewriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/note/service/NoteWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notewriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/note/service/NoteWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/search/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `searchconstants.go` | stub | Constants | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/SearchConstants.java` | Port exported Go constants & typed enums |

### `internal/portfolio/search/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `searchapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/search/api/SearchApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `searchapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/search/api/SearchApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/search/data/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adhocquerysearchconditions.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/AdHocQuerySearchConditions.java` | Port response/template struct with `encoding/json` tags |
| `adhocquerysearchrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/search/data/AdHocQuerySearchRequest.java` | Port response/template struct with `encoding/json` tags |
| `adhocsearchquerydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/search/data/AdHocSearchQueryData.java` | Port response/template struct with `encoding/json` tags |
| `advancedquerydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/AdvancedQueryData.java` | Port response/template struct with `encoding/json` tags |
| `advancedqueryrequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/AdvancedQueryRequest.java` | Port response/template struct with `encoding/json` tags |
| `columnfilterdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/ColumnFilterData.java` | Port response/template struct with `encoding/json` tags |
| `filterdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/FilterData.java` | Port response/template struct with `encoding/json` tags |
| `searchconditions.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/SearchConditions.java` | Port response/template struct with `encoding/json` tags |
| `searchdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/SearchData.java` | Port response/template struct with `encoding/json` tags |
| `tablequerydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/TableQueryData.java` | Port response/template struct with `encoding/json` tags |
| `transactionsearchrequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/data/TransactionSearchRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/search/service/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `searchreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/search/service/SearchReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `searchreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/search/service/SearchReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `searchutil.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/search/service/SearchUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/search/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `searchconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/search/starter/SearchConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/store/postgres/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clients.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `codes.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `db.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `models.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `offices.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `store.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

