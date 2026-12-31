# fineract-common

> **Shared Go Library (not deployable)** · **Wave 0 — Foundation** · Default port: `N/A (library)`

Shared core primitives, JWT verification, error types, validation builders, configuration/codes/entity-access/business-date/cache/content-store abstractions, OpenAPI helpers, and common portfolio utilities used by every microservice.

## Status Snapshot

> Build status: `go build ./...` passes (Go 1.22+).

| Metric | Count |
| --- | ---: |
| Total Go files | 587 |
| Implemented Go files | 43 |
| Scaffold Go files (entrypoint placeholder) | 0 |
| Stub Go files (awaiting port) | 544 |
| SQL files (migrations + sqlc queries) | 0 |
| API resource files (planned) | 10 |
| Job / COB step files | 0 |
| Unique permission codes discovered | 0 |

## Source Fineract Modules Mapped Here

- fineract-core (core infrastructure, codes, configuration, business date, cache, entity access, account number format, instance mode, portfolio/common, util)
- fineract-document (`infrastructure/contentstore` — storage backend abstraction, MIME detectors, processors, policies)
- fineract-validation (`validation/constraints` — custom validators)
- fineract-cob (`core/exceptionmapper` — business step exception mappers)
- fineract-progressive-loan (`portfolio/util`, `portfolio/configuration`)
- fineract-provider (`infrastructure/openapi` — OpenAPI spec filter)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `core/` | 7 |
| `internal/core/exceptionmapper/` | 2 |
| `internal/infrastructure/accountnumberformat/` | 20 |
| `internal/infrastructure/businessdate/` | 17 |
| `internal/infrastructure/cache/` | 17 |
| `internal/infrastructure/codes/` | 32 |
| `internal/infrastructure/configuration/` | 65 |
| `internal/infrastructure/contentstore/` | 35 |
| `internal/infrastructure/core/` | 320 |
| `internal/infrastructure/entityaccess/` | 29 |
| `internal/infrastructure/instancemode/` | 4 |
| `internal/infrastructure/openapi/` | 2 |
| `internal/portfolio/common/` | 13 |
| `internal/portfolio/configuration/` | 1 |
| `internal/portfolio/util/` | 2 |
| `internal/util/loopcontext.go/` | 1 |
| `internal/util/loopguard.go/` | 1 |
| `internal/util/streamresponseutil.go/` | 1 |
| `internal/util/streamutil.go/` | 1 |
| `internal/validation/constraints/` | 8 |
| `security/` | 1 |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Module / Utility | 139 |
| Service | 108 |
| Domain / Repo | 83 |
| Exception / Error | 80 |
| API Resource | 46 |
| Validator / Serialization | 38 |
| Wiring / DI | 31 |
| Data DTO | 30 |
| Command Handler | 16 |
| Mapper | 4 |
| Command | 3 |
| Constants | 1 |

## Dependencies

**Depends on:**
- All 10 deployable microservices depend on `fineract-common` via `replace github.com/jbkolaka/fineract-go/fineract-common => ../fineract-common`.

**External / Cross-service integration:**
- Go standard library plus `golang.org/x/text` for BCP 47 locale validation.

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| N/A | N/A | Shared library; consumers pass secrets/config into constructors (e.g., `security.NewTokenVerifier(secret)`). |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Keep existing `core/` (7 files) and `security/` (1 file) stable — all downstream services depend on them.
- [ ] **2.** Port `infrastructure/core/exception` & `exceptionmapper` → unified `ApiGlobalErrorResponse` HTTP mapping.
- [ ] **3.** Port `infrastructure/core/serialization`, `api`, `data`, `domain`, `validator` → JSON command/query parsing, pagination, `Money`/`MonetaryCurrency`, date/locale/decimal helpers.
- [ ] **4.** Port `validation/constraints` → Go validator helpers (`DateFormat`, `EnumValue`, `LocalDate`, `Locale`).
- [ ] **5.** Port `infrastructure/businessdate`, `infrastructure/configuration`, `infrastructure/instancemode`, `infrastructure/cache` interfaces and default implementations.
- [ ] **6.** Port `infrastructure/codes`, `infrastructure/entityaccess`, `infrastructure/accountnumberformat` shared contracts & validators.
- [ ] **7.** Port `infrastructure/contentstore` abstraction (local FS + S3-compatible interface, MIME/size policies, image/document detectors).
- [ ] **8.** Port `infrastructure/core/auditing`, `diagnostics`, `logging`, `messaging`, `http`, `persistence` helpers (replacing Spring AOP/JPA/Jersey with Go middleware/interfaces).
- [ ] **9.** Port `portfolio/common`, `portfolio/util`, `util` shared financial/rounding/schedule helpers.
- [ ] **10.** Add unit tests for every exported helper (decimal precision, JWT expiry/tampering, error serialization, date formats, validators).

