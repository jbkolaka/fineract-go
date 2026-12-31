# identity-access

> **Deployable Microservice** · **Wave 1 — Core Platform** · Default port: `:8080 (configurable via `ADDR`)`

Owns authentication, users (`m_appuser`), roles (`m_role`), permissions (`m_permission`), password history/validation policies, OAuth/JWT token issuance, 2FA, and tenant/security context. All other services validate HS256 bearer tokens issued here using `fineract-common/security`.

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 203 |
| Implemented Go files | 21 |
| Scaffold Go files (entrypoint placeholder) | 0 |
| Stub Go files (awaiting port) | 182 |
| SQL files (migrations + sqlc queries) | 4 |
| API resource files (planned) | 10 |
| Job / COB step files | 0 |
| Unique permission codes discovered | 3 |

## Source Fineract Modules Mapped Here

- fineract-security (70 files — auth, 2FA, OAuth/JWT, password encoding, security filters)
- fineract-provider (`useradministration`, `infrastructure/security`)
- fineract-core (`useradministration`, `infrastructure/security`)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/middleware.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/httpapi/server_test.go/` | 1 |
| `internal/infrastructure/dataintegrityerrorhandler.go/` | 1 |
| `internal/infrastructure/security/` | 108 |
| `internal/store/postgres/` | 6 |
| `internal/useradministration/api/` | 11 |
| `internal/useradministration/command/` | 1 |
| `internal/useradministration/data/` | 7 |
| `internal/useradministration/domain/` | 14 |
| `internal/useradministration/exception/` | 10 |
| `internal/useradministration/handler/` | 12 |
| `internal/useradministration/serialization/` | 1 |
| `internal/useradministration/service/` | 26 |
| `internal/useradministration/starter/` | 1 |
| `db/queries/` + `internal/store/postgres/migrations/` | 4 `.sql` |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Service | 46 |
| Domain / Repo | 29 |
| Exception / Error | 24 |
| API Resource | 21 |
| Data DTO | 18 |
| Module / Utility | 17 |
| Command Handler | 16 |
| Validator / Serialization | 12 |
| Store / sqlc | 6 |
| Wiring / DI | 4 |
| Constants | 3 |
| HTTP API | 2 |
| Command | 1 |
| Config | 1 |
| Entrypoint | 1 |
| Event | 1 |
| HTTP Test | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT signing/verification, core error/command/validation types).

**External / Cross-service integration:**
- PostgreSQL (`identity_access` DB). Consumed indirectly by every service via shared HS256 JWT secret (or JWKS in future hardening).

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string. |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | HS256 signing secret (`IDENTITY_JWT_SECRET` and `JWT_SECRET` fallbacks accepted). |
| `ADDR` | no | Listen address (default `:8080`). |
| `ACCESS_TOKEN_TTL` | no | Access token lifetime (default `1h`). |
| `MAX_LOGIN_RETRY_ATTEMPTS` | no | Lockout threshold (default `0`, disabled). |
| `FORCE_PASSWORD_RESET_ON_FIRST_LOGIN` | no | Force password renewal on first login (default `false`). |
| `TEST_DATABASE_URL` | test | Disposable PostgreSQL database for integration tests. |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Preserve existing working slice (auth, users, roles, permissions, password policy, `001_init.sql`, `internal/httpapi/server_test.go`).
- [ ] **2.** Complete `useradministration/*` remaining stubs: `command/`, `handler/`, `mapper/`, `serialization/`, `exception/`, password history enforcement, role enable/disable, self-service user flags.
- [ ] **3.** Complete `infrastructure/security/*` remaining stubs: 2FA (`twofactor`), OTP delivery hook (via `notifications-events`), OAuth2/OIDC provider support, token revocation/refresh, tenant resolver, brute-force lockout.
- [ ] **4.** Add `m_twofactor_configuration`, `twofactor_access_token`, `oauth_*`, `m_role_permission` full seed permissions catalog migration (parity with Fineract Liquibase).
- [ ] **5.** Consider migrating HS256 shared secret to RS256/EdDSA + `/.well-known/jwks.json` endpoint for zero-shared-secret microservice verification.
- [ ] **6.** Wire email/SMS notification events (password reset, OTP) to `notifications-events` (replacing current no-op `sendPasswordToEmail=true`).
- [ ] **7.** Add full unit + integration tests covering RBAC checks, password expiry/history, lockout, 2FA, and invalid token paths.

## HTTP API Endpoints

### Currently Implemented Routes

- `GET /healthz`
- `GET /readyz`
- `POST /v1/authentication`
- `GET /v1/users`
- `GET /v1/users/template`
- `GET /v1/users/{userId}`
- `POST /v1/users`
- `PUT /v1/users/{userId}`
- `DELETE /v1/users/{userId}`
- `POST /v1/users/{userId}/pwd`
- `GET /v1/roles`
- `POST /v1/roles`
- `GET /v1/roles/{roleId}`
- `PUT /v1/roles/{roleId}`
- `DELETE /v1/roles/{roleId}`
- `GET /v1/roles/{roleId}/permissions`
- `PUT /v1/roles/{roleId}/permissions`
- `POST /v1/roles/{roleId}`
- `GET /v1/permissions`
- `PUT /v1/permissions`

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/infrastructure/security/api/authenticationapiresource.go` | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/AuthenticationApiResource.java` | `/v1/authentication` |
| `internal/infrastructure/security/api/tenantoidcconfigapiresource.go` | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/TenantOidcConfigApiResource.java` | `/v1/tenants/{tenantId}/oidc-config` |
| `internal/infrastructure/security/api/twofactorapiresource.go` | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/TwoFactorApiResource.java` | `/v1/twofactor`, `validate`, `invalidate` |
| `internal/infrastructure/security/api/twofactorconfigurationapiresource.go` | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/TwoFactorConfigurationApiResource.java` | `/v1/twofactor/configure` |
| `internal/infrastructure/security/api/userdetailsapiresource.go` | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/UserDetailsApiResource.java` | `/v1/userdetails` |
| `internal/useradministration/api/forgotpasswordapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/ForgotPasswordApiResource.java` | `/v1/password`, `/forgot` |
| `internal/useradministration/api/passwordpreferencesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/PasswordPreferencesApiResource.java` | `/template` |
| `internal/useradministration/api/permissionsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/PermissionsApiResource.java` | `/v1/permissions` |
| `internal/useradministration/api/rolesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/RolesApiResource.java` | `/v1/roles`, `{roleId}`, `{roleId}/permissions` |
| `internal/useradministration/api/usersapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/UsersApiResource.java` | `/v1/users`, `{userId}`, `template`, `{userId}/pwd`, `downloadtemplate`, `uploadtemplate` |

## Database Tables & Migrations

### Already Migrated Tables

`m_office`, `m_staff`, `m_appuser`, `m_role`, `m_permission`, `m_appuser_role`, `m_role_permission`, `m_appuser_previous_password`, `m_password_validation_policy`

### Existing SQL Files

- `db/queries/permissions.sql`
- `db/queries/roles.sql`
- `db/queries/users.sql`
- `internal/store/postgres/migrations/001_init.sql`

### Fineract Liquibase Tables to Review / Port (18 matched)

`m_appuser`, `m_appuser_previous_password`, `m_appuser_role`, `m_office`, `m_office_transaction`, `m_password_validation_policy`, `m_permission`, `m_role`, `m_role_permission`, `m_selfservice_beneficiaries_tpt`, `m_selfservice_user_client_mapping`, `m_staff`, `m_staff_assignment_history`, `oauth_access_token`, `oauth_client_details`, `oauth_refresh_token`, `twofactor_access_token`, `twofactor_configuration`

## Permissions Discovered (3)

`CREATE_CLIENT`, `CREATE_GUARANTOR`, `READ_PERMISSION`

## Notes & Scope Guidance

Passwords already support Spring `DelegatingPasswordEncoder` prefixes (`{bcrypt}`, `{noop}`) for seamless data migration from existing Fineract databases.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (203 Go files)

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

### `internal/infrastructure/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dataintegrityerrorhandler.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/DataIntegrityErrorHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/security/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `authenticateduser.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `package-info.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/package-info.java` | Translate Java class logic to idiomatic Go |
| `password.go` | implemented | Module / Utility | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/infrastructure/security/api/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `authenticationapiresource.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/AuthenticationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `authenticationapiresourceswagger.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/AuthenticationApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `logincontroller.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/LoginController.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `tenantoidcconfigapiresource.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/TenantOidcConfigApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `twofactorapiresource.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/TwoFactorApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `twofactorapiresourceswagger.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/TwoFactorApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `twofactorconfigurationapiresource.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/TwoFactorConfigurationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `twofactorconfigurationapiresourceswagger.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/TwoFactorConfigurationApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `userdetailsapiresource.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/UserDetailsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `userdetailsapiresourceswagger.go` | stub | API Resource | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/api/UserDetailsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/security/command/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `invalidatetfaccesstokencommandhandler.go` | stub | Command Handler | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/command/InvalidateTFAccessTokenCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatetwofactorconfigcommandhandler.go` | stub | Command Handler | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/command/UpdateTwoFactorConfigCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/security/config/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `authorizationserverconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/config/AuthorizationServerConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `dynamicjwtissuerauthenticationmanagerresolver.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/config/DynamicJwtIssuerAuthenticationManagerResolver.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `oidcfederationsecurityconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/config/OidcFederationSecurityConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/infrastructure/security/constants/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `tenantconstants.go` | stub | Constants | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/constants/TenantConstants.java` | Port exported Go constants & typed enums |
| `twofactorconfigurationconstants.go` | stub | Constants | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/constants/TwoFactorConfigurationConstants.java` | Port exported Go constants & typed enums |
| `twofactorconstants.go` | stub | Constants | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/constants/TwoFactorConstants.java` | Port exported Go constants & typed enums |

### `internal/infrastructure/security/converter/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractjwtauthenticationtokenconverter.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/converter/FineractJwtAuthenticationTokenConverter.java` | Translate Java class logic to idiomatic Go |
| `fineractoidcjwtauthenticationconverter.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/converter/FineractOidcJwtAuthenticationConverter.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/security/data/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accesstokendata.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/AccessTokenData.java` | Port response/template struct with `encoding/json` tags |
| `authenticatedoauthuserdata.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/AuthenticatedOauthUserData.java` | Port response/template struct with `encoding/json` tags |
| `authenticateduserdata.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/AuthenticatedUserData.java` | Port response/template struct with `encoding/json` tags |
| `fineractjwtauthenticationtoken.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/FineractJwtAuthenticationToken.java` | Port response/template struct with `encoding/json` tags |
| `fineractoidcuser.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/FineractOidcUser.java` | Port response/template struct with `encoding/json` tags |
| `oidctokenroles.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/OidcTokenRoles.java` | Port response/template struct with `encoding/json` tags |
| `otpdeliverymethod.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/OTPDeliveryMethod.java` | Port response/template struct with `encoding/json` tags |
| `otpmetadata.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/OTPMetadata.java` | Port response/template struct with `encoding/json` tags |
| `otprequest.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/OTPRequest.java` | Port response/template struct with `encoding/json` tags |
| `platformrequestlog.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/PlatformRequestLog.java` | Port response/template struct with `encoding/json` tags |
| `tenantauthenticationdetails.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/TenantAuthenticationDetails.java` | Port response/template struct with `encoding/json` tags |
| `tenantoidcconfigdata.go` | stub | Data DTO | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/TenantOidcConfigData.java` | Port response/template struct with `encoding/json` tags |
| `twofactorconfigurationvalidator.go` | stub | Validator / Serialization | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/data/TwoFactorConfigurationValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/security/domain/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `basicpasswordencodableplatformuser.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/domain/BasicPasswordEncodablePlatformUser.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `oidcfederationtype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/domain/OidcFederationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `otprequestrepository.go` | stub | Domain / Repo | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/domain/OTPRequestRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `platformuser.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/domain/PlatformUser.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `platformuserrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/domain/PlatformUserRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tfaccesstoken.go` | stub | Domain / Repo | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/domain/TFAccessToken.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tfaccesstokenrepository.go` | stub | Domain / Repo | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/domain/TFAccessTokenRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `twofactorconfiguration.go` | stub | Domain / Repo | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/domain/TwoFactorConfiguration.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `twofactorconfigurationrepository.go` | stub | Domain / Repo | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/domain/TwoFactorConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/security/event/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `tenantoidcconfigchangedevent.go` | stub | Event | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/event/TenantOidcConfigChangedEvent.java` | Port event payload & transactional outbox emitter |

### `internal/infrastructure/security/exception/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accesstokeninvalidiexception.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/AccessTokenInvalidIException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `escapesqlliteralexception.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/EscapeSqlLiteralException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `forcepasswordresetexception.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/ForcePasswordResetException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `inputvalidationexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/exception/InputValidationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidinstancetypemethodexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/exception/InvalidInstanceTypeMethodException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidtenantidentifierexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/exception/InvalidTenantIdentifierException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `noauthorizationexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/exception/NoAuthorizationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `oidcusernotfoundexception.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/OidcUserNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `otpdeliverymethodinvalidexception.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/OTPDeliveryMethodInvalidException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `otptokeninvalidexception.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/OTPTokenInvalidException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `passwordresetrequiredexception.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/PasswordResetRequiredException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `passwordresetrequiredexceptionmapper.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/PasswordResetRequiredExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `resetpasswordexception.go` | stub | Exception / Error | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/exception/ResetPasswordException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `sqlvalidationexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/exception/SqlValidationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/security/filter/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdatefilter.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/filter/BusinessDateFilter.java` | Translate Java class logic to idiomatic Go |
| `databaseunavailableawareauthenticationentrypoint.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/filter/DatabaseUnavailableAwareAuthenticationEntryPoint.java` | Translate Java class logic to idiomatic Go |
| `oidctenantawarefilter.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/filter/OidcTenantAwareFilter.java` | Translate Java class logic to idiomatic Go |
| `tenantawareauthenticationfilter.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/filter/TenantAwareAuthenticationFilter.java` | Translate Java class logic to idiomatic Go |
| `tenantawarebasicauthenticationfilter.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/filter/TenantAwareBasicAuthenticationFilter.java` | Translate Java class logic to idiomatic Go |
| `twofactorauthenticationfilter.go` | stub | Module / Utility | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/filter/TwoFactorAuthenticationFilter.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/security/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `oidcauthenticationsuccesshandler.go` | stub | Command Handler | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/handler/OidcAuthenticationSuccessHandler.java` | Implement permission check & dispatch to write service |
| `oidclogoutsuccesshandler.go` | stub | Command Handler | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/handler/OidcLogoutSuccessHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/security/service/` (31 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accesstokengenerationservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/AccessTokenGenerationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `authtenantdetailsservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/AuthTenantDetailsService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `authtenantdetailsservicejdbc.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/AuthTenantDetailsServiceJdbc.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `customauthenticationfailurehandler.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/CustomAuthenticationFailureHandler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fineractoidcuserservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/FineractOidcUserService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `inputvalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/InputValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loginattempteventlistener.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/service/LoginAttemptEventListener.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `oidcappuserresolutionservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/OidcAppUserResolutionService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `oidcappuserresolutionserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/service/OidcAppUserResolutionServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `passwordencryptor.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/PasswordEncryptor.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `platformpasswordencoder.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/PlatformPasswordEncoder.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `platformsecuritycontext.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/PlatformSecurityContext.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `platformuserdetailschecker.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/service/PlatformUserDetailsChecker.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `platformuserdetailsservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/PlatformUserDetailsService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `platformuserrightscontext.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/PlatformUserRightsContext.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `randomotpgenerator.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/RandomOTPGenerator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `randompasswordgenerator.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/RandomPasswordGenerator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `springsecurityplatformsecuritycontext.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/SpringSecurityPlatformSecurityContext.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `sqlinjectionpreventerservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/SqlInjectionPreventerService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `sqlinjectionpreventerserviceimpl.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/SqlInjectionPreventerServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `sqlvalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/service/SqlValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `temporarypasswordawareauthenticationprovider.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/service/TemporaryPasswordAwareAuthenticationProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantawarejpaplatformuserdetailsservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/TenantAwareJpaPlatformUserDetailsService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `tenantoidcconfigrepository.go` | stub | Domain / Repo | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/TenantOidcConfigRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tenantoidcconfigrepositoryjdbc.go` | stub | Domain / Repo | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/TenantOidcConfigRepositoryJdbc.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tenantoidcconfigservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/TenantOidcConfigService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `twofactorconfigurationservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/TwoFactorConfigurationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `twofactorconfigurationserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/service/TwoFactorConfigurationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `twofactorservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/TwoFactorService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `twofactorserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/security/service/TwoFactorServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `uuidaccesstokengenerationservice.go` | stub | Service | `fineract-security/src/main/java/org/apache/fineract/infrastructure/security/service/UUIDAccessTokenGenerationService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/security/utils/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `columnvalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/ColumnValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `defaultinputvalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/DefaultInputValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `defaultsqlvalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/DefaultSqlValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `encryptionutil.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/EncryptionUtil.java` | Translate Java class logic to idiomatic Go |
| `logparameterescapeutil.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/LogParameterEscapeUtil.java` | Translate Java class logic to idiomatic Go |
| `sqlbuilder.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/SQLBuilder.java` | Translate Java class logic to idiomatic Go |
| `sqlcommandcondition.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/SQLCommandCondition.java` | Translate Java class logic to idiomatic Go |
| `sqlidentifiervalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/SqlIdentifierValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `tablecolumnreader.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/security/utils/TableColumnReader.java` | Translate Java class logic to idiomatic Go |

### `internal/store/postgres/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `db.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `models.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `permissions.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `roles.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `store.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `users.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/useradministration/api/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `appuserapiconstant.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/AppUserApiConstant.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `forgotpasswordapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/ForgotPasswordApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `passwordpreferencesapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/useradministration/api/PasswordPreferencesApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `passwordpreferencesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/PasswordPreferencesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `passwordpreferencesapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/PasswordPreferencesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `permissionsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/PermissionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `permissionsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/PermissionsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `rolesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/RolesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `rolesapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/RolesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `usersapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/UsersApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `usersapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/useradministration/api/UsersApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/useradministration/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `permissionscommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/useradministration/command/PermissionsCommand.java` | Define Go command struct & JSON parsing |

### `internal/useradministration/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `appuserdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/useradministration/data/AppUserData.java` | Port response/template struct with `encoding/json` tags |
| `passwordpreferencesdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/useradministration/data/PasswordPreferencesDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `passwordvalidationpolicydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/useradministration/data/PasswordValidationPolicyData.java` | Port response/template struct with `encoding/json` tags |
| `permissiondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/useradministration/data/PermissionData.java` | Port response/template struct with `encoding/json` tags |
| `roledata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/useradministration/data/RoleData.java` | Port response/template struct with `encoding/json` tags |
| `rolepermissionsdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/useradministration/data/RolePermissionsData.java` | Port response/template struct with `encoding/json` tags |
| `user.go` | implemented | Data DTO | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/useradministration/domain/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `appuser.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/useradministration/domain/AppUser.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `appuserpreviouspassword.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/domain/AppUserPreviousPassword.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `appuserpreviouspasswordrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/domain/AppUserPreviousPasswordRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `appuserrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/useradministration/domain/AppUserRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `appuserrepositorywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/useradministration/domain/AppUserRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `jpauserdomainservice.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/domain/JpaUserDomainService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `passwordvalidationpolicy.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/domain/PasswordValidationPolicy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `passwordvalidationpolicyrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/domain/PasswordValidationPolicyRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `permission.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/useradministration/domain/Permission.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `permissionrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/domain/PermissionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `role.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/useradministration/domain/Role.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `rolerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/domain/RoleRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `user.go` | implemented | Domain / Repo | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `userdomainservice.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/domain/UserDomainService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/useradministration/exception/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `errors.go` | implemented | Exception / Error | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `passwordmustbedifferentexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/useradministration/exception/PasswordMustBeDifferentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `passwordpreviouslyusedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/useradministration/exception/PasswordPreviouslyUsedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `passwordvalidationpolicynotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/useradministration/exception/PasswordValidationPolicyNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `permissionnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/useradministration/exception/PermissionNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `roleassociatedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/useradministration/exception/RoleAssociatedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `rolenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/useradministration/exception/RoleNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `unauthenticateduserexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/useradministration/exception/UnAuthenticatedUserException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `usernamealreadyexistsexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/useradministration/exception/UsernameAlreadyExistsException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `usernotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/useradministration/exception/UserNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/useradministration/handler/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `changeuserpasswordcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/ChangeUserPasswordCommandHandler.java` | Implement permission check & dispatch to write service |
| `createrolecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/CreateRoleCommandHandler.java` | Implement permission check & dispatch to write service |
| `createusercommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/CreateUserCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleterolecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/DeleteRoleCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteusercommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/DeleteUserCommandHandler.java` | Implement permission check & dispatch to write service |
| `disablerolecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/DisableRoleCommandHandler.java` | Implement permission check & dispatch to write service |
| `enablerolecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/EnableRoleCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatemakercheckerpermissionscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/UpdateMakerCheckerPermissionsCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatepasswordpreferencescommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/UpdatePasswordPreferencesCommandHandler.java` | Implement permission check & dispatch to write service |
| `updaterolecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/UpdateRoleCommandHandler.java` | Implement permission check & dispatch to write service |
| `updaterolepermissionscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/UpdateRolePermissionsCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateusercommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/useradministration/handler/UpdateUserCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/useradministration/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `permissionscommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/useradministration/serialization/PermissionsCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/useradministration/service/` (26 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `appuserconstants.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/useradministration/service/AppUserConstants.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `appuserreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/AppUserReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `appuserreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/AppUserReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `appuserwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/AppUserWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `appuserwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/AppUserWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `forgotpasswordservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/ForgotPasswordService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `forgotpasswordserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/ForgotPasswordServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `helpers.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `passwordpreferenceswriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/PasswordPreferencesWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `passwordpreferenceswriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/PasswordPreferencesWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `passwordvalidationpolicyreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/PasswordValidationPolicyReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `passwordvalidationpolicyreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/PasswordValidationPolicyReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `permission_service.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `permissionreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/PermissionReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `permissionreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/PermissionReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `permissionwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/PermissionWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `permissionwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/PermissionWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `role_service.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `roledatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/RoleDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `rolereadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/RoleReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `rolereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/RoleReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `rolewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/RoleWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `rolewriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/RoleWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `user_service.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `userdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/useradministration/service/UserDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `validator.go` | implemented | Validator / Serialization | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/useradministration/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `useradministrationconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/useradministration/starter/UserAdministrationConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

