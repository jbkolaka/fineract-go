# reporting

> **Deployable Microservice (skeleton)** · **Wave 5 — Analytics, Templates & Surveys** · Default port: `:8080 (configurable via `ADDR`)`

Owns stretchy/parameterized reports (`m_report`, `m_report_parameter`), ad-hoc SQL queries (`m_adhoc`), document/message templates (`m_template`), data queries / dynamic datatables (`x_registered_table`, `m_entity_datatable_check`), Social Performance Management (`spm`: surveys, scorecards, PPI lookup tables), and `infrastructure/survey`.

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 268 |
| Implemented Go files | 0 |
| Scaffold Go files (entrypoint placeholder) | 1 |
| Stub Go files (awaiting port) | 267 |
| SQL files (migrations + sqlc queries) | 0 |
| API resource files (planned) | 13 |
| Job / COB step files | 0 |
| Unique permission codes discovered | 0 |

## Source Fineract Modules Mapped Here

- fineract-report (6 files — reporting core)
- fineract-provider (`adhocquery`, `spm`, `template`, `infrastructure/dataqueries`, `infrastructure/reportmailingjob`, `infrastructure/survey`)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/adhocquery/api/` | 2 |
| `internal/adhocquery/data/` | 2 |
| `internal/adhocquery/domain/` | 3 |
| `internal/adhocquery/exception/` | 1 |
| `internal/adhocquery/handler/` | 3 |
| `internal/adhocquery/service/` | 5 |
| `internal/adhocquery/starter/` | 1 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/infrastructure/dataintegrityerrorhandler.go/` | 1 |
| `internal/infrastructure/dataqueries/` | 99 |
| `internal/infrastructure/report/` | 6 |
| `internal/infrastructure/reportmailingjob/` | 39 |
| `internal/infrastructure/survey/` | 31 |
| `internal/spm/api/` | 3 |
| `internal/spm/data/` | 8 |
| `internal/spm/domain/` | 10 |
| `internal/spm/exception/` | 3 |
| `internal/spm/service/` | 5 |
| `internal/spm/starter/` | 1 |
| `internal/spm/util/` | 4 |
| `internal/store/postgres/` | 1 |
| `internal/template/api/` | 1 |
| `internal/template/command/` | 3 |
| `internal/template/data/` | 10 |
| `internal/template/domain/` | 8 |
| `internal/template/exception/` | 3 |
| `internal/template/handler/` | 3 |
| `internal/template/mapper/` | 3 |
| `internal/template/service/` | 6 |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Service | 72 |
| Data DTO | 53 |
| Domain / Repo | 42 |
| API Resource | 27 |
| Command Handler | 26 |
| Exception / Error | 17 |
| Validator / Serialization | 8 |
| Mapper | 7 |
| Module / Utility | 5 |
| Command | 3 |
| Wiring / DI | 3 |
| Config | 1 |
| Constants | 1 |
| Entrypoint | 1 |
| HTTP API | 1 |
| Store / sqlc | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT verification, validation, errors).

**External / Cross-service integration:**
- PostgreSQL (`reporting` DB — ideally backed by read-replicas/materialized views of operational services). Sends mailing job outputs through `notifications-events`.

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string (prefer read-replica role for reporting queries). |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification. |
| `ADDR` | no | Listen address (default `:8080`). |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Wire `cmd/server/main.go`, `internal/config/config.go`, `internal/httpapi/server.go`, `internal/store/postgres/store.go`, and `sqlc.yaml`.
- [ ] **2.** Port Liquibase schema migrations for `stretchy_report`, `stretchy_parameter`, `m_adhoc`, `m_template`, `m_survey_*`, `m_ppi_*`, `x_registered_table`, `m_entity_datatable_check`, `m_report_mailing_job`.
- [ ] **3.** Port `internal/adhocquery/*` (CRUD, safe parameterized SQL execution with strict read-only role + query allowlist/timeout).
- [ ] **4.** Port `internal/template/*` (Go `text/template` / Mustache rendering replacing Java Mustache/Freemarker, with strict sandboxing).
- [ ] **5.** Port `internal/infrastructure/dataqueries/*` (dynamic datatables metadata, entity-datatable checks, report execution engines: JSON/CSV/PDF/XLS).
- [ ] **6.** Port `internal/spm/*` and `internal/infrastructure/survey/*` (surveys, questions, responses, likelihoods, scorecards, PPI lookup calculations).
- [ ] **7.** Port report mailing jobs (export report → dispatch attachment/link via `notifications-events`).
- [ ] **8.** Design strict SQL injection prevention (parameterized queries + read-only DB role + table/column allowlists) before enabling ad-hoc/stretchy report execution.
- [ ] **9.** Add unit + integration tests for report parameter binding, CSV/JSON streaming exports, template rendering, and survey scoring math.