## HTTP API Endpoints

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/infrastructure/accountnumberformat/api/accountnumberformatsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/api/AccountNumberFormatsApiResource.java` | `template`, `{accountNumberFormatId}` |
| `internal/infrastructure/businessdate/api/businessdateapiresource.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/api/BusinessDateApiResource.java` | `/v1/businessdate`, `{type}` |
| `internal/infrastructure/cache/api/cacheapiresource.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/api/CacheApiResource.java` | `/v1/caches` |
| `internal/infrastructure/codes/api/codesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/api/CodesApiResource.java` | `/v1/codes`, `{codeId}`, `name/{codeName}` |
| `internal/infrastructure/codes/api/codevaluesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/api/CodeValuesApiResource.java` | `/v1/codes`, `{codeId}/codevalues`, `{codeId}/codevalues/{codeValueId}`, `name/{codeName}/codevalues`, `name/{codeName}/codevalues/{codeValueId}` |
| `internal/infrastructure/configuration/api/externalservicesconfigurationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/ExternalServicesConfigurationApiResource.java` | `/v1/externalservice`, `{servicename}` |
| `internal/infrastructure/configuration/api/globalconfigurationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/GlobalConfigurationApiResource.java` | `/v1/configurations`, `{configId}`, `name/{name}`, `/name/{configName}` |
| `internal/infrastructure/configuration/api/internalconfigurationsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/InternalConfigurationsApiResource.java` | `/v1/internal/configurations`, `name/{configName}/value/{configValue}` |
| `internal/infrastructure/entityaccess/api/fineractentityapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/api/FineractEntityApiResource.java` | `/v1/entitytoentitymapping`, `/{mapId}`, `/{mapId}/{fromId}/{toId}`, `/{relId}`, `{mapId}` |
| `internal/infrastructure/instancemode/api/instancemodeapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/instancemode/api/InstanceModeApiResource.java` | `/v1/instance-mode` |

## Database Tables & Migrations

### Fineract Liquibase Tables to Review / Port (15 matched)

`c_account_number_format`, `c_cache`, `c_external_service`, `c_external_service_properties`, `m_business_date`, `m_code`, `m_code_value`, `m_currency`, `m_entity_relation`, `m_entity_to_entity_mapping`, `m_hook`, `m_hook_configuration`, `m_hook_registered_events`, `m_hook_schema`, `m_hook_templates`

## Notes & Scope Guidance

Java-only Spring/JPA/Jersey/Jackson3/AOP bootstrap classes (`annotation`, `aop`, `boot`, `condition`, `jersey`, `jackson3`, `jpa`, `filters`, `component`) are mapped 1:1 as stubs for traceability — during coding, consolidate or replace them with idiomatic Go packages (`net/http` middleware, `context.Context`, `encoding/json`, `pgx/v5`, explicit constructor DI).

## Build & Verification Commands

```sh
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (579 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `core/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `apiparametererror.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `commandresult.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `datavalidatorbuilder.go` | implemented | Validator / Serialization | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `enumoptiondata.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `errors.go` | implemented | Exception / Error | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `externalid.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `jsoncommand.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/core/exceptionmapper/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessstepexceptionmapper.go` | implemented | Exception mapper | `fineract-cob/src/main/java/org/apache/fineract/core/exceptionmapper/BusinessStepExceptionMapper.java` | Map invalid business steps to HTTP 400 parameter errors |
| `businessstepnotbelongstojobexceptionmapper.go` | implemented | Exception mapper | `fineract-cob/src/main/java/org/apache/fineract/core/exceptionmapper/BusinessStepNotBelongsToJobExceptionMapper.java` | Map invalid step/job relationships to HTTP 400 errors |

### `internal/infrastructure/accountnumberformat/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountnumberformatsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/api/AccountNumberFormatsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `accountnumberformatsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/api/AccountNumberFormatsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/accountnumberformat/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountnumberformatdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/data/AccountNumberFormatData.java` | Port response/template struct with `encoding/json` tags |
| `accountnumberformatdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/data/AccountNumberFormatDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/accountnumberformat/domain/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountnumberformat.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/domain/AccountNumberFormat.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountnumberformatenumerations.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/domain/AccountNumberFormatEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountnumberformatlookup.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/domain/AccountNumberFormatLookup.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountnumberformatrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/domain/AccountNumberFormatRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountnumberformatrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/domain/AccountNumberFormatRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `entityaccounttype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/domain/EntityAccountType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/accountnumberformat/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountnumberformatnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/exception/AccountNumberFormatNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/accountnumberformat/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createaccountnumberformatcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/handler/CreateAccountNumberFormatCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteaccountnumberformatcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/handler/DeleteAccountNumberFormatCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateaccountnumberformatcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/handler/UpdateAccountNumberFormatCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/accountnumberformat/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountnumberformatconstants.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/service/AccountNumberFormatConstants.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountnumberformatreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/service/AccountNumberFormatReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountnumberformatreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/service/AccountNumberFormatReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountnumberformatwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/service/AccountNumberFormatWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountnumberformatwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/service/AccountNumberFormatWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountnumbergeneratorservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/accountnumberformat/service/AccountNumberGeneratorService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/businessdate/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdateapiresource.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/api/BusinessDateApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/businessdate/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdateupdatecommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/command/BusinessDateUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/infrastructure/businessdate/data/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdateresponse.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/data/api/BusinessDateResponse.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `businessdateupdaterequest.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/data/api/BusinessDateUpdateRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `businessdateupdateresponse.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/data/api/BusinessDateUpdateResponse.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/businessdate/data/service/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdatedto.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/data/service/BusinessDateDTO.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/businessdate/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdate.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/domain/BusinessDate.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `businessdaterepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/domain/BusinessDateRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `businessdatetype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/domain/BusinessDateType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/businessdate/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdateactionexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/exception/BusinessDateActionException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `businessdatenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/exception/BusinessDateNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/businessdate/handler/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdateupdatehandler.go` | stub | Command Handler | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/handler/BusinessDateUpdateHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/businessdate/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdatemapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/mapper/BusinessDateMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/infrastructure/businessdate/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdatereadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/service/BusinessDateReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `businessdatereadplatformserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/service/BusinessDateReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `businessdatewriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/service/BusinessDateWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `businessdatewriteplatformserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/businessdate/service/BusinessDateWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/cache/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cacheapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/CacheApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `cacheenumerations.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/CacheEnumerations.java` | Translate Java class logic to idiomatic Go |
| `platformcacheconfiguration.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/PlatformCacheConfiguration.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/cache/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cacheapiresource.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/api/CacheApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/cache/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cacheswitchcommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/command/CacheSwitchCommand.java` | Define Go command struct & JSON parsing |

### `internal/infrastructure/cache/data/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cachedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/data/CacheData.java` | Port response/template struct with `encoding/json` tags |
| `cacheswitchrequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/data/CacheSwitchRequest.java` | Port response/template struct with `encoding/json` tags |
| `cacheswitchresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/data/CacheSwitchResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/cache/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cachetype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/domain/CacheType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `platformcache.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/domain/PlatformCache.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `platformcacherepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/domain/PlatformCacheRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/cache/handler/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cacheswitchcommandhandler.go` | stub | Command Handler | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/handler/CacheSwitchCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/cache/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cachewriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/service/CacheWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `cachewriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/service/CacheWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `runtimedelegatingcachemanager.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/service/RuntimeDelegatingCacheManager.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `threadlocalcachestore.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/service/ThreadLocalCacheStore.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `transactionboundcachemanager.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/cache/service/TransactionBoundCacheManager.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/codes/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `codeconstants.go` | stub | Constants | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/CodeConstants.java` | Port exported Go constants & typed enums |

### `internal/infrastructure/codes/api/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `codesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/api/CodesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `codesapiresourceswagger.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/api/CodesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `codevaluesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/api/CodeValuesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `codevaluesapiresourceswagger.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/api/CodeValuesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/codes/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `codedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/data/CodeData.java` | Port response/template struct with `encoding/json` tags |
| `codevaluedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/data/CodeValueData.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/codes/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `code.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/domain/Code.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `coderepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/domain/CodeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `codevalue.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/domain/CodeValue.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `codevaluerepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/domain/CodeValueRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `codevaluerepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/domain/CodeValueRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/codes/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `codenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/exception/CodeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `codevaluenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/exception/CodeValueNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `systemdefinedcodecannotbechangedexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/exception/SystemDefinedCodeCannotBeChangedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/codes/handler/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createcodecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/handler/CreateCodeCommandHandler.java` | Implement permission check & dispatch to write service |
| `createcodevaluecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/handler/CreateCodeValueCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletecodecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/handler/DeleteCodeCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletecodevaluecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/handler/DeleteCodeValueCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatecodecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/handler/UpdateCodeCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatecodevaluecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/handler/UpdateCodeValueCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/codes/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `codevaluemapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/mapper/CodeValueMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/infrastructure/codes/serialization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `codecommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/serialization/CodeCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `codevaluecommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/serialization/CodeValueCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/codes/service/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `codereadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/service/CodeReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `codereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/service/CodeReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `codevaluereadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/codes/service/CodeValueReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `codevaluereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/service/CodeValueReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `codevaluewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/service/CodeValueWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `codevaluewriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/service/CodeValueWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `codewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/service/CodeWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `codewriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/codes/service/CodeWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/configuration/api/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externalserviceconfigurationapiconstant.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/ExternalServiceConfigurationApiConstant.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `externalservicesconfigurationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/ExternalServicesConfigurationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `externalservicesconfigurationapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/ExternalServicesConfigurationApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `globalconfigurationapiconstant.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/api/GlobalConfigurationApiConstant.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `globalconfigurationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/GlobalConfigurationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `globalconfigurationapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/GlobalConfigurationApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `globalconfigurationconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/api/GlobalConfigurationConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `internalconfigurationsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/api/InternalConfigurationsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/configuration/async/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `customasyncexceptionhandler.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/async/CustomAsyncExceptionHandler.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `springasyncconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/async/SpringAsyncConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/infrastructure/configuration/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `updateglobalconfigurationcommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/command/UpdateGlobalConfigurationCommand.java` | Define Go command struct & JSON parsing |

### `internal/infrastructure/configuration/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externalservicesdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/data/ExternalServicesData.java` | Port response/template struct with `encoding/json` tags |
| `externalservicespropertiesdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/data/ExternalServicesPropertiesData.java` | Port response/template struct with `encoding/json` tags |
| `globalconfigurationdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/data/GlobalConfigurationData.java` | Port response/template struct with `encoding/json` tags |
| `globalconfigurationdatavalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/data/GlobalConfigurationDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `globalconfigurationpropertydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/data/GlobalConfigurationPropertyData.java` | Port response/template struct with `encoding/json` tags |
| `s3credentialsdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/data/S3CredentialsData.java` | Port response/template struct with `encoding/json` tags |
| `smtpcredentialsdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/data/SMTPCredentialsData.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/configuration/domain/` (19 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountmappingforchargeconfig.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/AccountMappingForChargeConfig.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountmappingforpaymenttypeconfig.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/AccountMappingForPaymentTypeConfig.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargeaccrualdateconfig.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ChargeAccrualDateConfig.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `chargeaccrualtimeconfig.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ChargeAccrualTimeConfig.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `configurationdomainservice.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ConfigurationDomainService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `configurationdomainservicejpa.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ConfigurationDomainServiceJpa.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externalservice.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ExternalService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externalservicepropertiespk.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ExternalServicePropertiesPK.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externalservicesdataprojection.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ExternalServicesDataProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externalservicesproperties.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ExternalServicesProperties.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externalservicespropertiesrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ExternalServicesPropertiesRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externalservicespropertiesrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ExternalServicesPropertiesRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `globalconfigurationallowedvalues.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/GlobalConfigurationAllowedValues.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `globalconfigurationproperty.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/GlobalConfigurationProperty.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `globalconfigurationrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/GlobalConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `globalconfigurationrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/GlobalConfigurationRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `globalconfigurationvalue.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/GlobalConfigurationValue.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `nextpaymentduedateconfig.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/NextPaymentDueDateConfig.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `outstandingintereststrategyconfig.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/OutstandingInterestStrategyConfig.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/configuration/exception/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externalserviceconfigurationnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/exception/ExternalServiceConfigurationNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `globalconfigurationexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/exception/GlobalConfigurationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `globalconfigurationpropertycannotbemodfied.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/exception/GlobalConfigurationPropertyCannotBeModfied.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `globalconfigurationpropertynotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/exception/GlobalConfigurationPropertyNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `globalconfigurationpropertyvaluenotallowedexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/exception/GlobalConfigurationPropertyValueNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/configuration/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `updateexternalserviceconfigurationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/handler/UpdateExternalServiceConfigurationCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateglobalconfigurationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/handler/UpdateGlobalConfigurationCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/configuration/serialization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externalservicespropertiescommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/serialization/ExternalServicesPropertiesCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `globalconfigurationcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/serialization/GlobalConfigurationCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/configuration/service/` (19 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `backdatedtransactionvalidationservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/service/BackdatedTransactionValidationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `configurationreadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/service/ConfigurationReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `configurationreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ConfigurationReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalservicesconstants.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ExternalServicesConstants.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalservicespropertiesreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ExternalServicesPropertiesReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalservicespropertiesreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ExternalServicesPropertiesReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalservicesreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ExternalServicesReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalservicesreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ExternalServicesReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalservicessecretproperties.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ExternalServicesSecretProperties.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalservicewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ExternalServiceWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalservicewriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/ExternalServiceWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `globalconfigurationallowedvaluesstartupcheck.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/service/GlobalConfigurationAllowedValuesStartupCheck.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `globalconfigurationpropertyupdateservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/GlobalConfigurationPropertyUpdateService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `globalconfigurationvalidationservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/service/GlobalConfigurationValidationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `globalconfigurationwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/GlobalConfigurationWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `globalconfigurationwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/configuration/service/GlobalConfigurationWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `moneyhelperinitializationservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/service/MoneyHelperInitializationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `moneyhelperstartupinitializationservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/service/MoneyHelperStartupInitializationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `temporaryconfigurationservicecontainer.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/service/TemporaryConfigurationServiceContainer.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/contentstore/config/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `contentstoreconfig.go` | stub | Wiring / DI | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/config/ContentStoreConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/infrastructure/contentstore/data/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `contentstoretype.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/data/ContentStoreType.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/contentstore/detector/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `contentdetector.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/detector/ContentDetector.java` | Translate Java class logic to idiomatic Go |
| `contentdetectorcontext.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/detector/ContentDetectorContext.java` | Translate Java class logic to idiomatic Go |
| `contentdetectormanager.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/detector/ContentDetectorManager.java` | Translate Java class logic to idiomatic Go |
| `defaultcontentdetectormanager.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/detector/DefaultContentDetectorManager.java` | Translate Java class logic to idiomatic Go |
| `tikacontentdetector.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/detector/TikaContentDetector.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/contentstore/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `contentdetectorexception.go` | stub | Exception / Error | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/exception/ContentDetectorException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `contentpolicyexception.go` | stub | Exception / Error | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/exception/ContentPolicyException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `contentprocessorexception.go` | stub | Exception / Error | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/exception/ContentProcessorException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `contentstoreexception.go` | stub | Exception / Error | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/exception/ContentStoreException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/contentstore/policy/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `contentpolicy.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/ContentPolicy.java` | Translate Java class logic to idiomatic Go |
| `contentpolicycontext.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/ContentPolicyContext.java` | Translate Java class logic to idiomatic Go |
| `defaultdeletecontentpolicy.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/DefaultDeleteContentPolicy.java` | Translate Java class logic to idiomatic Go |
| `defaultdownloadcontentpolicy.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/DefaultDownloadContentPolicy.java` | Translate Java class logic to idiomatic Go |
| `defaultpostuploadcontentpolicy.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/DefaultPostUploadContentPolicy.java` | Translate Java class logic to idiomatic Go |
| `defaultpreuploadcontentpolicy.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/DefaultPreUploadContentPolicy.java` | Translate Java class logic to idiomatic Go |
| `mimecontentpolicy.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/MimeContentPolicy.java` | Translate Java class logic to idiomatic Go |
| `traversalcontentpolicy.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/TraversalContentPolicy.java` | Translate Java class logic to idiomatic Go |
| `whitelistcontentpolicy.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/policy/WhitelistContentPolicy.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/contentstore/processor/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `base64decodercontentprocessor.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/processor/Base64DecoderContentProcessor.java` | Translate Java class logic to idiomatic Go |
| `base64encodercontentprocessor.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/processor/Base64EncoderContentProcessor.java` | Translate Java class logic to idiomatic Go |
| `contentprocessor.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/processor/ContentProcessor.java` | Translate Java class logic to idiomatic Go |
| `contentprocessorcontext.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/processor/ContentProcessorContext.java` | Translate Java class logic to idiomatic Go |
| `dataurldecodercontentprocessor.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/processor/DataUrlDecoderContentProcessor.java` | Translate Java class logic to idiomatic Go |
| `dataurlencodercontentprocessor.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/processor/DataUrlEncoderContentProcessor.java` | Translate Java class logic to idiomatic Go |
| `imageresizecontentprocessor.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/processor/ImageResizeContentProcessor.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/contentstore/service/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `contentstoreservice.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/service/ContentStoreService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `filecontentstoreservice.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/service/FileContentStoreService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `s3contentstoreservice.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/service/S3ContentStoreService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/contentstore/util/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `contentpathrandomizer.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/util/ContentPathRandomizer.java` | Translate Java class logic to idiomatic Go |
| `contentpathsanitizer.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/util/ContentPathSanitizer.java` | Translate Java class logic to idiomatic Go |
| `contentpipe.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/util/ContentPipe.java` | Translate Java class logic to idiomatic Go |
| `defaultcontentpathrandomizer.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/util/DefaultContentPathRandomizer.java` | Translate Java class logic to idiomatic Go |
| `defaultcontentpathsanitizer.go` | stub | Module / Utility | `fineract-document/src/main/java/org/apache/fineract/infrastructure/contentstore/util/DefaultContentPathSanitizer.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/annotation/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `alternativeoperationid.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/annotation/AlternativeOperationId.java` | Translate Java class logic to idiomatic Go |
| `partialresponseparameters.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/annotation/PartialResponseParameters.java` | Translate Java class logic to idiomatic Go |
| `withflushmode.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/annotation/WithFlushMode.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/aop/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `flushmodeaspect.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/aop/FlushModeAspect.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/api/` (19 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `apifacingenum.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/ApiFacingEnum.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `apiparameterhelper.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/ApiParameterHelper.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `apirequestparameterhelper.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/ApiRequestParameterHelper.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `dateadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/DateAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `dateparam.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/DateParam.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `externalidadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/ExternalIdAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `idtyperesolver.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/IdTypeResolver.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `jodadatetimeadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/JodaDateTimeAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `jodamonthdayadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/JodaMonthDayAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `jsoncommand.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/JsonCommand.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `jsonquery.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/JsonQuery.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `localdateadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/LocalDateAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `localdatetimeadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/LocalDateTimeAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `localtimeadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/LocalTimeAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `mutableuriinfo.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/MutableUriInfo.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `offsetdatetimeadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/OffsetDateTimeAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `offsettimeadapter.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/OffsetTimeAdapter.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `parameterlistexclusionstrategy.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/ParameterListExclusionStrategy.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `parameterlistinclusionstrategy.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/ParameterListInclusionStrategy.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/core/api/jersey/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `pageableparamprovider.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/jersey/PageableParamProvider.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `pagination.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/jersey/Pagination.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/core/auditing/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `customauditinghandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/auditing/CustomAuditingHandler.java` | Translate Java class logic to idiomatic Go |
| `customdatetimeprovider.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/auditing/CustomDateTimeProvider.java` | Translate Java class logic to idiomatic Go |
| `jpaauditinghandlerregistrar.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/auditing/JpaAuditingHandlerRegistrar.java` | Translate Java class logic to idiomatic Go |
| `threadlocaldatetimeprovider.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/auditing/ThreadLocalDateTimeProvider.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/boot/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractapplicationlifecyclelogger.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/boot/FineractApplicationLifecycleLogger.java` | Translate Java class logic to idiomatic Go |
| `fineractliquibaseonlyapplicationconfiguration.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/boot/FineractLiquibaseOnlyApplicationConfiguration.java` | Translate Java class logic to idiomatic Go |
| `fineractprofiles.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/boot/FineractProfiles.java` | Translate Java class logic to idiomatic Go |
| `fineractwebapplicationconfiguration.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/boot/FineractWebApplicationConfiguration.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/component/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fetcherrule.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/component/FetcherRule.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/condition/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `enablefineracteventlistenercondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/EnableFineractEventListenerCondition.java` | Translate Java class logic to idiomatic Go |
| `enablefineracteventscondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/EnableFineractEventsCondition.java` | Translate Java class logic to idiomatic Go |
| `fineractexternaleventconfigcondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/FineractExternalEventConfigCondition.java` | Translate Java class logic to idiomatic Go |
| `fineractliquibaseonlyapplicationcondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/FineractLiquibaseOnlyApplicationCondition.java` | Translate Java class logic to idiomatic Go |
| `fineractmodevalidationcondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/FineractModeValidationCondition.java` | Translate Java class logic to idiomatic Go |
| `fineractpartitionjobconfigvalidationcondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/FineractPartitionJobConfigValidationCondition.java` | Translate Java class logic to idiomatic Go |
| `fineractremotejobmessagehandlercondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/FineractRemoteJobMessageHandlerCondition.java` | Translate Java class logic to idiomatic Go |
| `fineractvalidationcondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/FineractValidationCondition.java` | Translate Java class logic to idiomatic Go |
| `fineractwebapplicationcondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/FineractWebApplicationCondition.java` | Translate Java class logic to idiomatic Go |
| `profilecondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/ProfileCondition.java` | Translate Java class logic to idiomatic Go |
| `propertiescondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/PropertiesCondition.java` | Translate Java class logic to idiomatic Go |
| `springpropertiesfactory.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/condition/SpringPropertiesFactory.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/config/` (22 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractfineractmoduleproperties.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/config/AbstractFineractModuleProperties.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `apiauthorizationrules.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/ApiAuthorizationRules.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `apirequestmatcher.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/ApiRequestMatcher.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `commandparameterauthorizationmanager.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/CommandParameterAuthorizationManager.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `compatibilityconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/CompatibilityConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `contents3config.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/ContentS3Config.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `databaseunavailablefilterconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/DatabaseUnavailableFilterConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `explicitconfigurationpropertiesfactory.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/config/ExplicitConfigurationPropertiesFactory.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `fineractcorsconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/FineractCorsConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `fineractproperties.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/config/FineractProperties.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `fineractstartupvalidationconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/FineractStartupValidationConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `hikaricpconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/HikariCpConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `jdbcconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/JdbcConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `jdbctransactionconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/JdbcTransactionConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `mapstructmapperconfig.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/config/MapstructMapperConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `metricsconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/MetricsConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `okhttp3config.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/OkHttp3Config.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `securityconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/SecurityConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `securityvalidationconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/SecurityValidationConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `springconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/SpringConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `taskexecutorconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/TaskExecutorConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `taskexecutorconstant.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/config/TaskExecutorConstant.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/infrastructure/core/config/cache/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cacheconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/cache/CacheConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `specifiedcachesupportingcachemanager.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/cache/SpecifiedCacheSupportingCacheManager.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/infrastructure/core/config/jpa/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `entitymanagerfactorycustomizer.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/jpa/EntityManagerFactoryCustomizer.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `jpaconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/jpa/JPAConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `jpatransactionconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/jpa/JpaTransactionConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/infrastructure/core/data/` (15 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `apierrormessagearg.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/ApiErrorMessageArg.java` | Port response/template struct with `encoding/json` tags |
| `apiglobalerrorresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/ApiGlobalErrorResponse.java` | Port response/template struct with `encoding/json` tags |
| `apiparametererror.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/ApiParameterError.java` | Port response/template struct with `encoding/json` tags |
| `baseenumoptiondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/BaseEnumOptionData.java` | Port response/template struct with `encoding/json` tags |
| `commandprocessingresult.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/CommandProcessingResult.java` | Port response/template struct with `encoding/json` tags |
| `commandprocessingresultbuilder.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/CommandProcessingResultBuilder.java` | Port response/template struct with `encoding/json` tags |
| `commandprocessingsubresourceresult.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/CommandProcessingSubResourceResult.java` | Port response/template struct with `encoding/json` tags |
| `datavalidatorbuilder.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/DataValidatorBuilder.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `dateformat.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/DateFormat.java` | Port response/template struct with `encoding/json` tags |
| `enumoptiondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/EnumOptionData.java` | Port response/template struct with `encoding/json` tags |
| `genericenumlistconverter.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/GenericEnumListConverter.java` | Port response/template struct with `encoding/json` tags |
| `paginationparameters.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/PaginationParameters.java` | Port response/template struct with `encoding/json` tags |
| `paginationparametersdatavalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/PaginationParametersDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `stringenumoptiondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/StringEnumOptionData.java` | Port response/template struct with `encoding/json` tags |
| `uploadrequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/data/UploadRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/core/diagnostics/jpa/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `diagnosticsentitymanager.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/jpa/DiagnosticsEntityManager.java` | Translate Java class logic to idiomatic Go |
| `expressionquerycachecustomizer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/jpa/ExpressionQueryCacheCustomizer.java` | Translate Java class logic to idiomatic Go |
| `statementloggingcustomizer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/jpa/StatementLoggingCustomizer.java` | Translate Java class logic to idiomatic Go |
| `statementloggingcustomizercondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/jpa/StatementLoggingCustomizerCondition.java` | Translate Java class logic to idiomatic Go |
| `updatecallcachecustomizer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/jpa/UpdateCallCacheCustomizer.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/diagnostics/performance/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `measuringutil.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/MeasuringUtil.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/diagnostics/performance/sampling/core/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractsamplingservice.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/core/AbstractSamplingService.java` | Translate Java class logic to idiomatic Go |
| `inmemorysamplingservice.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/core/InMemorySamplingService.java` | Translate Java class logic to idiomatic Go |
| `noopsamplingservice.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/core/NoopSamplingService.java` | Translate Java class logic to idiomatic Go |
| `samplingconfiguration.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/core/SamplingConfiguration.java` | Translate Java class logic to idiomatic Go |
| `samplingdata.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/core/SamplingData.java` | Translate Java class logic to idiomatic Go |
| `samplingservice.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/core/SamplingService.java` | Translate Java class logic to idiomatic Go |
| `samplingservicefactory.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/core/SamplingServiceFactory.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/diagnostics/performance/sampling/output/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `samplingdataprinter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/output/SamplingDataPrinter.java` | Translate Java class logic to idiomatic Go |
| `samplingscheduler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/output/SamplingScheduler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/diagnostics/performance/sampling/support/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `samplingbeanpostprocessor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/support/SamplingBeanPostProcessor.java` | Translate Java class logic to idiomatic Go |
| `samplingenabledcondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/support/SamplingEnabledCondition.java` | Translate Java class logic to idiomatic Go |
| `samplingmethodinterceptor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/performance/sampling/support/SamplingMethodInterceptor.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/diagnostics/security/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `securityfilterchaindiagnostics.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/diagnostics/security/SecurityFilterChainDiagnostics.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/domain/` (22 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractauditablecustom.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/AbstractAuditableCustom.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `abstractauditablewithutcdatetimecustom.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/AbstractAuditableWithUTCDateTimeCustom.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `abstractpersistablecustom.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/AbstractPersistableCustom.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `actioncontext.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/ActionContext.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `auditablefieldsconstants.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/AuditableFieldsConstants.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `auditorawareimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/domain/AuditorAwareImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `base64encodedimage.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/Base64EncodedImage.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `batchrequestcontextholder.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/BatchRequestContextHolder.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `contextholder.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/ContextHolder.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `defaultplatformpasswordencoder.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/domain/DefaultPlatformPasswordEncoder.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emaildetail.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/domain/EmailDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externalid.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/ExternalId.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externalidconverter.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/domain/ExternalIdConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractcontext.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/FineractContext.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/FineractEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractplatformtenant.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/FineractPlatformTenant.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractplatformtenantconnection.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/FineractPlatformTenantConnection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractplatformtenantprojection.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/FineractPlatformTenantProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractrequestcontextholder.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/FineractRequestContextHolder.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `jdbcsupport.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/JdbcSupport.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `localdateinterval.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/LocalDateInterval.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tenantoidcconfig.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/domain/TenantOidcConfig.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/core/exception/` (23 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractidempotentcommandexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/AbstractIdempotentCommandException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `abstractplatformdomainruleexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/AbstractPlatformDomainRuleException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `abstractplatformexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/AbstractPlatformException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `abstractplatformresourcenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/AbstractPlatformResourceNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `abstractplatformserviceunavailableexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/AbstractPlatformServiceUnavailableException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `errorhandler.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/ErrorHandler.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `generalplatformdomainruleexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/GeneralPlatformDomainRuleException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `httpmessagenotreadableerrorcontroller.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/HttpMessageNotReadableErrorController.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `idempotentcommandprocessfailedexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/IdempotentCommandProcessFailedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `idempotentcommandprocesssucceedexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/IdempotentCommandProcessSucceedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `idempotentcommandprocessunderprocessingexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/IdempotentCommandProcessUnderProcessingException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidjsonexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/InvalidJsonException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jobisnotfoundornotenabledexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/JobIsNotFoundOrNotEnabledException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `multiexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/MultiException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformapidatavalidationexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/PlatformApiDataValidationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformdataintegrityexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/PlatformDataIntegrityException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platforminternalserverexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/PlatformInternalServerException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformrequestbodyitemlimitvalidationexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/PlatformRequestBodyItemLimitValidationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformserviceunavailableexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/PlatformServiceUnavailableException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `recoverableerror.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/RecoverableError.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `resourcenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/ResourceNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `unrecognizedqueryparamexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/UnrecognizedQueryParamException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `unsupportedparameterexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exception/UnsupportedParameterException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/core/exceptionmapper/` (35 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accessdeniedexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/AccessDeniedExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `badcredentialsexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/BadCredentialsExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `concurrencyfailureexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/ConcurrencyFailureExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `databasetransactionunavailableexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/DatabaseTransactionUnavailableExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `databasetransientresourceunavailableexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/DatabaseTransientResourceUnavailableExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `databaseunavailableexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/DatabaseUnavailableExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `databaseunavailablesupport.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/DatabaseUnavailableSupport.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `defaultexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/DefaultExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `fineractexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/FineractExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `idempotentcommandexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/IdempotentCommandExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidinstancetypemethodexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/InvalidInstanceTypeMethodExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidjsonexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/InvalidJsonExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidtenantidentifierexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/InvalidTenantIdentifierExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jakartaoptimisticlockexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/JakartaOptimisticLockExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jakartavalidationexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/JakartaValidationExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jobisnotfoundornotenabledexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/JobIsNotFoundOrNotEnabledExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jpaoptimisticlockexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/JpaOptimisticLockExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jsonpathexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/JsonPathExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jsonsyntaxexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/JsonSyntaxExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `malformedjsonexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/MalformedJsonExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `noauthorizationexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/NoAuthorizationExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `optimisticlockexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/OptimisticLockExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformapidatavalidationexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/PlatformApiDataValidationExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformdataintegrityexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/PlatformDataIntegrityExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformdomainruleexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/PlatformDomainRuleExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platforminternalserverexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/PlatformInternalServerExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformrequestbodyitemlimitvalidationexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/PlatformRequestBodyItemLimitValidationExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformresourcenotfoundexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/PlatformResourceNotFoundExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `platformserviceunavailableexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/PlatformServiceUnavailableExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `rollbacktransactionnotapprovedexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/RollbackTransactionNotApprovedExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `unauthenticateduserexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/UnAuthenticatedUserExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `unrecognizedqueryparamexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/UnrecognizedQueryParamExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `unsupportedcommandexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/UnsupportedCommandExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `unsupportedparameterexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/UnsupportedParameterExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `unsupporteroperationexceptionmapper.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/UnsupporterOperationExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/core/filters/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `batchcallhandler.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/BatchCallHandler.java` | Translate Java class logic to idiomatic Go |
| `batchfilter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/BatchFilter.java` | Translate Java class logic to idiomatic Go |
| `batchfilterchain.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/BatchFilterChain.java` | Translate Java class logic to idiomatic Go |
| `batchrequestpreprocessor.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/BatchRequestPreprocessor.java` | Translate Java class logic to idiomatic Go |
| `calleriptrackingfilter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/CallerIpTrackingFilter.java` | Translate Java class logic to idiomatic Go |
| `correlationheaderfilter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/CorrelationHeaderFilter.java` | Translate Java class logic to idiomatic Go |
| `databaseunavailablefilter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/DatabaseUnavailableFilter.java` | Translate Java class logic to idiomatic Go |
| `idempotencystorebatchfilter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/IdempotencyStoreBatchFilter.java` | Translate Java class logic to idiomatic Go |
| `idempotencystorefilter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/IdempotencyStoreFilter.java` | Translate Java class logic to idiomatic Go |
| `idempotencystorehelper.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/IdempotencyStoreHelper.java` | Translate Java class logic to idiomatic Go |
| `requestresponsefilter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/filters/RequestResponseFilter.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/http/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bodycachinghttpservletrequestwrapper.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/http/BodyCachingHttpServletRequestWrapper.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/jackson3/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jackson3objectmapperconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jackson3/Jackson3ObjectMapperConfig.java` | Translate Java class logic to idiomatic Go |
| `jackson3webformatmodule.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jackson3/Jackson3WebFormatModule.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/jersey/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jerseyconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/JerseyConfig.java` | Translate Java class logic to idiomatic Go |
| `jerseyjacksonconverterconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/JerseyJacksonConverterConfig.java` | Translate Java class logic to idiomatic Go |
| `jerseyjacksonobjectargumenthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/JerseyJacksonObjectArgumentHandler.java` | Translate Java class logic to idiomatic Go |
| `jsonlocaldatearrayformatwriterinterceptor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/JsonLocalDateArrayFormatWriterInterceptor.java` | Translate Java class logic to idiomatic Go |
| `partialresponsefilter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/PartialResponseFilter.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/jersey/converter/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `datejsonconverter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/converter/DateJsonConverter.java` | Translate Java class logic to idiomatic Go |
| `externalidjsonconverter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/converter/ExternalIdJsonConverter.java` | Translate Java class logic to idiomatic Go |
| `jsonconverter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/converter/JsonConverter.java` | Translate Java class logic to idiomatic Go |
| `localdatejsonconverter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/converter/LocalDateJsonConverter.java` | Translate Java class logic to idiomatic Go |
| `localdatetimejsonconverter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/converter/LocalDateTimeJsonConverter.java` | Translate Java class logic to idiomatic Go |
| `localtimejsonconverter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/converter/LocalTimeJsonConverter.java` | Translate Java class logic to idiomatic Go |
| `offsetdatetimejsonconverter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/converter/OffsetDateTimeJsonConverter.java` | Translate Java class logic to idiomatic Go |
| `offsettimejsonconverter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/converter/OffsetTimeJsonConverter.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/jersey/serializer/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dataqueriesjacksonmixins.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/DataqueriesJacksonMixins.java` | Translate Java class logic to idiomatic Go |
| `jacksondeserializeradapter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/JacksonDeserializerAdapter.java` | Translate Java class logic to idiomatic Go |
| `jacksonlocaldatebeanserializermodifier.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/JacksonLocalDateBeanSerializerModifier.java` | Translate Java class logic to idiomatic Go |
| `jacksonserializeradapter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/JacksonSerializerAdapter.java` | Translate Java class logic to idiomatic Go |
| `maskedvalueserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/MaskedValueSerializer.java` | Translate Java class logic to idiomatic Go |
| `securityapijacksonmixins.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/SecurityApiJacksonMixins.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/jersey/serializer/legacy/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jacksonlocaldatearraymodule.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/legacy/JacksonLocalDateArrayModule.java` | Translate Java class logic to idiomatic Go |
| `jacksonlocaldatearrayserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/legacy/JacksonLocalDateArraySerializer.java` | Translate Java class logic to idiomatic Go |
| `jacksonzoneddatetimeepochserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/legacy/JacksonZonedDateTimeEpochSerializer.java` | Translate Java class logic to idiomatic Go |
| `jsonlocaldatearrayformat.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/legacy/JsonLocalDateArrayFormat.java` | Translate Java class logic to idiomatic Go |
| `jsonzoneddatetimeepochformat.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/jersey/serializer/legacy/JsonZonedDateTimeEpochFormat.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/jpa/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `criteriaqueryfactory.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/jpa/CriteriaQueryFactory.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/logging/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `tenantidentifierloggingconverter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/logging/TenantIdentifierLoggingConverter.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/messaging/jms/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activemqmessagefactory.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/messaging/jms/ActiveMQMessageFactory.java` | Translate Java class logic to idiomatic Go |
| `messagefactory.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/messaging/jms/MessageFactory.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/persistence/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `aftertransactionwork.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/persistence/AfterTransactionWork.java` | Translate Java class logic to idiomatic Go |
| `databaseselectingpersistenceunitpostprocessor.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/persistence/DatabaseSelectingPersistenceUnitPostProcessor.java` | Translate Java class logic to idiomatic Go |
| `extendeddatasourcetransactionmanager.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/persistence/ExtendedDataSourceTransactionManager.java` | Translate Java class logic to idiomatic Go |
| `extendedjpatransactionmanager.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/persistence/ExtendedJpaTransactionManager.java` | Translate Java class logic to idiomatic Go |
| `flushmodehandler.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/persistence/FlushModeHandler.java` | Translate Java class logic to idiomatic Go |
| `transactionlifecyclecallback.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/persistence/TransactionLifecycleCallback.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/core/serialization/` (16 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/AbstractFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `abstractfromcommandjsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/serialization/AbstractFromCommandJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `apirequestjsonserializationsettings.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/ApiRequestJsonSerializationSettings.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `commandprocessingresultjsonserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/CommandProcessingResultJsonSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `commandserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/CommandSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `commandserializerdefaulttojson.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/CommandSerializerDefaultToJson.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `datatablecommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/DatatableCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `defaulttoapijsonserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/DefaultToApiJsonSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `excludenothingwithprettyprintingoffjsonserializergooglegson.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/ExcludeNothingWithPrettyPrintingOffJsonSerializerGoogleGson.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `fromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/FromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `fromcommandjsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/serialization/FromCommandJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `fromjsonhelper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/FromJsonHelper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `googlegsonserializerhelper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/GoogleGsonSerializerHelper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `jsonparserhelper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/JsonParserHelper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `throwableserialization.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/ThrowableSerialization.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `toapijsonserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/ToApiJsonSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/core/serialization/gson/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jsonexclude.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/gson/JsonExclude.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `jsonexcludeannotationbasedexclusionstrategy.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/gson/JsonExcludeAnnotationBasedExclusionStrategy.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `localdateadapter.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/serialization/gson/LocalDateAdapter.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/core/service/` (24 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abandonedconnectioncleanupshutdownlistener.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/AbandonedConnectionCleanupShutdownListener.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `commandparameterutil.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/CommandParameterUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `dataenricher.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/DataEnricher.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `dataenricherprocessor.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/DataEnricherProcessor.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `dateutils.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/DateUtils.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `defaultoption.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/DefaultOption.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalidfactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/ExternalIdFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `frequencytypeutil.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/FrequencyTypeUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `gmailbackedplatformemailservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/GmailBackedPlatformEmailService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `hashingservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/HashingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `ipaddressutils.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/IpAddressUtils.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `jdbctemplatefactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/JdbcTemplateFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `mathutil.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/MathUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `mdcwrapper.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/MDCWrapper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `page.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/Page.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `pagedlocalrequest.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/PagedLocalRequest.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `pagedrequest.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/PagedRequest.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `paginationhelper.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/PaginationHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `platformemailsendexception.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/PlatformEmailSendException.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `platformemailservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/PlatformEmailService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `searchparameters.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/SearchParameters.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `stringutil.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/StringUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `threadlocalcontextutil.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/ThreadLocalContextUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `transactionboundapplicationeventpublisher.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/TransactionBoundApplicationEventPublisher.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/core/service/database/` (20 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `databaseindependentqueryservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DatabaseIndependentQueryService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `databaseindexmapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DatabaseIndexMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `databasepassworddecryptor.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DatabasePasswordDecryptor.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `databasepasswordencryptor.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DatabasePasswordEncryptor.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `databasequeryservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DatabaseQueryService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `databasespecificsqlgenerator.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DatabaseSpecificSQLGenerator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `databasetype.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DatabaseType.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `databasetyperesolver.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DatabaseTypeResolver.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datasourcepertenantservicefactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/DataSourcePerTenantServiceFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `hikaridatasourcefactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/HikariDataSourceFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `indexdetail.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/IndexDetail.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `javatype.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/JavaType.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `jdbcjavatype.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/JdbcJavaType.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `mysqlqueryservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/MySQLQueryService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `postgresqlqueryservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/PostgreSQLQueryService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `routingdatasource.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/RoutingDataSource.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `routingdatasourceservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/RoutingDataSourceService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `routingdatasourceservicefactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/RoutingDataSourceServiceFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `sqloperator.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/SqlOperator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tomcatjdbcdatasourcepertenantservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/TomcatJdbcDataSourcePerTenantService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/core/service/database/metrics/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `tenantconnectionpoolmetricstracker.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/metrics/TenantConnectionPoolMetricsTracker.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantconnectionpoolmetricstrackerfactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/metrics/TenantConnectionPoolMetricsTrackerFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/core/service/migration/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `databaseawaremigrationcontextprovider.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/DatabaseAwareMigrationContextProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `extendedspringliquibase.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/ExtendedSpringLiquibase.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `extendedspringliquibasebuilder.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/ExtendedSpringLiquibaseBuilder.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `extendedspringliquibasefactory.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/ExtendedSpringLiquibaseFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `liquibasechangesetskipper.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/LiquibaseChangeSetSkipper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `schemaupgradeneededexception.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/SchemaUpgradeNeededException.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `skippedchangesetprecondition.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/SkippedChangeSetPrecondition.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantdatabasestateverifier.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/TenantDatabaseStateVerifier.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantdatabaseupgradeservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/TenantDatabaseUpgradeService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantdatasourcefactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/migration/TenantDataSourceFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantmodulerootfilter.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/TenantModuleRootFilter.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantpasswordencryptiontask.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/TenantPasswordEncryptionTask.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantreadonlypasswordencryptiontask.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/migration/TenantReadOnlyPasswordEncryptionTask.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/core/service/tenant/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jdbctenantdetailsservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/tenant/JdbcTenantDetailsService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantdetailsservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/tenant/TenantDetailsService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantmapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/tenant/TenantMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/infrastructure/core/validator/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `parseandvalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/validator/ParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `phonenumbervalidationservice.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/validator/PhoneNumberValidationService.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `phonenumbervalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/validator/PhoneNumberValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `validphonenumber.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/core/validator/ValidPhoneNumber.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/entityaccess/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractentityapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/api/FineractEntityApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fineractentityapiresourceconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/api/FineractEntityApiResourceConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/entityaccess/data/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractentitydatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/data/FineractEntityDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `fineractentityrelationdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/data/FineractEntityRelationData.java` | Port response/template struct with `encoding/json` tags |
| `fineractentitytoentitymappingdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/data/FineractEntityToEntityMappingData.java` | Port response/template struct with `encoding/json` tags |
| `fineractofficeentityaccessdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/data/FineractOfficeEntityAccessData.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/entityaccess/domain/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractentity.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntity.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentityaccesstype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityAccessType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentityrelation.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityRelation.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentityrelationrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityRelationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentityrelationrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityRelationRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentitytoentitymapping.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityToEntityMapping.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentitytoentitymappingidsview.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityToEntityMappingIdsView.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentitytoentitymappingrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityToEntityMappingRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentitytoentitymappingrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityToEntityMappingRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractentitytype.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/domain/FineractEntityType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/entityaccess/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractentityaccessnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/exception/FineractEntityAccessNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `fineractentitymappingconfigurationexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/exception/FineractEntityMappingConfigurationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `fineractentitytoentitymappingdateexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/exception/FineractEntityToEntityMappingDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `notofficespecificproductexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/exception/NotOfficeSpecificProductException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/entityaccess/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createentitytoentitymappingcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/handler/CreateEntityToEntityMappingCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteentitytoentitymappingcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/handler/DeleteEntityToEntityMappingCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateentitytoentitymappingcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/handler/UpdateEntityToEntityMappingCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/entityaccess/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractentityaccessreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/service/FineractEntityAccessReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fineractentityaccessreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/service/FineractEntityAccessReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fineractentityaccessutil.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/service/FineractEntityAccessUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fineractentityaccesswriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/service/FineractEntityAccessWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fineractentityaccesswriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/entityaccess/service/FineractEntityAccessWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fineractentityvisibilityservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/entityaccess/service/FineractEntityVisibilityService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/instancemode/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractinstancemodeconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/instancemode/api/FineractInstanceModeConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `instancemodeapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/instancemode/api/InstanceModeApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `instancemodeapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/instancemode/api/InstanceModeApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/instancemode/filter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractinstancemodeapifilter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/instancemode/filter/FineractInstanceModeApiFilter.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/openapi/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractopenapispecfilter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/openapi/FineractOpenApiSpecFilter.java` | Translate Java class logic to idiomatic Go |
| `fineractoperationidreader.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/openapi/FineractOperationIdReader.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/common/domain/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `conditiontype.go` | implemented | Domain enum | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/ConditionType.java` | Ported values, codes, parsing and valid-value enumeration |
| `dayofweektype.go` | implemented | Domain enum | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/DayOfWeekType.java` | Ported weekday codes and Go weekday conversion |
| `daysinmonthtype.go` | implemented | Domain enum | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/DaysInMonthType.java` | Ported actual/30-day counts and codes |
| `daysinyearcustomstrategytype.go` | implemented | Domain enum | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/DaysInYearCustomStrategyType.java` | Ported leap-year strategy codes and labels |
| `daysinyeartype.go` | implemented | Domain enum | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/DaysInYearType.java` | Ported actual/360/364/365-day counts and codes |
| `monthendduedatestrategy.go` | implemented | Domain enum | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/MonthEndDueDateStrategy.java` | Ported month-end strategies and roll-forward behavior |
| `monthlyduedateresolver.go` | implemented | Date utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/MonthlyDueDateResolver.java` | Ported anchored monthly dates, clamping, roll-forward and unrolling |
| `nthdaytype.go` | implemented | Domain enum | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/NthDayType.java` | Ported ordinal/day-of-month values and predicates |
| `periodfrequencytype.go` | implemented | Domain enum | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/domain/PeriodFrequencyType.java` | Ported persisted values, frequency predicates and integer values |

### `internal/portfolio/common/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commonenumerations.go` | implemented | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/service/CommonEnumerations.java` | Ported enum option construction and type lookup |
| `dropdownreadplatformservice.go` | implemented | Service interface | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/service/DropdownReadPlatformService.java` | Ported dropdown service contract |
| `dropdownreadplatformserviceimpl.go` | implemented | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/common/service/DropdownReadPlatformServiceImpl.java` | Ported ordered dropdown options |
| `validator.go` | implemented | Validator | `fineract-core/src/main/java/org/apache/fineract/portfolio/common/service/Validator.java` | Ported validation errors, change detection and exact rational comparison |

### `internal/portfolio/configuration/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractprogressiveloanbeanconfiguration.go` | stub | Wiring / DI | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/configuration/FineractProgressiveLoanBeanConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/util/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `installmentprocessinghelper.go` | stub | Module / Utility | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/util/InstallmentProcessingHelper.java` | Translate Java class logic to idiomatic Go |
| `memo.go` | stub | Module / Utility | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/util/Memo.java` | Translate Java class logic to idiomatic Go |

### `internal/util/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loopcontext.go` | implemented | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/util/LoopContext.java` | Define Go loop context contract |
| `loopguard.go` | implemented | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/util/LoopGuard.java` | Guard bounded do-while and while loops |
| `streamresponseutil.go` | implemented | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/util/StreamResponseUtil.java` | Stream HTTP responses safely and close owned readers |
| `streamutil.go` | implemented | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/util/StreamUtil.java` | Implement ordered folds and list-map merges |

### `internal/validation/constraints/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dateformat.go` | implemented | Validation config | `fineract-validation/src/main/java/org/apache/fineract/validation/constraints/DateFormat.java` | Define date-format validation metadata |
| `dateformatvalidator.go` | implemented | Validator | `fineract-validation/src/main/java/org/apache/fineract/validation/constraints/DateFormatValidator.java` | Validate Java date-time formatter pattern syntax |
| `enumvalue.go` | implemented | Validation config | `fineract-validation/src/main/java/org/apache/fineract/validation/constraints/EnumValue.java` | Define accepted enum values and message metadata |
| `enumvaluevalidator.go` | implemented | Validator | `fineract-validation/src/main/java/org/apache/fineract/validation/constraints/EnumValueValidator.java` | Validate enum values case-insensitively |
| `localdate.go` | implemented | Validation config | `fineract-validation/src/main/java/org/apache/fineract/validation/constraints/LocalDate.java` | Configure linked date, format and locale fields |
| `localdatevalidator.go` | implemented | Validator | `fineract-validation/src/main/java/org/apache/fineract/validation/constraints/LocalDateValidator.java` | Validate configured struct fields and parse dates |
| `locale.go` | implemented | Validation config | `fineract-validation/src/main/java/org/apache/fineract/validation/constraints/Locale.java` | Define locale validation metadata |
| `localevalidator.go` | implemented | Validator | `fineract-validation/src/main/java/org/apache/fineract/validation/constraints/LocaleValidator.java` | Validate normalized supported BCP 47 tags |

### `security/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accesstoken.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