## HTTP API Endpoints

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/adhocquery/api/adhocapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/api/AdHocApiResource.java` | `/v1/adhocquery`, `template`, `{adHocId}` |
| `internal/infrastructure/dataqueries/api/datatablesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/DatatablesApiResource.java` | `/v1/datatables`, `{datatableName}`, `register/{datatable}/{apptable}`, `deregister/{datatable}`, `{datatable}`, `{datatable}/query` (+2 more) |
| `internal/infrastructure/dataqueries/api/entitydatatablechecksapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/EntityDatatableChecksApiResource.java` | `/v1/entityDatatableChecks`, `template`, `{entityDatatableCheckId}` |
| `internal/infrastructure/dataqueries/api/reportsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/ReportsApiResource.java` | `/v1/reports`, `{id}`, `template` |
| `internal/infrastructure/dataqueries/api/runreportsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/RunreportsApiResource.java` | `/v1/runreports`, `/availableExports/{reportName}`, `{reportName}` |
| `internal/infrastructure/reportmailingjob/api/reportmailingjobapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/api/ReportMailingJobApiResource.java` | `{entityId}`, `template` |
| `internal/infrastructure/survey/api/likelihoodapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/LikelihoodApiResource.java` | `/v1/likelihood`, `{ppiName}`, `{ppiName}/{likelihoodId}` |
| `internal/infrastructure/survey/api/povertylineapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/PovertyLineApiResource.java` | `/v1/povertyLine`, `{ppiName}`, `{ppiName}/{likelihoodId}` |
| `internal/infrastructure/survey/api/surveyapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/SurveyApiResource.java` | `/v1/survey`, `{surveyName}`, `{surveyName}/{apptableId}`, `{surveyName}/{clientId}`, `{surveyName}/{clientId}/{entryId}`, `register/{surveyName}/{apptable}` (+1 more) |
| `internal/spm/api/lookuptableapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/spm/api/LookupTableApiResource.java` | `/v1/surveys/{surveyId}/lookuptables`, `/{key}` |
| `internal/spm/api/scorecardapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/spm/api/ScorecardApiResource.java` | `/v1/surveys/scorecards`, `{surveyId}`, `{surveyId}/clients/{clientId}`, `clients/{clientId}` |
| `internal/spm/api/spmapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/spm/api/SpmApiResource.java` | `/v1/surveys`, `/{id}` |
| `internal/template/api/templatesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/template/api/TemplatesApiResource.java` | `/v1/templates`, `{templateId}`, `{templateId}/template` |

## Database Tables & Migrations

### Fineract Liquibase Tables to Review / Port (18 matched)

`m_adhoc`, `m_entity_datatable_check`, `m_report_mailing_job`, `m_report_mailing_job_configuration`, `m_report_mailing_job_run_history`, `m_survey_components`, `m_survey_lookup_tables`, `m_survey_questions`, `m_survey_responses`, `m_survey_scorecards`, `m_surveys`, `m_template`, `m_template_m_templatemappers`, `m_templatemappers`, `stretchy_parameter`, `stretchy_report`, `stretchy_report_parameter`, `x_registered_table`

## Notes & Scope Guidance

Currently a complete skeleton (0 implemented files). Security priority: NEVER execute interpolated user SQL; enforce read-only PostgreSQL role, timeouts, row limits, and strict parameter typing.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (268 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `cmd/server/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `main.go` | scaffold | Entrypoint | — (Go-native) | Wire DB pool, config, routes, graceful shutdown |

### `internal/adhocquery/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adhocapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/api/AdHocApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `adhocjsoninputparams.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/api/AdHocJsonInputParams.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/adhocquery/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adhocdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/data/AdHocData.java` | Port response/template struct with `encoding/json` tags |
| `adhocrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/data/AdHocRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/adhocquery/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adhoc.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/domain/AdHoc.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `adhocrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/domain/AdHocRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportrunfrequency.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/domain/ReportRunFrequency.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/adhocquery/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adhocnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/exception/AdHocNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/adhocquery/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createadhoccommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/handler/CreateAdHocCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteadhoccommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/handler/DeleteAdHocCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateadhoccommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/handler/UpdateAdHocCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/adhocquery/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adhocdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/service/AdHocDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `adhocreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/service/AdHocReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `adhocreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/service/AdHocReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `adhocwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/service/AdHocWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `adhocwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/service/AdHocWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/adhocquery/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adhocqueryconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/adhocquery/starter/AdhocQueryConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/config/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `config.go` | stub | Config | — (Go-native) | Load and validate env vars (`DATABASE_URL`, JWT secret, `ADDR`) |

### `internal/httpapi/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `server.go` | stub | HTTP API | — (Go-native) | Register `net/http` routes, JWT auth middleware, RBAC checks, error mapper |

### `internal/infrastructure/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dataintegrityerrorhandler.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/DataIntegrityErrorHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/dataqueries/api/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `datatableapiconstant.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/DataTableApiConstant.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `datatablesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/DatatablesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `datatablesapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/DatatablesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `entitydatatablechecksapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/EntityDatatableChecksApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `entitydatatablechecksapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/EntityDatatableChecksApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `reportsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/ReportsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `reportsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/ReportsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `runreportsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/RunreportsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `runreportsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/api/RunreportsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/dataqueries/data/` (19 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `columnfilter.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ColumnFilter.java` | Port response/template struct with `encoding/json` tags |
| `datatablechecksdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/DatatableChecksData.java` | Port response/template struct with `encoding/json` tags |
| `datatablecheckstatusdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/DatatableCheckStatusData.java` | Port response/template struct with `encoding/json` tags |
| `datatabledata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/DatatableData.java` | Port response/template struct with `encoding/json` tags |
| `datatablevalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/DataTableValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `entitydatatablechecksdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/EntityDataTableChecksData.java` | Port response/template struct with `encoding/json` tags |
| `entitydatatablecheckstemplatedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/EntityDataTableChecksTemplateData.java` | Port response/template struct with `encoding/json` tags |
| `entitytables.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/EntityTables.java` | Port response/template struct with `encoding/json` tags |
| `genericresultsetdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/GenericResultsetData.java` | Port response/template struct with `encoding/json` tags |
| `reportdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ReportData.java` | Port response/template struct with `encoding/json` tags |
| `reportdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ReportDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `reportexporttype.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ReportExportType.java` | Port response/template struct with `encoding/json` tags |
| `reportparameterdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ReportParameterData.java` | Port response/template struct with `encoding/json` tags |
| `reportparameterjoindata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ReportParameterJoinData.java` | Port response/template struct with `encoding/json` tags |
| `reportparameters.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ReportParameters.java` | Port response/template struct with `encoding/json` tags |
| `resultsetcolumnheaderdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ResultsetColumnHeaderData.java` | Port response/template struct with `encoding/json` tags |
| `resultsetcolumnvaluedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ResultsetColumnValueData.java` | Port response/template struct with `encoding/json` tags |
| `resultsetrowdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/ResultsetRowData.java` | Port response/template struct with `encoding/json` tags |
| `statusenum.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/data/StatusEnum.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/dataqueries/domain/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `entitydatatablechecks.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/EntityDatatableChecks.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `entitydatatablechecksrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/EntityDatatableChecksRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `registereddatatable.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/RegisteredDatatable.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `registereddatatablerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/RegisteredDatatableRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `report.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/Report.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportparameter.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/ReportParameter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportparameterrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/ReportParameterRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportparameterusage.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/ReportParameterUsage.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportparameterusagerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/ReportParameterUsageRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/ReportRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/ReportRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reporttype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/domain/ReportType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/dataqueries/exception/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `datatableentryrequiredexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/exception/DatatableEntryRequiredException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `datatablenotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/exception/DatatableNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `datatablesystemerrorexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/exception/DatatableSystemErrorException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `entitydatatablecheckalreadyexistsexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/exception/EntityDatatableCheckAlreadyExistsException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `entitydatatablechecknotsupportedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/exception/EntityDatatableCheckNotSupportedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `entitydatatablechecksnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/exception/EntityDatatableChecksNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `reportnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/exception/ReportNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `reportparameternotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/exception/ReportParameterNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/dataqueries/handler/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createdatatablecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/CreateDatatableCommandHandler.java` | Implement permission check & dispatch to write service |
| `createdatatableentrycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/CreateDatatableEntryCommandHandler.java` | Implement permission check & dispatch to write service |
| `createentitydatatablecheckscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/CreateEntityDatatableChecksCommandHandler.java` | Implement permission check & dispatch to write service |
| `createreportcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/CreateReportCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletedatatablecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/DeleteDatatableCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteentitydatatablecheckscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/DeleteEntityDatatableChecksCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteonetomanydatatableentrycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/DeleteOneToManyDatatableEntryCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteonetoonedatatableentrycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/DeleteOneToOneDatatableEntryCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletereportcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/DeleteReportCommandHandler.java` | Implement permission check & dispatch to write service |
| `registerdatatablecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/RegisterDatatableCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatedatatablecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/UpdateDatatableCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateonetomanydatatableentrycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/UpdateOneToManyDatatableEntryCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateonetoonedatatableentrycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/UpdateOneToOneDatatableEntryCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatereportcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/handler/UpdateReportCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/dataqueries/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/serialization/ReportCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/dataqueries/service/` (27 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cleanupservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/CleanupService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatableentrywriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableEntryWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatableentrywriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableEntryWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatableexporttargetparameter.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableExportTargetParameter.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatablekeywordgenerator.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableKeywordGenerator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatablereadservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatablereadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatablerejectioncleanupservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableRejectionCleanupService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatablereportingprocessservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableReportingProcessService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatableschemaservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableSchemaService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatableschemaserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableSchemaServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatableutil.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatablewriteservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatablewriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/DatatableWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `entitydatatablechecksdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/EntityDatatableChecksDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `entitydatatablechecksreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/EntityDatatableChecksReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `entitydatatablechecksreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/EntityDatatableChecksReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `entitydatatablecheckswriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/EntityDatatableChecksWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `entitydatatablecheckswriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/EntityDatatableChecksWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `entitydatatabletemplatesreadservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/EntityDatatableTemplatesReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `genericdataservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/GenericDataService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `genericdataserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/GenericDataServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `preparedquery.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/PreparedQuery.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `readreportingservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/ReadReportingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `readreportingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/ReadReportingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/ReportWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/ReportWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/dataqueries/service/export/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `csvdatatablereportexportserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/export/CsvDatatableReportExportServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatableexportutil.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/export/DatatableExportUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `datatablereportexportservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/export/DatatableReportExportService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `header.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/export/Header.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `jsondatatablereportexportservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/export/JsonDatatableReportExportService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `pdfdatatablereportexportservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/export/PdfDatatableReportExportService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `responseholder.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/export/ResponseHolder.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `s3datatablereportexportserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/service/export/S3DatatableReportExportServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/dataqueries/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dataqueriesautoconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/dataqueries/starter/DataQueriesAutoConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/infrastructure/report/annotation/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportservice.go` | stub | Module / Utility | `fineract-report/src/main/java/org/apache/fineract/infrastructure/report/annotation/ReportService.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/report/provider/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportingprocessserviceprovider.go` | stub | Module / Utility | `fineract-report/src/main/java/org/apache/fineract/infrastructure/report/provider/ReportingProcessServiceProvider.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/report/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractreportingprocessservice.go` | stub | Service | `fineract-report/src/main/java/org/apache/fineract/infrastructure/report/service/AbstractReportingProcessService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportingprocessservice.go` | stub | Service | `fineract-report/src/main/java/org/apache/fineract/infrastructure/report/service/ReportingProcessService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportparametertyperesolver.go` | stub | Service | `fineract-report/src/main/java/org/apache/fineract/infrastructure/report/service/ReportParameterTypeResolver.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportparametertyperesolverimpl.go` | stub | Service | `fineract-report/src/main/java/org/apache/fineract/infrastructure/report/service/ReportParameterTypeResolverImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/reportmailingjob/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportmailingjobconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/ReportMailingJobConstants.java` | Port exported Go constants & typed enums |

### `internal/infrastructure/reportmailingjob/api/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportmailingjobapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/api/ReportMailingJobApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `reportmailingjobapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/api/ReportMailingJobApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `reportmailingjobrunhistoryapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/api/ReportMailingJobRunHistoryApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `reportmailingjobrunhistoryapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/api/ReportMailingJobRunHistoryApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/reportmailingjob/data/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportmailingjobconfigurationdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/data/ReportMailingJobConfigurationData.java` | Port response/template struct with `encoding/json` tags |
| `reportmailingjobdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/data/ReportMailingJobData.java` | Port response/template struct with `encoding/json` tags |
| `reportmailingjobemailattachmentfileformat.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/data/ReportMailingJobEmailAttachmentFileFormat.java` | Port response/template struct with `encoding/json` tags |
| `reportmailingjobemaildata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/data/ReportMailingJobEmailData.java` | Port response/template struct with `encoding/json` tags |
| `reportmailingjobpreviousrunstatus.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/data/ReportMailingJobPreviousRunStatus.java` | Port response/template struct with `encoding/json` tags |
| `reportmailingjobrunhistorydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/data/ReportMailingJobRunHistoryData.java` | Port response/template struct with `encoding/json` tags |
| `reportmailingjobstretchyreportparamdateoption.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/data/ReportMailingJobStretchyReportParamDateOption.java` | Port response/template struct with `encoding/json` tags |
| `reportmailingjobtimelinedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/data/ReportMailingJobTimelineData.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/reportmailingjob/domain/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportmailingjob.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/domain/ReportMailingJob.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportmailingjobconfiguration.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/domain/ReportMailingJobConfiguration.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportmailingjobconfigurationrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/domain/ReportMailingJobConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportmailingjobemailattachmentfileformat.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/domain/ReportMailingJobEmailAttachmentFileFormat.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportmailingjobrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/domain/ReportMailingJobRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportmailingjobrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/domain/ReportMailingJobRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportmailingjobrunhistory.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/domain/ReportMailingJobRunHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `reportmailingjobrunhistoryrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/domain/ReportMailingJobRunHistoryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/reportmailingjob/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportmailingjobconfigurationnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/exception/ReportMailingJobConfigurationNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `reportmailingjobnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/exception/ReportMailingJobNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/reportmailingjob/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createreportmailingjobcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/handler/CreateReportMailingJobCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletereportmailingjobcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/handler/DeleteReportMailingJobCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatereportmailingjobcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/handler/UpdateReportMailingJobCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/reportmailingjob/helper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `ipv4helper.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/helper/IPv4Helper.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/reportmailingjob/service/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportmailingjobconfigurationreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobConfigurationReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobconfigurationreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobConfigurationReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobemailservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobEmailService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobemailserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobEmailServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobrunhistoryreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobRunHistoryReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobrunhistoryreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobRunHistoryReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reportmailingjobwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/service/ReportMailingJobWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/reportmailingjob/util/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportmailingjobdateutil.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/util/ReportMailingJobDateUtil.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/reportmailingjob/validation/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportmailingjobvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/reportmailingjob/validation/ReportMailingJobValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/survey/api/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `likelihoodapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/LikelihoodApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `likelihoodapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/LikelihoodApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `povertylineapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/PovertyLineApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `povertylineapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/PovertyLineApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `surveyapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/SurveyApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `surveyapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/SurveyApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `surveyapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/api/SurveyApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/survey/data/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientscoresoverview.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/ClientScoresOverview.java` | Port response/template struct with `encoding/json` tags |
| `likelihooddata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/LikelihoodData.java` | Port response/template struct with `encoding/json` tags |
| `likelihooddatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/LikelihoodDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `likelihoodpovertylinedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/LikeliHoodPovertyLineData.java` | Port response/template struct with `encoding/json` tags |
| `likelihoodstatus.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/LikelihoodStatus.java` | Port response/template struct with `encoding/json` tags |
| `povertylinedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/PovertyLineData.java` | Port response/template struct with `encoding/json` tags |
| `ppipovertylinedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/PpiPovertyLineData.java` | Port response/template struct with `encoding/json` tags |
| `surveydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/SurveyData.java` | Port response/template struct with `encoding/json` tags |
| `surveydatatabledata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/data/SurveyDataTableData.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/survey/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `likelihood.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/domain/Likelihood.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `likelihoodrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/domain/LikelihoodRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/survey/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fullfilsurveycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/handler/FullFilSurveyCommandHandler.java` | Implement permission check & dispatch to write service |
| `registersurveycommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/handler/RegisterSurveyCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatelikelihoodcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/handler/UpdateLikelihoodCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/survey/service/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `povertylineservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/PovertyLineService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `povertylineserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/PovertyLineServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `readlikelihoodservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/ReadLikelihoodService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `readlikelihoodserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/ReadLikelihoodServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `readsurveyservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/ReadSurveyService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `readsurveyserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/ReadSurveyServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `writelikelihoodservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/WriteLikelihoodService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `writelikelihoodserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/WriteLikelihoodServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `writesurveyservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/WriteSurveyService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `writesurveyserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/survey/service/WriteSurveyServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/spm/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `lookuptableapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/spm/api/LookupTableApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `scorecardapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/spm/api/ScorecardApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `spmapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/spm/api/SpmApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/spm/data/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `componentdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/spm/data/ComponentData.java` | Port response/template struct with `encoding/json` tags |
| `lookuptabledata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/spm/data/LookupTableData.java` | Port response/template struct with `encoding/json` tags |
| `lookuptableentry.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/spm/data/LookupTableEntry.java` | Port response/template struct with `encoding/json` tags |
| `questiondata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/spm/data/QuestionData.java` | Port response/template struct with `encoding/json` tags |
| `responsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/spm/data/ResponseData.java` | Port response/template struct with `encoding/json` tags |
| `scorecarddata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/spm/data/ScorecardData.java` | Port response/template struct with `encoding/json` tags |
| `scorecardvalue.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/spm/data/ScorecardValue.java` | Port response/template struct with `encoding/json` tags |
| `surveydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/spm/data/SurveyData.java` | Port response/template struct with `encoding/json` tags |

### `internal/spm/domain/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `component.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/Component.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `lookuptable.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/LookupTable.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `lookuptablerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/LookupTableRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `question.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/Question.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `response.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/Response.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `scorecard.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/Scorecard.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `scorecardrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/ScorecardRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `survey.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/Survey.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `surveyrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/SurveyRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `surveyvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/spm/domain/SurveyValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/spm/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `lookuptablenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/spm/exception/LookupTableNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `surveynotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/spm/exception/SurveyNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `surveyresponsenotavailableexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/spm/exception/SurveyResponseNotAvailableException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/spm/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `lookuptableservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/spm/service/LookupTableService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `scorecardreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/spm/service/ScorecardReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `scorecardreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/spm/service/ScorecardReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `scorecardservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/spm/service/ScorecardService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `spmservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/spm/service/SpmService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/spm/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `spmconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/spm/starter/SpmConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/spm/util/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `lookuptablemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/spm/util/LookupTableMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `scorecardmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/spm/util/ScorecardMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `surveyapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/spm/util/SurveyApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `surveymapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/spm/util/SurveyMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/store/postgres/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `store.go` | stub | Store / sqlc | — (Go-native) | Implement `pgx/v5` store wrapper and generate `sqlc` queries |

### `internal/template/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `templatesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/template/api/TemplatesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/template/command/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `templatecreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/template/command/TemplateCreateCommand.java` | Define Go command struct & JSON parsing |
| `templatedeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/template/command/TemplateDeleteCommand.java` | Define Go command struct & JSON parsing |
| `templateupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/template/command/TemplateUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/template/data/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `templatecreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `templatecreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `templatedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateData.java` | Port response/template struct with `encoding/json` tags |
| `templatedeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `templatedeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `templatedetailsdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateDetailsData.java` | Port response/template struct with `encoding/json` tags |
| `templateitemdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateItemData.java` | Port response/template struct with `encoding/json` tags |
| `templatemapperdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateMapperData.java` | Port response/template struct with `encoding/json` tags |
| `templateupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `templateupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/template/data/TemplateUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/template/domain/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `template.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/template/domain/Template.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `templateentity.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/template/domain/TemplateEntity.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `templateentityserializer.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/template/domain/TemplateEntitySerializer.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `templatefunctions.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/template/domain/TemplateFunctions.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `templatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/template/domain/TemplateMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `templaterepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/template/domain/TemplateRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `templatetype.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/template/domain/TemplateType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `templatetypeserializer.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/template/domain/TemplateTypeSerializer.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/template/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `templateforbiddenexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/template/exception/TemplateForbiddenException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `templatenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/template/exception/TemplateNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `templatetypeinvalidexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/template/exception/TemplateTypeInvalidException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/template/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `templatecreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/template/handler/TemplateCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `templatedeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/template/handler/TemplateDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `templateupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/template/handler/TemplateUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/template/mapper/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `templatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/template/mapper/TemplateMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `templatemapperdatamapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/template/mapper/TemplateMapperDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `templatemappermapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/template/mapper/TemplateMapperMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/template/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `nopartialsmustachefactory.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/template/service/NoPartialsMustacheFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `templatedomainservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/template/service/TemplateDomainService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `templatedomainserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/template/service/TemplateDomainServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `templatemergeservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/template/service/TemplateMergeService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `templatemergeserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/template/service/TemplateMergeServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `trustmodifier.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/template/service/TrustModifier.java` | Port business logic (read/write) with explicit transactions & decimal math |

