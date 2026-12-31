# batch-cob

> **Deployable Microservice (skeleton)** · **Wave 4 — Orchestration, Commands & Jobs** · Default port: `:8080 (configurable via `ADDR`)`

Owns the Fineract Batch API (enclosing/non-enclosing multi-request orchestration with JSONPath reference resolution), Command/CQRS processing pipeline (async, audit, disruptor, idempotency, JDBC store), Close-of-Business (COB) orchestrator & locking, scheduler jobs, bulk import (Excel/CSV), data tables / maker-checker (`commands`), and `infrastructure/jobs`.

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 684 |
| Implemented Go files | 0 |
| Scaffold Go files (entrypoint placeholder) | 1 |
| Stub Go files (awaiting port) | 683 |
| SQL files (migrations + sqlc queries) | 0 |
| API resource files (planned) | 17 |
| Job / COB step files | 213 |
| Unique permission codes discovered | 2 |

## Source Fineract Modules Mapped Here

- fineract-cob (80 files — COB framework, locking, business step registry)
- fineract-command (35 files), fineract-command-async (4), fineract-command-audit (8), fineract-command-disruptor (5), fineract-command-idempotency (16), fineract-command-jdbc (11 + 6 Liquibase changelogs), fineract-command-test (15)
- fineract-provider / fineract-core (`batch/*`, `commands/*`, `cob/*` orchestrator, `infrastructure/bulkimport/*`, `infrastructure/jobs/*`, `infrastructure/dataqueries/*`)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/batch/api/` | 2 |
| `internal/batch/command/` | 89 |
| `internal/batch/domain/` | 3 |
| `internal/batch/exception/` | 2 |
| `internal/batch/serialization/` | 1 |
| `internal/batch/service/` | 4 |
| `internal/cob/abstractaccountitemreader.go/` | 1 |
| `internal/cob/api/` | 11 |
| `internal/cob/cobbusinessstep.go/` | 1 |
| `internal/cob/cobbusinessstepservice.go/` | 1 |
| `internal/cob/cobbusinessstepserviceimpl.go/` | 1 |
| `internal/cob/cobconstant.go/` | 1 |
| `internal/cob/common/` | 5 |
| `internal/cob/conditions/` | 3 |
| `internal/cob/converter/` | 1 |
| `internal/cob/data/` | 19 |
| `internal/cob/domain/` | 16 |
| `internal/cob/exceptions/` | 7 |
| `internal/cob/internal/` | 3 |
| `internal/cob/listener/` | 14 |
| `internal/cob/resolver/` | 2 |
| `internal/cob/service/` | 36 |
| `internal/cob/tasklet/` | 2 |
| `internal/cob/writer/` | 1 |
| `internal/command/async/` | 4 |
| `internal/command/audit/` | 8 |
| `internal/command/check/` | 1 |
| `internal/command/core/` | 25 |
| `internal/command/disruptor/` | 5 |
| `internal/command/hook/` | 3 |
| `internal/command/idempotency/` | 16 |
| `internal/command/implementation/` | 3 |
| `internal/command/jdbc/` | 11 |
| `internal/command/starter/` | 2 |
| `internal/command/test/` | 15 |
| `internal/command/util/` | 1 |
| `internal/commands/annotation/` | 1 |
| `internal/commands/api/` | 6 |
| `internal/commands/configuration/` | 1 |
| `internal/commands/data/` | 5 |
| `internal/commands/domain/` | 5 |
| `internal/commands/exception/` | 6 |
| `internal/commands/handler/` | 1 |
| `internal/commands/jobs/` | 2 |
| `internal/commands/provider/` | 1 |
| `internal/commands/service/` | 13 |
| `internal/commands/starter/` | 1 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/infrastructure/bulkimport/` | 106 |
| `internal/infrastructure/dataintegrityerrorhandler.go/` | 1 |
| `internal/infrastructure/hooks/` | 56 |
| `internal/infrastructure/jobs/` | 125 |
| `internal/infrastructure/springbatch/` | 30 |
| `internal/store/postgres/` | 1 |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Command | 221 |
| Job / COB | 213 |
| Module / Utility | 111 |
| API Resource | 31 |
| Constants | 20 |
| Data DTO | 19 |
| Exception / Error | 17 |
| Domain / Repo | 15 |
| Service | 14 |
| Command Handler | 10 |
| Mapper | 4 |
| Validator / Serialization | 3 |
| Event | 2 |
| Config | 1 |
| Entrypoint | 1 |
| HTTP API | 1 |
| Store / sqlc | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT verification, command/validation/error primitives).

**External / Cross-service integration:**
- PostgreSQL (`batch_cob` DB). Dispatches COB step executions and batch API sub-requests to `loan`, `savings-shares`, `client-organisation`, `accounting`, `charges-pricing`, `account-transfer`, and emits job/COB telemetry via `notifications-events`.

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string (to be wired in `internal/config`). |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification. |
| `ADDR` | no | Listen address (default `:8080`). |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Wire `cmd/server/main.go`, `internal/config/config.go`, `internal/httpapi/server.go`, `internal/store/postgres/store.go`, and `sqlc.yaml`.
- [ ] **2.** Port Liquibase schema migrations for command audit/idempotency (`fineract-command-jdbc` 6 changelogs), `m_portfolio_command_source`, job definitions/run history, COB partition/lock tables, and `m_import_document`.
- [ ] **3.** Port `internal/command/*` CQRS pipeline: Go middleware chain replacing Spring Disruptor/Async/Audit/Idempotency (use PostgreSQL `m_command` idempotency key + worker pool/channels or Kafka).
- [ ] **4.** Port `internal/commands/*` maker-checker audit trail (`m_portfolio_command_source`: approve/reject/delete maker-checker entries).
- [ ] **5.** Port `internal/batch/*` HTTP Batch API: dependency graph builder, JSONPath substitution (`$.requestId`), enclosing transaction mode (via saga or local batch proxy), per-item status/response envelope.
- [ ] **6.** Port `internal/cob/*` distributed orchestrator: business date advancement coordination, partitioner, optimistic/DB lock manager, retry/catch-up manager, dispatching loan/savings COB steps.
- [ ] **7.** Port `internal/infrastructure/jobs/*` cron scheduler (e.g., `robfig/cron` + DB distributed lock replacing Quartz/Spring Batch) and job history API.
- [ ] **8.** Port `internal/infrastructure/bulkimport/*` Excel/CSV template generators & streaming importers (`excelize` replacing Apache POI).
- [ ] **9.** Move/run `internal/command/test/*` stubs as Go `*_test.go` test suite verifying command idempotency, concurrency, and rollback.

## HTTP API Endpoints

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/batch/api/batchapiresource.go` | `fineract-core/src/main/java/org/apache/fineract/batch/api/BatchApiResource.java` | `/v1/batches` |
| `internal/cob/api/configurebusinessstepapiresource.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/api/ConfigureBusinessStepApiResource.java` | `/v1/jobs`, `/names`, `{jobName}/steps`, `{jobName}/available-steps` |
| `internal/cob/api/internalcobapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/api/InternalCOBApiResource.java` | `/v1/internal/cob`, `partitions/{partitionSize}`, `fast-forward-cob-date-of-loan/{loanId}`, `loan-reprocess/{loanId}` |
| `internal/cob/api/internalloanaccountlockapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/api/InternalLoanAccountLockApiResource.java` | `/v1/internal/loans`, `{loanId}/place-lock/{lockOwner}` |
| `internal/cob/api/internalworkingcapitalaccountlockapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/api/InternalWorkingCapitalAccountLockApiResource.java` | `/v1/internal/working-capital-loans`, `{loanId}/place-lock/{lockOwner}` |
| `internal/cob/api/internalworkingcapitalloancobapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/api/InternalWorkingCapitalLoanCOBApiResource.java` | `/v1/internal/working-capital-loans`, `internal/lastCobRun` |
| `internal/cob/api/loanaccountlockapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/api/LoanAccountLockApiResource.java` | `/v1/loans`, `locked` |
| `internal/cob/api/loancobcatchupapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/api/LoanCOBCatchUpApiResource.java` | `/v1/loans`, `oldest-cob-closed`, `catch-up`, `is-catch-up-running` |
| `internal/cob/api/workingcapitalloancobcatchupapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/api/WorkingCapitalLoanCOBCatchUpApiResource.java` | `/v1/working-capital-loans`, `oldest-cob-closed`, `catch-up`, `is-catch-up-running` |
| `internal/commands/api/auditsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/commands/api/AuditsApiResource.java` | `/v1/audits`, `{auditId}`, `/searchtemplate` |
| `internal/commands/api/makercheckersapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/commands/api/MakercheckersApiResource.java` | `/v1/makercheckers`, `/searchtemplate`, `{auditId}` |
| `internal/commands/api/v2/auditsv2apiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/commands/api/v2/AuditsV2ApiResource.java` | `/v2/audits` |
| `internal/infrastructure/bulkimport/api/bulkimportapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/api/BulkImportApiResource.java` | `/v1/imports`, `getOutputTemplateLocation`, `downloadOutputTemplate` |
| `internal/infrastructure/hooks/api/hookapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/api/HookApiResource.java` | `/v1/hooks`, `{hookId}`, `template` |
| `internal/infrastructure/jobs/api/inlinejobapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/InlineJobApiResource.java` | `/v1/jobs`, `{jobName}/inline` |
| `internal/infrastructure/jobs/api/schedulerapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/SchedulerApiResource.java` | `/v1/scheduler` |
| `internal/infrastructure/jobs/api/schedulerjobapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/SchedulerJobApiResource.java` | `/v1/jobs`, `{jobId}` |

## Database Tables & Migrations

### Fineract Liquibase Tables to Review / Port (14 matched)

`BATCH_JOB_EXECUTION`, `BATCH_JOB_EXECUTION_PARAMS`, `BATCH_STEP_EXECUTION`, `batch_custom_job_parameters`, `batch_job_execution`, `batch_step_execution`, `job`, `job_parameters`, `job_run_history`, `m_command`, `m_import_document`, `m_loan_account_locks`, `m_portfolio_command_source`, `x_registered_table`

## Permissions Discovered (2)

`READ_AUDIT`, `UPDATE_SCHEDULER`

## Background Jobs & COB Business Steps (213)

| Go File | Java Source |
| --- | --- |
| `internal/cob/abstractaccountitemreader.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/AbstractAccountItemReader.java` |
| `internal/cob/cobbusinessstep.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStep.java` |
| `internal/cob/cobbusinessstepservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepService.java` |
| `internal/cob/cobbusinessstepserviceimpl.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepServiceImpl.java` |
| `internal/cob/cobconstant.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBConstant.java` |
| `internal/cob/common/cobstepexecutionsplitter.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/common/COBStepExecutionSplitter.java` |
| `internal/cob/common/commonpartitioner.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/common/CommonPartitioner.java` |
| `internal/cob/common/customjobparameterresolver.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/common/CustomJobParameterResolver.java` |
| `internal/cob/common/initialisationtasklet.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/common/InitialisationTasklet.java` |
| `internal/cob/common/resetcontexttasklet.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/common/ResetContextTasklet.java` |
| `internal/cob/conditions/batchmanagercondition.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/conditions/BatchManagerCondition.java` |
| `internal/cob/conditions/batchworkercondition.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/conditions/BatchWorkerCondition.java` |
| `internal/cob/conditions/loancobenabledcondition.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/conditions/LoanCOBEnabledCondition.java` |
| `internal/cob/converter/cobparameterconverter.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/converter/COBParameterConverter.java` |
| `internal/cob/data/businessstep.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/BusinessStep.java` |
| `internal/cob/data/businessstepdetail.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/BusinessStepDetail.java` |
| `internal/cob/data/businessstepnameandorder.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/BusinessStepNameAndOrder.java` |
| `internal/cob/data/cobidandexternalidandaccountno.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/COBIdAndExternalIdAndAccountNo.java` |
| `internal/cob/data/cobidandlastclosedbusinessdate.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/COBIdAndLastClosedBusinessDate.java` |
| `internal/cob/data/cobparameter.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/COBParameter.java` |
| `internal/cob/data/cobpartition.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/COBPartition.java` |
| `internal/cob/data/configuredjobnamesdto.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/ConfiguredJobNamesDTO.java` |
| `internal/cob/data/iscatchuprunningdto.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/IsCatchUpRunningDTO.java` |
| `internal/cob/data/jobbusinessstepconfigdata.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/JobBusinessStepConfigData.java` |
| `internal/cob/data/jobbusinessstepdetail.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/JobBusinessStepDetail.java` |
| `internal/cob/data/loanaccountlockresponsedto.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/data/LoanAccountLockResponseDTO.java` |
| `internal/cob/data/loanaccountsstayedlockeddata.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/data/LoanAccountsStayedLockedData.java` |
| `internal/cob/data/loanaccountstayedlockeddata.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/data/LoanAccountStayedLockedData.java` |
| `internal/cob/data/loancobparameter.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/LoanCOBParameter.java` |
| `internal/cob/data/loandataforexternaltransfer.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/LoanDataForExternalTransfer.java` |
| `internal/cob/data/loanidsresponsedto.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/data/LoanIdsResponseDTO.java` |
| `internal/cob/data/oldestcobprocessedloandto.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/OldestCOBProcessedLoanDTO.java` |
| `internal/cob/data/request/businesssteprequest.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/data/request/BusinessStepRequest.java` |
| `internal/cob/domain/abstractlockingservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/AbstractLockingService.java` |
| `internal/cob/domain/accountlock.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/AccountLock.java` |
| `internal/cob/domain/accountlockrepository.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/AccountLockRepository.java` |
| `internal/cob/domain/batchbusinessstep.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/BatchBusinessStep.java` |
| `internal/cob/domain/batchbusinesssteprepository.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/BatchBusinessStepRepository.java` |
| `internal/cob/domain/customloanaccountlockrepository.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/CustomLoanAccountLockRepository.java` |
| `internal/cob/domain/customloanaccountlockrepositoryimpl.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/domain/CustomLoanAccountLockRepositoryImpl.java` |
| `internal/cob/domain/customsavingsaccountlockrepositoryimpl.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/domain/CustomSavingsAccountLockRepositoryImpl.java` |
| `internal/cob/domain/customworkingcapitalloanaccountlockrepositoryimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/domain/CustomWorkingCapitalLoanAccountLockRepositoryImpl.java` |
| `internal/cob/domain/loanaccountlock.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/domain/LoanAccountLock.java` |
| `internal/cob/domain/loanaccountlockrepository.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/domain/LoanAccountLockRepository.java` |
| `internal/cob/domain/lockingservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/LockingService.java` |
| `internal/cob/domain/lockowner.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/LockOwner.java` |
| `internal/cob/domain/savingsaccountlockrepository.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/domain/SavingsAccountLockRepository.java` |
| `internal/cob/domain/workingcapitalaccountlockrepository.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/domain/WorkingCapitalAccountLockRepository.java` |
| `internal/cob/domain/workingcapitalloanaccountlock.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/domain/WorkingCapitalLoanAccountLock.java` |
| `internal/cob/internal/internaltestcobjobafterlistener.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/internal/InternalTestCobJobAfterListener.java` |
| `internal/cob/internal/internaltestcobjobbeforelistener.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/internal/InternalTestCobJobBeforeListener.java` |
| `internal/cob/internal/testdata.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/internal/TestData.java` |
| `internal/cob/listener/abstractitemlistener.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/AbstractItemListener.java` |
| `internal/cob/listener/catchupafterjoblistener.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/CatchUpAfterJobListener.java` |
| `internal/cob/listener/chunkprocessingloanitemlistener.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/listener/ChunkProcessingLoanItemListener.java` |
| `internal/cob/listener/chunkprocessingsavingsitemlistener.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/listener/ChunkProcessingSavingsItemListener.java` |
| `internal/cob/listener/cobexecutionlistenerrunner.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/COBExecutionListenerRunner.java` |
| `internal/cob/listener/cobworkersteplistener.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/CobWorkerStepListener.java` |
| `internal/cob/listener/fineractcobafterjoblistener.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/FineractCOBAfterJobListener.java` |
| `internal/cob/listener/fineractcobbeforejoblistener.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/FineractCOBBeforeJobListener.java` |
| `internal/cob/listener/inlinecobloanitemlistener.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/listener/InlineCOBLoanItemListener.java` |
| `internal/cob/listener/inlinecobsavingsitemlistener.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/listener/InlineCOBSavingsItemListener.java` |
| `internal/cob/listener/jobexecutioncontextcopylistener.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/JobExecutionContextCopyListener.java` |
| `internal/cob/listener/loancobcatchupafterjoblistener.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/listener/LoanCOBCatchUpAfterJobListener.java` |
| `internal/cob/listener/workingcapitalchunkprocessingloanitemlistener.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/listener/WorkingCapitalChunkProcessingLoanItemListener.java` |
| `internal/cob/listener/workingcapitalloancobcatchupafterjoblistener.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/listener/WorkingCapitalLoanCOBCatchUpAfterJobListener.java` |
| `internal/cob/resolver/businessdateresolver.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/resolver/BusinessDateResolver.java` |
| `internal/cob/resolver/catchupflagresolver.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/resolver/CatchUpFlagResolver.java` |
| `internal/cob/service/abstractaccountlockservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/AbstractAccountLockService.java` |
| `internal/cob/service/accountlockservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/AccountLockService.java` |
| `internal/cob/service/asynccobexecutorservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/AsyncCOBExecutorService.java` |
| `internal/cob/service/asynccommoncobexecutorservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/AsyncCommonCOBExecutorService.java` |
| `internal/cob/service/asyncloancobexecutorservice.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/AsyncLoanCOBExecutorService.java` |
| `internal/cob/service/asyncloancobexecutorserviceimpl.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/AsyncLoanCOBExecutorServiceImpl.java` |
| `internal/cob/service/asyncworkingcapitalloancobexecutorservice.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/AsyncWorkingCapitalLoanCOBExecutorService.java` |
| `internal/cob/service/asyncworkingcapitalloancobexecutorserviceimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/AsyncWorkingCapitalLoanCOBExecutorServiceImpl.java` |
| `internal/cob/service/beforesteplockingitemreaderhelper.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BeforeStepLockingItemReaderHelper.java` |
| `internal/cob/service/businessstepcategory.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepCategory.java` |
| `internal/cob/service/businessstepcategoryservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepCategoryService.java` |
| `internal/cob/service/businessstepconfigdataparser.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepConfigDataParser.java` |
| `internal/cob/service/businessstepconfigupdatehandler.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepConfigUpdateHandler.java` |
| `internal/cob/service/cobcatchupservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/COBCatchUpService.java` |
| `internal/cob/service/commoncobcatchupservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/CommonCOBCatchUpService.java` |
| `internal/cob/service/configjobparameterservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/ConfigJobParameterService.java` |
| `internal/cob/service/configjobparameterserviceimpl.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/ConfigJobParameterServiceImpl.java` |
| `internal/cob/service/inlinecommonlockablecobexecutorservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/InlineCommonLockableCOBExecutorService.java` |
| `internal/cob/service/inlineloancobexecutiondataparser.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/InlineLoanCOBExecutionDataParser.java` |
| `internal/cob/service/inlineloancobexecutorserviceimpl.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/InlineLoanCOBExecutorServiceImpl.java` |
| `internal/cob/service/inlineworkingcapitalloancobexecutorserviceimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/InlineWorkingCapitalLoanCOBExecutorServiceImpl.java` |
| `internal/cob/service/loanaccountlockservice.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanAccountLockService.java` |
| `internal/cob/service/loanbusinessstepcategoryserviceimpl.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanBusinessStepCategoryServiceImpl.java` |
| `internal/cob/service/loancobcatchupservice.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanCOBCatchUpService.java` |
| `internal/cob/service/loancobcatchupserviceimpl.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanCOBCatchUpServiceImpl.java` |
| `internal/cob/service/loanreloadservice.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanReloadService.java` |
| `internal/cob/service/reloaderservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/ReloaderService.java` |
| `internal/cob/service/reloadservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/ReloadService.java` |
| `internal/cob/service/remainingdatafilter.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/RemainingDataFilter.java` |
| `internal/cob/service/retrieveidservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/service/RetrieveIdService.java` |
| `internal/cob/service/retrieveloanidservice.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/service/RetrieveLoanIdService.java` |
| `internal/cob/service/savingsbusinessstepcategoryserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/service/SavingsBusinessStepCategoryServiceImpl.java` |
| `internal/cob/service/workingcapitalloanbusinessstepcategoryserviceimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/WorkingCapitalLoanBusinessStepCategoryServiceImpl.java` |
| `internal/cob/service/workingcapitalloancobcatchupservice.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/WorkingCapitalLoanCOBCatchUpService.java` |
| `internal/cob/service/workingcapitalloancobcatchupserviceimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/WorkingCapitalLoanCOBCatchUpServiceImpl.java` |
| `internal/cob/tasklet/applycommonlocktasklet.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/tasklet/ApplyCommonLockTasklet.java` |
| `internal/cob/tasklet/unlockprocessedaccountstasklet.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/tasklet/UnlockProcessedAccountsTasklet.java` |
| `internal/cob/writer/abstractcobitemwriter.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/writer/AbstractCOBItemWriter.java` |
| `internal/infrastructure/jobs/scheduledjobrunnerconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/ScheduledJobRunnerConfig.java` |
| `internal/infrastructure/jobs/tenantawareequalshashcodeadvice.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/TenantAwareEqualsHashCodeAdvice.java` |
| `internal/infrastructure/jobs/config/fineractdatafieldmaxvalueincrementerfactory.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/config/FineractDataFieldMaxValueIncrementerFactory.java` |
| `internal/infrastructure/jobs/config/jobnameproviderconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/config/JobNameProviderConfig.java` |
| `internal/infrastructure/jobs/data/jobdetaildata.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobDetailData.java` |
| `internal/infrastructure/jobs/data/jobdetailhistorydata.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobDetailHistoryData.java` |
| `internal/infrastructure/jobs/data/jobexecuterequest.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobExecuteRequest.java` |
| `internal/infrastructure/jobs/data/jobexecuteresponse.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobExecuteResponse.java` |
| `internal/infrastructure/jobs/data/jobparameterdto.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobParameterDTO.java` |
| `internal/infrastructure/jobs/data/jobupdaterequest.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobUpdateRequest.java` |
| `internal/infrastructure/jobs/data/jobupdateresponse.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobUpdateResponse.java` |
| `internal/infrastructure/jobs/data/schedulerdetaildata.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/SchedulerDetailData.java` |
| `internal/infrastructure/jobs/data/partitionedjobs/partitionedjob.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/partitionedjobs/PartitionedJob.java` |
| `internal/infrastructure/jobs/domain/customjobparameter.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/domain/CustomJobParameter.java` |
| `internal/infrastructure/jobs/domain/customjobparameterrepository.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/domain/CustomJobParameterRepository.java` |
| `internal/infrastructure/jobs/domain/customjobparameterrepositoryimpl.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/domain/CustomJobParameterRepositoryImpl.java` |
| `internal/infrastructure/jobs/domain/jobexecutionrepository.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/JobExecutionRepository.java` |
| `internal/infrastructure/jobs/domain/jobparameter.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/JobParameter.java` |
| `internal/infrastructure/jobs/domain/jobparameterrepository.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/JobParameterRepository.java` |
| `internal/infrastructure/jobs/domain/scheduledjobdetail.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/ScheduledJobDetail.java` |
| `internal/infrastructure/jobs/domain/scheduledjobdetailrepository.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/ScheduledJobDetailRepository.java` |
| `internal/infrastructure/jobs/domain/scheduledjobrunhistory.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/ScheduledJobRunHistory.java` |
| `internal/infrastructure/jobs/domain/scheduledjobrunhistoryrepository.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/ScheduledJobRunHistoryRepository.java` |
| `internal/infrastructure/jobs/domain/schedulerdetail.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/SchedulerDetail.java` |
| `internal/infrastructure/jobs/domain/schedulerdetailrepository.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/SchedulerDetailRepository.java` |
| `internal/infrastructure/jobs/filter/cobapifilter.go` | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/COBApiFilter.java` |
| `internal/infrastructure/jobs/filter/cobfilterapimatcher.go` | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/COBFilterApiMatcher.java` |
| `internal/infrastructure/jobs/filter/cobfilterhelper.go` | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/COBFilterHelper.java` |
| `internal/infrastructure/jobs/filter/loancobapifilter.go` | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/LoanCOBApiFilter.java` |
| `internal/infrastructure/jobs/filter/loancobfilterhelper.go` | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/LoanCOBFilterHelper.java` |
| `internal/infrastructure/jobs/filter/loancobfilterhelperimpl.go` | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/LoanCOBFilterHelperImpl.java` |
| `internal/infrastructure/jobs/filter/loanrecalculationrequestmatcher.go` | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/LoanRecalculationRequestMatcher.java` |
| `internal/infrastructure/jobs/filter/progressiveloanmodelcheckerfilter.go` | `fineract-progressive-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/ProgressiveLoanModelCheckerFilter.java` |
| `internal/infrastructure/jobs/filter/progressiveloanmodelcheckerhelper.go` | `fineract-progressive-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/ProgressiveLoanModelCheckerHelper.java` |
| `internal/infrastructure/jobs/filter/workingcapitalloancobapifilter.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanCOBApiFilter.java` |
| `internal/infrastructure/jobs/filter/workingcapitalloancobfilterhelper.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanCOBFilterHelper.java` |
| `internal/infrastructure/jobs/filter/workingcapitalloancobfilterhelperimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanCOBFilterHelperImpl.java` |
| `internal/infrastructure/jobs/filter/workingcapitalloanmodelcheckerfilter.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanModelCheckerFilter.java` |
| `internal/infrastructure/jobs/filter/workingcapitalloanmodelcheckerhelper.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanModelCheckerHelper.java` |
| `internal/infrastructure/jobs/service/inlineexecutorservice.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/InlineExecutorService.java` |
| `internal/infrastructure/jobs/service/inlinejobexecutehandler.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/InlineJobExecuteHandler.java` |
| `internal/infrastructure/jobs/service/inlinejobtype.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/InlineJobType.java` |
| `internal/infrastructure/jobs/service/jobname.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobName.java` |
| `internal/infrastructure/jobs/service/jobregisterservice.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobRegisterService.java` |
| `internal/infrastructure/jobs/service/jobregisterserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobRegisterServiceImpl.java` |
| `internal/infrastructure/jobs/service/jobschedulerserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobSchedulerServiceImpl.java` |
| `internal/infrastructure/jobs/service/jobstarter.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobStarter.java` |
| `internal/infrastructure/jobs/service/runningjobbusinessdateservice.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/RunningJobBusinessDateService.java` |
| `internal/infrastructure/jobs/service/scheduledjobreadservice.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/ScheduledJobReadService.java` |
| `internal/infrastructure/jobs/service/scheduledjobstartservice.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/ScheduledJobStartService.java` |
| `internal/infrastructure/jobs/service/scheduledjobstartserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/ScheduledJobStartServiceImpl.java` |
| `internal/infrastructure/jobs/service/schedulerjoblistener.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerJobListener.java` |
| `internal/infrastructure/jobs/service/schedulerjobrunnerreadservice.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerJobRunnerReadService.java` |
| `internal/infrastructure/jobs/service/schedulerjobrunnerreadserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerJobRunnerReadServiceImpl.java` |
| `internal/infrastructure/jobs/service/schedulerserviceconstants.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerServiceConstants.java` |
| `internal/infrastructure/jobs/service/schedulerstoplistener.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerStopListener.java` |
| `internal/infrastructure/jobs/service/schedulertriggerlistener.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerTriggerListener.java` |
| `internal/infrastructure/jobs/service/schedulervetoer.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerVetoer.java` |
| `internal/infrastructure/jobs/service/schedulerwriteplatformservice.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerWritePlatformService.java` |
| `internal/infrastructure/jobs/service/schedulerwriteplatformservicejparepositoryimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerWritePlatformServiceJpaRepositoryImpl.java` |
| `internal/infrastructure/jobs/service/stepname.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/StepName.java` |
| `internal/infrastructure/jobs/service/stuckjobexecutorservice.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/StuckJobExecutorService.java` |
| `internal/infrastructure/jobs/service/stuckjobexecutorserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/StuckJobExecutorServiceImpl.java` |
| `internal/infrastructure/jobs/service/stuckjoblistener.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/StuckJobListener.java` |
| `internal/infrastructure/jobs/service/aggregationjob/journalentryaggregationjobconfiguration.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobConfiguration.java` |
| `internal/infrastructure/jobs/service/aggregationjob/journalentryaggregationjobconstant.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobConstant.java` |
| `internal/infrastructure/jobs/service/aggregationjob/journalentryaggregationjobexecutiondecider.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobExecutionDecider.java` |
| `internal/infrastructure/jobs/service/aggregationjob/journalentryaggregationjobreader.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobReader.java` |
| `internal/infrastructure/jobs/service/aggregationjob/journalentryaggregationjobwriter.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobWriter.java` |
| `internal/infrastructure/jobs/service/aggregationjob/data/journalentryaggregationsummarydata.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/data/JournalEntryAggregationSummaryData.java` |
| `internal/infrastructure/jobs/service/aggregationjob/data/journalentryaggregationtrackingdata.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/data/JournalEntryAggregationTrackingData.java` |
| `internal/infrastructure/jobs/service/aggregationjob/domain/journalentryaggregationtracking.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/domain/JournalEntryAggregationTracking.java` |
| `internal/infrastructure/jobs/service/aggregationjob/domain/journalentryaggregationtrackingrepository.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/domain/JournalEntryAggregationTrackingRepository.java` |
| `internal/infrastructure/jobs/service/aggregationjob/domain/journalentrysummary.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/domain/JournalEntrySummary.java` |
| `internal/infrastructure/jobs/service/aggregationjob/domain/journalentrysummaryrepository.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/domain/JournalEntrySummaryRepository.java` |
| `internal/infrastructure/jobs/service/aggregationjob/listener/journalentryaggregationjoblistener.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/listener/JournalEntryAggregationJobListener.java` |
| `internal/infrastructure/jobs/service/aggregationjob/services/journalentryaggregationwriterservice.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/services/JournalEntryAggregationWriterService.java` |
| `internal/infrastructure/jobs/service/aggregationjob/services/journalentryaggregationwriterserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/services/JournalEntryAggregationWriterServiceImpl.java` |
| `internal/infrastructure/jobs/service/aggregationjob/tasklet/journalentryaggregationtrackingtasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/tasklet/JournalEntryAggregationTrackingTasklet.java` |
| `internal/infrastructure/jobs/service/executealldirtyjobs/executealldirtyjobsconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/executealldirtyjobs/ExecuteAllDirtyJobsConfig.java` |
| `internal/infrastructure/jobs/service/executealldirtyjobs/executealldirtyjobstasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/executealldirtyjobs/ExecuteAllDirtyJobsTasklet.java` |
| `internal/infrastructure/jobs/service/increasedateby1day/increasebusinessdateby1day/increasebusinessdateby1dayconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/increasedateby1day/increasebusinessdateby1day/IncreaseBusinessDateBy1DayConfig.java` |
| `internal/infrastructure/jobs/service/increasedateby1day/increasebusinessdateby1day/increasebusinessdateby1daytasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/increasedateby1day/increasebusinessdateby1day/IncreaseBusinessDateBy1DayTasklet.java` |
| `internal/infrastructure/jobs/service/increasedateby1day/increasecobdateby1day/increasecobdateby1dayconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/increasedateby1day/increasecobdateby1day/IncreaseCobDateBy1DayConfig.java` |
| `internal/infrastructure/jobs/service/increasedateby1day/increasecobdateby1day/increasecobdateby1daytasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/increasedateby1day/increasecobdateby1day/IncreaseCobDateBy1DayTasklet.java` |
| `internal/infrastructure/jobs/service/jobname/jobnamedata.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobname/JobNameData.java` |
| `internal/infrastructure/jobs/service/jobname/jobnameprovider.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobname/JobNameProvider.java` |
| `internal/infrastructure/jobs/service/jobname/jobnameservice.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobname/JobNameService.java` |
| `internal/infrastructure/jobs/service/jobname/simplejobnameprovider.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobname/SimpleJobNameProvider.java` |
| `internal/infrastructure/jobs/service/jobparameterprovider/abstractjobparameterprovider.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobparameterprovider/AbstractJobParameterProvider.java` |
| `internal/infrastructure/jobs/service/jobparameterprovider/jobparameterprovider.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobparameterprovider/JobParameterProvider.java` |
| `internal/infrastructure/jobs/service/jobparameterprovider/loancobjobparameterprovider.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobparameterprovider/LoanCOBJobParameterProvider.java` |
| `internal/infrastructure/jobs/service/jobparameterprovider/savingscobjobparameterprovider.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobparameterprovider/SavingsCOBJobParameterProvider.java` |
| `internal/infrastructure/jobs/service/retainedearning/retainedearningconfigurationservice.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningConfigurationService.java` |
| `internal/infrastructure/jobs/service/retainedearning/retainedearningjobconfiguration.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobConfiguration.java` |
| `internal/infrastructure/jobs/service/retainedearning/retainedearningjobconstant.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobConstant.java` |
| `internal/infrastructure/jobs/service/retainedearning/retainedearningjobexecutiondecider.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobExecutionDecider.java` |
| `internal/infrastructure/jobs/service/retainedearning/retainedearningjobreader.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobReader.java` |
| `internal/infrastructure/jobs/service/retainedearning/retainedearningjobwriter.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobWriter.java` |
| `internal/infrastructure/jobs/service/retainedearning/data/accountgljournalentryannualsummarydata.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/data/AccountGLJournalEntryAnnualSummaryData.java` |
| `internal/infrastructure/jobs/service/retainedearning/helper/dataparser.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/helper/DataParser.java` |
| `internal/infrastructure/jobs/service/retainedearning/listener/retainedearningjoblistener.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/listener/RetainedEarningJobListener.java` |
| `internal/infrastructure/jobs/service/retainedearning/model/accountgljournalentryannualsummaryrecord.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/model/AccountGLJournalEntryAnnualSummaryRecord.java` |
| `internal/infrastructure/jobs/service/retainedearning/services/retainedearningdataservice.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/services/RetainedEarningDataService.java` |
| `internal/infrastructure/jobs/service/retainedearning/services/retainedearningdataserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/services/RetainedEarningDataServiceImpl.java` |
| `internal/infrastructure/jobs/service/updatenpa/updatenpaconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/updatenpa/UpdateNpaConfig.java` |
| `internal/infrastructure/jobs/service/updatenpa/updatenpatasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/updatenpa/UpdateNpaTasklet.java` |

## Notes & Scope Guidance

Currently a complete skeleton (0 implemented files). Spring Batch/Disruptor/Quartz abstractions translate cleanly to Go goroutine worker pools, PostgreSQL `FOR UPDATE SKIP LOCKED` job queues, and explicit idempotency tables.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (684 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `cmd/server/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `main.go` | scaffold | Entrypoint | — (Go-native) | Wire DB pool, config, routes, graceful shutdown |

### `internal/batch/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `batchapiresource.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/batch/api/BatchApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `batchapiresourceswagger.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/batch/api/BatchApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/batch/command/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandcontext.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/batch/command/CommandContext.java` | Define Go command struct & JSON parsing |
| `commandhandlerregistry.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/batch/command/CommandHandlerRegistry.java` | Define Go command struct & JSON parsing |
| `commandstrategy.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/batch/command/CommandStrategy.java` | Define Go command struct & JSON parsing |
| `commandstrategyprovider.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/batch/command/CommandStrategyProvider.java` | Define Go command struct & JSON parsing |
| `commandstrategyutils.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/batch/command/CommandStrategyUtils.java` | Define Go command struct & JSON parsing |

### `internal/batch/command/internal/` (84 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activateclientcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/ActivateClientCommandStrategy.java` | Define Go command struct & JSON parsing |
| `adjustchargebychargeexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/AdjustChargeByChargeExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `adjustchargecommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/AdjustChargeCommandStrategy.java` | Define Go command struct & JSON parsing |
| `adjustloantransactionbyexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/AdjustLoanTransactionByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `adjustloantransactioncommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/AdjustLoanTransactionCommandStrategy.java` | Define Go command struct & JSON parsing |
| `applyloancommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/ApplyLoanCommandStrategy.java` | Define Go command struct & JSON parsing |
| `applysavingscommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/ApplySavingsCommandStrategy.java` | Define Go command struct & JSON parsing |
| `applyworkingcapitalloancommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/ApplyWorkingCapitalLoanCommandStrategy.java` | Define Go command struct & JSON parsing |
| `approveloancommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/ApproveLoanCommandStrategy.java` | Define Go command struct & JSON parsing |
| `approveloanreschedulecommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/ApproveLoanRescheduleCommandStrategy.java` | Define Go command struct & JSON parsing |
| `collectchargesbyloanexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CollectChargesByLoanExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `collectchargescommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CollectChargesCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createaccounttransfercommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateAccountTransferCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createchargebyloanexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateChargeByLoanExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createchargecommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateChargeCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createclientcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateClientCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createdatatableentrycommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateDatatableEntryCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createloaninterestpausebyexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateLoanInterestPauseByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createloaninterestpausebyloanidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateLoanInterestPauseByLoanIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createloanreschedulerequestcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateLoanRescheduleRequestCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createsavingsaccountchargecommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateSavingsAccountChargeCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createtransactionbyloanexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateTransactionByLoanExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createtransactionloancommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/CreateTransactionLoanCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createworkingcapitalloanbreachactionbyloanexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/CreateWorkingCapitalLoanBreachActionByLoanExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createworkingcapitalloanbreachactioncommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/CreateWorkingCapitalLoanBreachActionCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createworkingcapitalloandelinquencyactionbyloanexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/CreateWorkingCapitalLoanDelinquencyActionByLoanExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createworkingcapitalloandelinquencyactioncommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/CreateWorkingCapitalLoanDelinquencyActionCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createworkingcapitalloannearbreachactionbyloanexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/CreateWorkingCapitalLoanNearBreachActionByLoanExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createworkingcapitalloannearbreachactioncommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/CreateWorkingCapitalLoanNearBreachActionCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createworkingcapitaltransactionbyloanexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/CreateWorkingCapitalTransactionByLoanExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `createworkingcapitaltransactionloancommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/CreateWorkingCapitalTransactionLoanCommandStrategy.java` | Define Go command struct & JSON parsing |
| `deletedatatableentryonetomanycommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/DeleteDatatableEntryOneToManyCommandStrategy.java` | Define Go command struct & JSON parsing |
| `deletedatatableentryonetoonecommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/DeleteDatatableEntryOneToOneCommandStrategy.java` | Define Go command struct & JSON parsing |
| `deleteworkingcapitalloanapplicationbyexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/DeleteWorkingCapitalLoanApplicationByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `deleteworkingcapitalloanapplicationcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/DeleteWorkingCapitalLoanApplicationCommandStrategy.java` | Define Go command struct & JSON parsing |
| `disburseloancommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/DisburseLoanCommandStrategy.java` | Define Go command struct & JSON parsing |
| `disbursetosavingscommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/DisburseToSavingsCommandStrategy.java` | Define Go command struct & JSON parsing |
| `executeworkingcapitalloantransactioncommandbyloanexternalidtransactionexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/ExecuteWorkingCapitalLoanTransactionCommandByLoanExternalIdTransactionExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `executeworkingcapitalloantransactioncommandbyloanexternalidtransactionidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/ExecuteWorkingCapitalLoanTransactionCommandByLoanExternalIdTransactionIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `executeworkingcapitalloantransactioncommandbyloanidtransactionexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/ExecuteWorkingCapitalLoanTransactionCommandByLoanIdTransactionExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `executeworkingcapitalloantransactioncommandbyloanidtransactionidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/ExecuteWorkingCapitalLoanTransactionCommandByLoanIdTransactionIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getchargebychargeexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetChargeByChargeExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getchargebyidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetChargeByIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getdatatableentrybyapptableidanddatatableidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetDatatableEntryByAppTableIdAndDataTableIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getdatatableentrybyapptableidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetDatatableEntryByAppTableIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getdatatableentrybyquerycommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetDatatableEntryByQueryCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getloanbyexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetLoanByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getloanbyidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetLoanByIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getloaninterestpausesbyexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetLoanInterestPausesByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getloaninterestpausesbyloanidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetLoanInterestPausesByLoanIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getloantransactionbyexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetLoanTransactionByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getloantransactionbyidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetLoanTransactionByIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getreagepreviewbyloanexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetReagePreviewByLoanExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getreagepreviewbyloanidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetReagePreviewByLoanIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getsavingsaccountbyidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/GetSavingsAccountByIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getworkingcapitalloanbreachschedulebyloanidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/GetWorkingCapitalLoanBreachScheduleByLoanIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getworkingcapitalloanbyexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/GetWorkingCapitalLoanByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getworkingcapitalloanbyidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/GetWorkingCapitalLoanByIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getworkingcapitalloandelinquencyrangeschedulebyloanidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/GetWorkingCapitalLoanDelinquencyRangeScheduleByLoanIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getworkingcapitalloantransactionbyexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/GetWorkingCapitalLoanTransactionByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getworkingcapitalloantransactionbyexternalloanidandtransactionidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/GetWorkingCapitalLoanTransactionByExternalLoanIdAndTransactionIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getworkingcapitalloantransactionbyidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/GetWorkingCapitalLoanTransactionByIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `getworkingcapitalloantransactionbyloanidandexternaltransactionidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/GetWorkingCapitalLoanTransactionByLoanIdAndExternalTransactionIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `loanstatetransistionsbyexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/LoanStateTransistionsByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `markworkingcapitalloanasfraudbyexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/MarkWorkingCapitalLoanAsFraudByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `markworkingcapitalloanasfraudcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/MarkWorkingCapitalLoanAsFraudCommandStrategy.java` | Define Go command struct & JSON parsing |
| `modifyloanapplicationbyexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/ModifyLoanApplicationByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `modifyloanapplicationcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/ModifyLoanApplicationCommandStrategy.java` | Define Go command struct & JSON parsing |
| `modifyworkingcapitalloanapplicationbyexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/ModifyWorkingCapitalLoanApplicationByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `modifyworkingcapitalloanapplicationcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/ModifyWorkingCapitalLoanApplicationCommandStrategy.java` | Define Go command struct & JSON parsing |
| `paysavingsaccountchargecommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/PaySavingsAccountChargeCommandStrategy.java` | Define Go command struct & JSON parsing |
| `rejectloanreschedulecommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/RejectLoanRescheduleCommandStrategy.java` | Define Go command struct & JSON parsing |
| `savingsaccountadjusttransactioncommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/SavingsAccountAdjustTransactionCommandStrategy.java` | Define Go command struct & JSON parsing |
| `savingsaccounttransactioncommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/SavingsAccountTransactionCommandStrategy.java` | Define Go command struct & JSON parsing |
| `statetransitionworkingcapitalloanbyexternalidcommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/StateTransitionWorkingCapitalLoanByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `statetransitionworkingcapitalloancommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/StateTransitionWorkingCapitalLoanCommandStrategy.java` | Define Go command struct & JSON parsing |
| `unknowncommandstrategy.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/batch/command/internal/UnknownCommandStrategy.java` | Define Go command struct & JSON parsing |
| `updateclientcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/UpdateClientCommandStrategy.java` | Define Go command struct & JSON parsing |
| `updatedatatableentryonetomanycommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/UpdateDatatableEntryOneToManyCommandStrategy.java` | Define Go command struct & JSON parsing |
| `updatedatatableentryonetoonecommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/UpdateDatatableEntryOneToOneCommandStrategy.java` | Define Go command struct & JSON parsing |
| `updateloaninterestpausebyexternalidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/UpdateLoanInterestPauseByExternalIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `updateloaninterestpausebyloanidcommandstrategy.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/batch/command/internal/UpdateLoanInterestPauseByLoanIdCommandStrategy.java` | Define Go command struct & JSON parsing |
| `workingcapitalloanactioncommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/WorkingCapitalLoanActionCommandStrategy.java` | Define Go command struct & JSON parsing |
| `workingcapitalloantransactioncommandstrategy.go` | stub | Command | `fineract-working-capital-loan/src/main/java/org/apache/fineract/batch/command/internal/WorkingCapitalLoanTransactionCommandStrategy.java` | Define Go command struct & JSON parsing |

### `internal/batch/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `batchrequest.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/batch/domain/BatchRequest.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `batchresponse.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/batch/domain/BatchResponse.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `header.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/batch/domain/Header.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/batch/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `batchreferenceinvalidexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/batch/exception/BatchReferenceInvalidException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `errorinfo.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/batch/exception/ErrorInfo.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/batch/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `batchrequestjsonhelper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/batch/serialization/BatchRequestJsonHelper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/batch/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `batchapiservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/batch/service/BatchApiService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `batchapiserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/batch/service/BatchApiServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `batchexecutionexception.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/batch/service/BatchExecutionException.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `resolutionhelper.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/batch/service/ResolutionHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/cob/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractaccountitemreader.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/AbstractAccountItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstep.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstepservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstepserviceimpl.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobconstant.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBConstant.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/api/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cobcatchupexecutorhelper.go` | stub | API Resource | `fineract-cob/src/main/java/org/apache/fineract/cob/api/COBCatchUpExecutorHelper.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `configurebusinessstepapiresource.go` | stub | API Resource | `fineract-cob/src/main/java/org/apache/fineract/cob/api/ConfigureBusinessStepApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `internalcobapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/cob/api/InternalCOBApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `internalloanaccountlockapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/cob/api/InternalLoanAccountLockApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `internalworkingcapitalaccountlockapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/api/InternalWorkingCapitalAccountLockApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `internalworkingcapitalloancobapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/api/InternalWorkingCapitalLoanCOBApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanaccountlockapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/cob/api/LoanAccountLockApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loancobcatchupapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/cob/api/LoanCOBCatchUpApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loancobcatchupapiresourceswagger.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/cob/api/LoanCOBCatchUpApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `lockrequest.go` | stub | API Resource | `fineract-cob/src/main/java/org/apache/fineract/cob/api/LockRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloancobcatchupapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/api/WorkingCapitalLoanCOBCatchUpApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/cob/common/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cobstepexecutionsplitter.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/common/COBStepExecutionSplitter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `commonpartitioner.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/common/CommonPartitioner.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `customjobparameterresolver.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/common/CustomJobParameterResolver.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `initialisationtasklet.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/common/InitialisationTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `resetcontexttasklet.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/common/ResetContextTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/conditions/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `batchmanagercondition.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/conditions/BatchManagerCondition.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `batchworkercondition.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/conditions/BatchWorkerCondition.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobenabledcondition.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/conditions/LoanCOBEnabledCondition.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/converter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cobparameterconverter.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/converter/COBParameterConverter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/data/` (18 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessstep.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/BusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `businessstepdetail.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/BusinessStepDetail.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `businessstepnameandorder.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/BusinessStepNameAndOrder.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobidandexternalidandaccountno.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/COBIdAndExternalIdAndAccountNo.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobidandlastclosedbusinessdate.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/COBIdAndLastClosedBusinessDate.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobparameter.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/COBParameter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobpartition.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/COBPartition.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `configuredjobnamesdto.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/ConfiguredJobNamesDTO.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `iscatchuprunningdto.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/IsCatchUpRunningDTO.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobbusinessstepconfigdata.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/JobBusinessStepConfigData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobbusinessstepdetail.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/JobBusinessStepDetail.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanaccountlockresponsedto.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/data/LoanAccountLockResponseDTO.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanaccountsstayedlockeddata.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/data/LoanAccountsStayedLockedData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanaccountstayedlockeddata.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/data/LoanAccountStayedLockedData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobparameter.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/LoanCOBParameter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loandataforexternaltransfer.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/LoanDataForExternalTransfer.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanidsresponsedto.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/data/LoanIdsResponseDTO.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `oldestcobprocessedloandto.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/OldestCOBProcessedLoanDTO.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/data/request/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businesssteprequest.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/data/request/BusinessStepRequest.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/domain/` (16 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractlockingservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/AbstractLockingService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `accountlock.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/AccountLock.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `accountlockrepository.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/AccountLockRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `batchbusinessstep.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/BatchBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `batchbusinesssteprepository.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/BatchBusinessStepRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `customloanaccountlockrepository.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/CustomLoanAccountLockRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `customloanaccountlockrepositoryimpl.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/domain/CustomLoanAccountLockRepositoryImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `customsavingsaccountlockrepositoryimpl.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/domain/CustomSavingsAccountLockRepositoryImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `customworkingcapitalloanaccountlockrepositoryimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/domain/CustomWorkingCapitalLoanAccountLockRepositoryImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanaccountlock.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/domain/LoanAccountLock.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanaccountlockrepository.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/domain/LoanAccountLockRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `lockingservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/LockingService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `lockowner.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/domain/LockOwner.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsaccountlockrepository.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/domain/SavingsAccountLockRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalaccountlockrepository.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/domain/WorkingCapitalAccountLockRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanaccountlock.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/domain/WorkingCapitalLoanAccountLock.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/exceptions/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountlockcannotbeoverruledexception.go` | stub | Exception / Error | `fineract-cob/src/main/java/org/apache/fineract/cob/exceptions/AccountLockCannotBeOverruledException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `businessstepexception.go` | stub | Exception / Error | `fineract-cob/src/main/java/org/apache/fineract/cob/exceptions/BusinessStepException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `businessstepnotbelongstojobexception.go` | stub | Exception / Error | `fineract-cob/src/main/java/org/apache/fineract/cob/exceptions/BusinessStepNotBelongsToJobException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `cobaccountfailedexception.go` | stub | Exception / Error | `fineract-cob/src/main/java/org/apache/fineract/cob/exceptions/COBAccountFailedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `customjobparameternotfoundexception.go` | stub | Exception / Error | `fineract-cob/src/main/java/org/apache/fineract/cob/exceptions/CustomJobParameterNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `lockcannotbeappliedexception.go` | stub | Exception / Error | `fineract-cob/src/main/java/org/apache/fineract/cob/exceptions/LockCannotBeAppliedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `lockedreadexception.go` | stub | Exception / Error | `fineract-cob/src/main/java/org/apache/fineract/cob/exceptions/LockedReadException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/cob/internal/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `internaltestcobjobafterlistener.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/internal/InternalTestCobJobAfterListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `internaltestcobjobbeforelistener.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/internal/InternalTestCobJobBeforeListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `testdata.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/internal/TestData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/listener/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractitemlistener.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/AbstractItemListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `catchupafterjoblistener.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/CatchUpAfterJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `chunkprocessingloanitemlistener.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/listener/ChunkProcessingLoanItemListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `chunkprocessingsavingsitemlistener.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/listener/ChunkProcessingSavingsItemListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobexecutionlistenerrunner.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/COBExecutionListenerRunner.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobworkersteplistener.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/CobWorkerStepListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `fineractcobafterjoblistener.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/FineractCOBAfterJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `fineractcobbeforejoblistener.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/FineractCOBBeforeJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinecobloanitemlistener.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/listener/InlineCOBLoanItemListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinecobsavingsitemlistener.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/listener/InlineCOBSavingsItemListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobexecutioncontextcopylistener.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/listener/JobExecutionContextCopyListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobcatchupafterjoblistener.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/listener/LoanCOBCatchUpAfterJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalchunkprocessingloanitemlistener.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/listener/WorkingCapitalChunkProcessingLoanItemListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobcatchupafterjoblistener.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/listener/WorkingCapitalLoanCOBCatchUpAfterJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/resolver/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businessdateresolver.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/resolver/BusinessDateResolver.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `catchupflagresolver.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/resolver/CatchUpFlagResolver.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/service/` (36 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractaccountlockservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/AbstractAccountLockService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `accountlockservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/AccountLockService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `asynccobexecutorservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/AsyncCOBExecutorService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `asynccommoncobexecutorservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/AsyncCommonCOBExecutorService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `asyncloancobexecutorservice.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/AsyncLoanCOBExecutorService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `asyncloancobexecutorserviceimpl.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/AsyncLoanCOBExecutorServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `asyncworkingcapitalloancobexecutorservice.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/AsyncWorkingCapitalLoanCOBExecutorService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `asyncworkingcapitalloancobexecutorserviceimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/AsyncWorkingCapitalLoanCOBExecutorServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `beforesteplockingitemreaderhelper.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BeforeStepLockingItemReaderHelper.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `businessstepcategory.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepCategory.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `businessstepcategoryservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepCategoryService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `businessstepconfigdataparser.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepConfigDataParser.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `businessstepconfigupdatehandler.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepConfigUpdateHandler.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `businessstepmapper.go` | stub | Mapper | `fineract-cob/src/main/java/org/apache/fineract/cob/service/BusinessStepMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `cobcatchupservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/COBCatchUpService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `commoncobcatchupservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/CommonCOBCatchUpService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `configjobparameterservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/ConfigJobParameterService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `configjobparameterserviceimpl.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/ConfigJobParameterServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinecommonlockablecobexecutorservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/InlineCommonLockableCOBExecutorService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlineloancobexecutiondataparser.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/InlineLoanCOBExecutionDataParser.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlineloancobexecutorserviceimpl.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/InlineLoanCOBExecutorServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlineworkingcapitalloancobexecutorserviceimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/InlineWorkingCapitalLoanCOBExecutorServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanaccountlockservice.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanAccountLockService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanbusinessstepcategoryserviceimpl.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanBusinessStepCategoryServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobcatchupservice.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanCOBCatchUpService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobcatchupserviceimpl.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanCOBCatchUpServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanreloadservice.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/LoanReloadService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `reloaderservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/ReloaderService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `reloadservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/ReloadService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `remainingdatafilter.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/RemainingDataFilter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retrieveidservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/service/RetrieveIdService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retrieveloanidservice.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/service/RetrieveLoanIdService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsbusinessstepcategoryserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/service/SavingsBusinessStepCategoryServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanbusinessstepcategoryserviceimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/WorkingCapitalLoanBusinessStepCategoryServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobcatchupservice.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/WorkingCapitalLoanCOBCatchUpService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobcatchupserviceimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/service/WorkingCapitalLoanCOBCatchUpServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/tasklet/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `applycommonlocktasklet.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/tasklet/ApplyCommonLockTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `unlockprocessedaccountstasklet.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/tasklet/UnlockProcessedAccountsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/writer/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractcobitemwriter.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/writer/AbstractCOBItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/command/async/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `asynccommandconstants.go` | stub | Command | `fineract-command-async/src/main/java/org/apache/fineract/command/async/AsyncCommandConstants.java` | Define Go command struct & JSON parsing |
| `asynccommandproperties.go` | stub | Command | `fineract-command-async/src/main/java/org/apache/fineract/command/async/AsyncCommandProperties.java` | Define Go command struct & JSON parsing |

### `internal/command/async/implementation/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `asynccommanddispatcher.go` | stub | Command | `fineract-command-async/src/main/java/org/apache/fineract/command/async/implementation/AsyncCommandDispatcher.java` | Define Go command struct & JSON parsing |

### `internal/command/async/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `asynccommandautoconfiguration.go` | stub | Command | `fineract-command-async/src/main/java/org/apache/fineract/command/async/starter/AsyncCommandAutoConfiguration.java` | Define Go command struct & JSON parsing |

### `internal/command/audit/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditcommandconstants.go` | stub | Command | `fineract-command-audit/src/main/java/org/apache/fineract/command/audit/AuditCommandConstants.java` | Define Go command struct & JSON parsing |
| `auditcommandproperties.go` | stub | Command | `fineract-command-audit/src/main/java/org/apache/fineract/command/audit/AuditCommandProperties.java` | Define Go command struct & JSON parsing |

### `internal/command/audit/check/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditcommandpropertycheck.go` | stub | Command | `fineract-command-audit/src/main/java/org/apache/fineract/command/audit/check/AuditCommandPropertyCheck.java` | Define Go command struct & JSON parsing |

### `internal/command/audit/hook/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditcommandhookafter.go` | stub | Command | `fineract-command-audit/src/main/java/org/apache/fineract/command/audit/hook/AuditCommandHookAfter.java` | Define Go command struct & JSON parsing |
| `auditcommandhookbefore.go` | stub | Command | `fineract-command-audit/src/main/java/org/apache/fineract/command/audit/hook/AuditCommandHookBefore.java` | Define Go command struct & JSON parsing |
| `auditcommandhookerror.go` | stub | Command | `fineract-command-audit/src/main/java/org/apache/fineract/command/audit/hook/AuditCommandHookError.java` | Define Go command struct & JSON parsing |

### `internal/command/audit/starter/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditcommandautoconfiguration.go` | stub | Command | `fineract-command-audit/src/main/java/org/apache/fineract/command/audit/starter/AuditCommandAutoConfiguration.java` | Define Go command struct & JSON parsing |
| `auditcommandpropertycheckautoconfiguration.go` | stub | Command | `fineract-command-audit/src/main/java/org/apache/fineract/command/audit/starter/AuditCommandPropertyCheckAutoConfiguration.java` | Define Go command struct & JSON parsing |

### `internal/command/check/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `renamedcommandpropertycheck.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/check/RenamedCommandPropertyCheck.java` | Define Go command struct & JSON parsing |

### `internal/command/core/` (15 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `command.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/Command.java` | Define Go command struct & JSON parsing |
| `commandconstants.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandConstants.java` | Define Go command struct & JSON parsing |
| `commandcontext.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandContext.java` | Define Go command struct & JSON parsing |
| `commanddispatcher.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandDispatcher.java` | Define Go command struct & JSON parsing |
| `commandhandler.go` | stub | Command Handler | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandHandler.java` | Implement permission check & dispatch to write service |
| `commandhandlermanager.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandHandlerManager.java` | Define Go command struct & JSON parsing |
| `commandhookafter.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandHookAfter.java` | Define Go command struct & JSON parsing |
| `commandhookbefore.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandHookBefore.java` | Define Go command struct & JSON parsing |
| `commandhookerror.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandHookError.java` | Define Go command struct & JSON parsing |
| `commandhookmanager.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandHookManager.java` | Define Go command struct & JSON parsing |
| `commandproperties.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandProperties.java` | Define Go command struct & JSON parsing |
| `commandreplay.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandReplay.java` | Define Go command struct & JSON parsing |
| `commandstate.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandState.java` | Define Go command struct & JSON parsing |
| `commandstore.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/CommandStore.java` | Define Go command struct & JSON parsing |
| `recoverablecommanderrorclassifier.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/RecoverableCommandErrorClassifier.java` | Define Go command struct & JSON parsing |

### `internal/command/core/exception/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractcommandidempotencyexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/AbstractCommandIdempotencyException.java` | Define Go command struct & JSON parsing |
| `commandhandlerduplicateexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandHandlerDuplicateException.java` | Define Go command struct & JSON parsing |
| `commandhandlerinvalidrequesttypeexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandHandlerInvalidRequestTypeException.java` | Define Go command struct & JSON parsing |
| `commandhandlernotfoundexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandHandlerNotFoundException.java` | Define Go command struct & JSON parsing |
| `commandidempotencyconflictexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandIdempotencyConflictException.java` | Define Go command struct & JSON parsing |
| `commandidempotencyfailedexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandIdempotencyFailedException.java` | Define Go command struct & JSON parsing |
| `commandidempotencyinprogressexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandIdempotencyInProgressException.java` | Define Go command struct & JSON parsing |
| `commandidempotencyprocessedexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandIdempotencyProcessedException.java` | Define Go command struct & JSON parsing |
| `commandillegalargumentexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandIllegalArgumentException.java` | Define Go command struct & JSON parsing |
| `commandpolicyexception.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/core/exception/CommandPolicyException.java` | Define Go command struct & JSON parsing |

### `internal/command/disruptor/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `disruptorcommandconstants.go` | stub | Command | `fineract-command-disruptor/src/main/java/org/apache/fineract/command/disruptor/DisruptorCommandConstants.java` | Define Go command struct & JSON parsing |
| `disruptorcommandproperties.go` | stub | Command | `fineract-command-disruptor/src/main/java/org/apache/fineract/command/disruptor/DisruptorCommandProperties.java` | Define Go command struct & JSON parsing |

### `internal/command/disruptor/implementation/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `disruptorcommanddispatcher.go` | stub | Command | `fineract-command-disruptor/src/main/java/org/apache/fineract/command/disruptor/implementation/DisruptorCommandDispatcher.java` | Define Go command struct & JSON parsing |

### `internal/command/disruptor/starter/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `disruptorcommandautoconfiguration.go` | stub | Command | `fineract-command-disruptor/src/main/java/org/apache/fineract/command/disruptor/starter/DisruptorCommandAutoConfiguration.java` | Define Go command struct & JSON parsing |
| `disruptorcommandconfiguration.go` | stub | Command | `fineract-command-disruptor/src/main/java/org/apache/fineract/command/disruptor/starter/DisruptorCommandConfiguration.java` | Define Go command struct & JSON parsing |

### `internal/command/hook/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `servletheaderscommandhook.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/hook/ServletHeadersCommandHook.java` | Define Go command struct & JSON parsing |
| `timestampcommandhook.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/hook/TimestampCommandHook.java` | Define Go command struct & JSON parsing |
| `usernamecommandhook.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/hook/UsernameCommandHook.java` | Define Go command struct & JSON parsing |

### `internal/command/idempotency/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `idempotencycommandconstants.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/IdempotencyCommandConstants.java` | Define Go command struct & JSON parsing |
| `idempotencycommandproperties.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/IdempotencyCommandProperties.java` | Define Go command struct & JSON parsing |
| `recoverableerrorkey.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/RecoverableErrorKey.java` | Define Go command struct & JSON parsing |

### `internal/command/idempotency/check/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `idempotencycommandpropertycheck.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/check/IdempotencyCommandPropertyCheck.java` | Define Go command struct & JSON parsing |

### `internal/command/idempotency/distinctor/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `customidempotencydistinctor.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/distinctor/CustomIdempotencyDistinctor.java` | Define Go command struct & JSON parsing |
| `customidempotencydistinctortype.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/distinctor/CustomIdempotencyDistinctorType.java` | Define Go command struct & JSON parsing |
| `entityandactionnamecustomidempotencydistinctor.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/distinctor/EntityAndActionNameCustomIdempotencyDistinctor.java` | Define Go command struct & JSON parsing |
| `nocustomidempotencydistinctor.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/distinctor/NoCustomIdempotencyDistinctor.java` | Define Go command struct & JSON parsing |

### `internal/command/idempotency/hook/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `idempotencycheckcommandhook.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/hook/IdempotencyCheckCommandHook.java` | Define Go command struct & JSON parsing |
| `idempotencykeyheadercommandhook.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/hook/IdempotencyKeyHeaderCommandHook.java` | Define Go command struct & JSON parsing |
| `idempotencyrecoverableerrorcommandhook.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/hook/IdempotencyRecoverableErrorCommandHook.java` | Define Go command struct & JSON parsing |

### `internal/command/idempotency/starter/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `idempotencycommandautoconfiguration.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/starter/IdempotencyCommandAutoConfiguration.java` | Define Go command struct & JSON parsing |
| `idempotencycommandpropertycheckautoconfiguration.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/starter/IdempotencyCommandPropertyCheckAutoConfiguration.java` | Define Go command struct & JSON parsing |

### `internal/command/idempotency/web/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `idempotencycommandexceptionhandler.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/web/IdempotencyCommandExceptionHandler.java` | Define Go command struct & JSON parsing |
| `idempotencycommandexceptionmapper.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/web/IdempotencyCommandExceptionMapper.java` | Define Go command struct & JSON parsing |
| `idempotencyresponsecapturefilter.go` | stub | Command | `fineract-command-idempotency/src/main/java/org/apache/fineract/command/idempotency/web/IdempotencyResponseCaptureFilter.java` | Define Go command struct & JSON parsing |

### `internal/command/implementation/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `defaultcommandhandlermanager.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/implementation/DefaultCommandHandlerManager.java` | Define Go command struct & JSON parsing |
| `defaultcommandhookmanager.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/implementation/DefaultCommandHookManager.java` | Define Go command struct & JSON parsing |
| `synchronouscommanddispatcher.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/implementation/SynchronousCommandDispatcher.java` | Define Go command struct & JSON parsing |

### `internal/command/jdbc/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jdbccommandconstants.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/JdbcCommandConstants.java` | Define Go command struct & JSON parsing |
| `jdbccommandproperties.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/JdbcCommandProperties.java` | Define Go command struct & JSON parsing |

### `internal/command/jdbc/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jdbccommandautoconfiguration.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/starter/JdbcCommandAutoConfiguration.java` | Define Go command struct & JSON parsing |

### `internal/command/jdbc/store/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jdbccommandstore.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/store/JdbcCommandStore.java` | Define Go command struct & JSON parsing |

### `internal/command/jdbc/store/converter/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jsonnodereadingconverter.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/store/converter/JsonNodeReadingConverter.java` | Define Go command struct & JSON parsing |
| `jsonnodewritingconverter.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/store/converter/JsonNodeWritingConverter.java` | Define Go command struct & JSON parsing |

### `internal/command/jdbc/store/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandentity.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/store/domain/CommandEntity.java` | Define Go command struct & JSON parsing |
| `jdbccommandrepository.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/store/domain/JdbcCommandRepository.java` | Define Go command struct & JSON parsing |
| `storedcommand.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/store/domain/StoredCommand.java` | Define Go command struct & JSON parsing |

### `internal/command/jdbc/store/mapping/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jdbccommandmapper.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/store/mapping/JdbcCommandMapper.java` | Define Go command struct & JSON parsing |
| `jsoncommandmapper.go` | stub | Command | `fineract-command-jdbc/src/main/java/org/apache/fineract/command/jdbc/store/mapping/JsonCommandMapper.java` | Define Go command struct & JSON parsing |

### `internal/command/starter/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandautoconfiguration.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/starter/CommandAutoConfiguration.java` | Define Go command struct & JSON parsing |
| `commandconfiguration.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/starter/CommandConfiguration.java` | Define Go command struct & JSON parsing |

### `internal/command/test/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandbasetest.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/CommandBaseTest.java` | Define Go command struct & JSON parsing |

### `internal/command/test/sample/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dummyapicontroller.go` | stub | API Resource | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/api/DummyApiController.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `dummyexceptionhandler.go` | stub | API Resource | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/api/DummyExceptionHandler.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/command/test/sample/command/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dummycommand.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/command/DummyCommand.java` | Define Go command struct & JSON parsing |
| `dummyerrorcommand.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/command/DummyErrorCommand.java` | Define Go command struct & JSON parsing |

### `internal/command/test/sample/data/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dummyerror.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/data/DummyError.java` | Define Go command struct & JSON parsing |
| `dummyerrorrequest.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/data/DummyErrorRequest.java` | Define Go command struct & JSON parsing |
| `dummyerrorresponse.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/data/DummyErrorResponse.java` | Define Go command struct & JSON parsing |
| `dummyrequest.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/data/DummyRequest.java` | Define Go command struct & JSON parsing |
| `dummyresponse.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/data/DummyResponse.java` | Define Go command struct & JSON parsing |

### `internal/command/test/sample/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dummyexception.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/exception/DummyException.java` | Define Go command struct & JSON parsing |

### `internal/command/test/sample/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dummycommandhandler.go` | stub | Command Handler | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/handler/DummyCommandHandler.java` | Implement permission check & dispatch to write service |
| `dummyerrorcommandhandler.go` | stub | Command Handler | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/handler/DummyErrorCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/command/test/sample/service/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `defaultdummyservice.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/service/DefaultDummyService.java` | Define Go command struct & JSON parsing |
| `dummyservice.go` | stub | Command | `fineract-command-test/src/main/java/org/apache/fineract/command/test/sample/service/DummyService.java` | Define Go command struct & JSON parsing |

### `internal/command/util/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `servletheaderutil.go` | stub | Command | `fineract-command/src/main/java/org/apache/fineract/command/util/ServletHeaderUtil.java` | Define Go command struct & JSON parsing |

### `internal/commands/annotation/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandtype.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/annotation/CommandType.java` | Define Go command struct & JSON parsing |

### `internal/commands/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/commands/api/AuditsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `makercheckersapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/commands/api/MakercheckersApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `makercheckersapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/commands/api/MakercheckersApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/commands/api/v2/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditsv2api.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/commands/api/v2/AuditsV2Api.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `auditsv2apidelegate.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/commands/api/v2/AuditsV2ApiDelegate.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `auditsv2apiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/commands/api/v2/AuditsV2ApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/commands/configuration/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `retryconfigurationassembler.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/configuration/RetryConfigurationAssembler.java` | Define Go command struct & JSON parsing |

### `internal/commands/data/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditdata.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/data/AuditData.java` | Define Go command struct & JSON parsing |
| `auditsearchdata.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/data/AuditSearchData.java` | Define Go command struct & JSON parsing |
| `processingresultlookup.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/data/ProcessingResultLookup.java` | Define Go command struct & JSON parsing |

### `internal/commands/data/request/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditrequest.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/data/request/AuditRequest.java` | Define Go command struct & JSON parsing |
| `makercheckerrequest.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/data/request/MakerCheckerRequest.java` | Define Go command struct & JSON parsing |

### `internal/commands/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandprocessingresulttype.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/domain/CommandProcessingResultType.java` | Define Go command struct & JSON parsing |
| `commandsource.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/domain/CommandSource.java` | Define Go command struct & JSON parsing |
| `commandsourcerepository.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/domain/CommandSourceRepository.java` | Define Go command struct & JSON parsing |
| `commandwrapper.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/domain/CommandWrapper.java` | Define Go command struct & JSON parsing |
| `commandwrapperconstants.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/domain/CommandWrapperConstants.java` | Define Go command struct & JSON parsing |

### `internal/commands/exception/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandnotawaitingapprovalexception.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/exception/CommandNotAwaitingApprovalException.java` | Define Go command struct & JSON parsing |
| `commandnotfoundexception.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/exception/CommandNotFoundException.java` | Define Go command struct & JSON parsing |
| `makercheckercheckeronlyinitiationexception.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/exception/MakerCheckerCheckerOnlyInitiationException.java` | Define Go command struct & JSON parsing |
| `makercheckerduplicatependingsubmissionexception.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/exception/MakerCheckerDuplicatePendingSubmissionException.java` | Define Go command struct & JSON parsing |
| `rollbacktransactionnotapprovedexception.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/exception/RollbackTransactionNotApprovedException.java` | Define Go command struct & JSON parsing |
| `unsupportedcommandexception.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/exception/UnsupportedCommandException.java` | Define Go command struct & JSON parsing |

### `internal/commands/handler/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `newcommandsourcehandler.go` | stub | Command Handler | `fineract-core/src/main/java/org/apache/fineract/commands/handler/NewCommandSourceHandler.java` | Implement permission check & dispatch to write service |

### `internal/commands/jobs/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `purgeprocessedcommandsconfig.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/jobs/PurgeProcessedCommandsConfig.java` | Define Go command struct & JSON parsing |
| `purgeprocessedcommandstasklet.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/jobs/PurgeProcessedCommandsTasklet.java` | Define Go command struct & JSON parsing |

### `internal/commands/provider/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandhandlerprovider.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/provider/CommandHandlerProvider.java` | Define Go command struct & JSON parsing |

### `internal/commands/service/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `auditcolumns.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/service/AuditColumns.java` | Define Go command struct & JSON parsing |
| `auditreadplatformservice.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/service/AuditReadPlatformService.java` | Define Go command struct & JSON parsing |
| `auditreadplatformserviceimpl.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/service/AuditReadPlatformServiceImpl.java` | Define Go command struct & JSON parsing |
| `commandprocessingservice.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/CommandProcessingService.java` | Define Go command struct & JSON parsing |
| `commandsourceservice.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/CommandSourceService.java` | Define Go command struct & JSON parsing |
| `commandwrapperbuilder.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/CommandWrapperBuilder.java` | Define Go command struct & JSON parsing |
| `idempotencykeygenerator.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/IdempotencyKeyGenerator.java` | Define Go command struct & JSON parsing |
| `idempotencykeyresolver.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/IdempotencyKeyResolver.java` | Define Go command struct & JSON parsing |
| `portfoliocommandsourcewriteplatformservice.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/PortfolioCommandSourceWritePlatformService.java` | Define Go command struct & JSON parsing |
| `portfoliocommandsourcewriteplatformserviceimpl.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/PortfolioCommandSourceWritePlatformServiceImpl.java` | Define Go command struct & JSON parsing |
| `recoverablecommanderrorclassifieradapter.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/RecoverableCommandErrorClassifierAdapter.java` | Define Go command struct & JSON parsing |
| `recoverableerrorclassifier.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/RecoverableErrorClassifier.java` | Define Go command struct & JSON parsing |
| `synchronouscommandprocessingservice.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/commands/service/SynchronousCommandProcessingService.java` | Define Go command struct & JSON parsing |

### `internal/commands/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandsconfiguration.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/commands/starter/CommandsConfiguration.java` | Define Go command struct & JSON parsing |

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

### `internal/infrastructure/bulkimport/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bulkimportapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/api/BulkImportApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/bulkimport/constants/` (19 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centerconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/CenterConstants.java` | Port exported Go constants & typed enums |
| `chargeconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/ChargeConstants.java` | Port exported Go constants & typed enums |
| `chartofaccountsconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/ChartOfAccountsConstants.java` | Port exported Go constants & typed enums |
| `cliententityconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/ClientEntityConstants.java` | Port exported Go constants & typed enums |
| `clientpersonconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/ClientPersonConstants.java` | Port exported Go constants & typed enums |
| `fixeddepositconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/FixedDepositConstants.java` | Port exported Go constants & typed enums |
| `groupconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/GroupConstants.java` | Port exported Go constants & typed enums |
| `guarantorconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/GuarantorConstants.java` | Port exported Go constants & typed enums |
| `journalentryconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/JournalEntryConstants.java` | Port exported Go constants & typed enums |
| `loanconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/LoanConstants.java` | Port exported Go constants & typed enums |
| `loanrepaymentconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/LoanRepaymentConstants.java` | Port exported Go constants & typed enums |
| `officeconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/OfficeConstants.java` | Port exported Go constants & typed enums |
| `recurringdepositconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/RecurringDepositConstants.java` | Port exported Go constants & typed enums |
| `savingsconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/SavingsConstants.java` | Port exported Go constants & typed enums |
| `sharedaccountsconstants.go` | stub | Constants | `fineract-shares/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/SharedAccountsConstants.java` | Port exported Go constants & typed enums |
| `staffconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/StaffConstants.java` | Port exported Go constants & typed enums |
| `templatepopulateimportconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/TemplatePopulateImportConstants.java` | Port exported Go constants & typed enums |
| `transactionconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/TransactionConstants.java` | Port exported Go constants & typed enums |
| `userconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/constants/UserConstants.java` | Port exported Go constants & typed enums |

### `internal/infrastructure/bulkimport/data/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bulkimportevent.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/data/BulkImportEvent.java` | Port response/template struct with `encoding/json` tags |
| `count.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/data/Count.java` | Port response/template struct with `encoding/json` tags |
| `globalentitytype.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/bulkimport/data/GlobalEntityType.java` | Port response/template struct with `encoding/json` tags |
| `importdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/bulkimport/data/ImportData.java` | Port response/template struct with `encoding/json` tags |
| `lookupmode.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/bulkimport/data/LookupMode.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/bulkimport/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `importdocument.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/domain/ImportDocument.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `importdocumentrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/domain/ImportDocumentRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/bulkimport/exceptions/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `importtypenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/exceptions/ImportTypeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/bulkimport/importhandler/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bulkimporttemplatelayout.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/BulkImportTemplateLayout.java` | Translate Java class logic to idiomatic Go |
| `cellnotanumberexception.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/CellNotANumberException.java` | Translate Java class logic to idiomatic Go |
| `importhandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/ImportHandler.java` | Translate Java class logic to idiomatic Go |
| `importhandlerutils.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/ImportHandlerUtils.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/center/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centerimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/center/CenterImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/chartofaccounts/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chartofaccountsimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/chartofaccounts/ChartOfAccountsImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/client/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientdatatableimportservice.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/client/ClientDatatableImportService.java` | Translate Java class logic to idiomatic Go |
| `cliententityimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/client/ClientEntityImportHandler.java` | Translate Java class logic to idiomatic Go |
| `clientpersonimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/client/ClientPersonImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/fixeddeposits/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fixeddepositimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/fixeddeposits/FixedDepositImportHandler.java` | Translate Java class logic to idiomatic Go |
| `fixeddeposittransactionimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/fixeddeposits/FixedDepositTransactionImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/group/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `groupimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/group/GroupImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/guarantor/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantorimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/guarantor/GuarantorImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/helper/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientidserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/helper/ClientIdSerializer.java` | Translate Java class logic to idiomatic Go |
| `codevaluedataidserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/helper/CodeValueDataIdSerializer.java` | Translate Java class logic to idiomatic Go |
| `currencydatecodeserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/helper/CurrencyDateCodeSerializer.java` | Translate Java class logic to idiomatic Go |
| `dateserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/helper/DateSerializer.java` | Translate Java class logic to idiomatic Go |
| `enumoptiondataidserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/helper/EnumOptionDataIdSerializer.java` | Translate Java class logic to idiomatic Go |
| `enumoptiondatavalueserializer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/helper/EnumOptionDataValueSerializer.java` | Translate Java class logic to idiomatic Go |
| `savingsaccounttransactionenumvalueserialiser.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/helper/SavingsAccountTransactionEnumValueSerialiser.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/journalentry/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentriesimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/journalentry/JournalEntriesImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/loan/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/loan/LoanImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/loanrepayment/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanrepaymentimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/loanrepayment/LoanRepaymentImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/office/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `officeimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/office/OfficeImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/recurringdeposit/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `recurringdepositimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/recurringdeposit/RecurringDepositImportHandler.java` | Translate Java class logic to idiomatic Go |
| `recurringdeposittransactionimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/recurringdeposit/RecurringDepositTransactionImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/savings/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `savingsimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/savings/SavingsImportHandler.java` | Translate Java class logic to idiomatic Go |
| `savingstransactionclientcheck.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/savings/SavingsTransactionClientCheck.java` | Translate Java class logic to idiomatic Go |
| `savingstransactionimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/savings/SavingsTransactionImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/sharedaccount/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `sharedaccountimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/sharedaccount/SharedAccountImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/staff/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/staff/StaffImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/importhandler/users/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `userimporthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/importhandler/users/UserImportHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/mapping/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `importdocumentmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/mapping/ImportDocumentMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/infrastructure/bulkimport/populator/` (17 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/AbstractWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |
| `centersheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/CenterSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `chargesheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/ChargeSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `clientsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/ClientSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `extrassheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/ExtrasSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `fixeddepositproductsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/FixedDepositProductSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `glaccountsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/GlAccountSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `groupsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/GroupSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `loanproductsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/LoanProductSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `officesheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/OfficeSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `personnelsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/PersonnelSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `recurringdepositproductsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/RecurringDepositProductSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `rolesheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/RoleSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `savingsaccountsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/SavingsAccountSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `savingsproductsheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/SavingsProductSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `sharedproductssheetpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/SharedProductsSheetPopulator.java` | Translate Java class logic to idiomatic Go |
| `workbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/WorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/centers/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centersworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/centers/CentersWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/charge/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargeworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/charge/ChargeWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/chartofaccounts/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chartofaccountsworkbook.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/chartofaccounts/ChartOfAccountsWorkbook.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/client/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientdatatabletemplatewriter.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/client/ClientDatatableTemplateWriter.java` | Translate Java class logic to idiomatic Go |
| `cliententityworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/client/ClientEntityWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |
| `clientpersonworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/client/ClientPersonWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/comparator/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loancomparatorbystatusactive.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/comparator/LoanComparatorByStatusActive.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/fixeddeposits/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fixeddeposittransactionworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/fixeddeposits/FixedDepositTransactionWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |
| `fixeddepositworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/fixeddeposits/FixedDepositWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/group/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `groupsworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/group/GroupsWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/guarantor/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantorworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/guarantor/GuarantorWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/journalentry/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentriesworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/journalentry/JournalEntriesWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/loan/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/loan/LoanWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/loanrepayment/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanrepaymentworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/loanrepayment/LoanRepaymentWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/office/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `officeworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/office/OfficeWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/recurringdeposit/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `recurringdeposittransactionworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/recurringdeposit/RecurringDepositTransactionWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |
| `recurringdepositworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/recurringdeposit/RecurringDepositWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/savings/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `savingstransactionsworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/savings/SavingsTransactionsWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |
| `savingsworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/savings/SavingsWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/shareaccount/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `sharedaccountworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/shareaccount/SharedAccountWorkBookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/staff/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `staffworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/staff/StaffWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/populator/users/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `userworkbookpopulator.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/populator/users/UserWorkbookPopulator.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/bulkimport/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bulkimporteventlistener.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/service/BulkImportEventListener.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `bulkimportfilesizecheck.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/service/BulkImportFileSizeCheck.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `bulkimportworkbookpopulatorservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/bulkimport/service/BulkImportWorkbookPopulatorService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `bulkimportworkbookpopulatorserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/service/BulkImportWorkbookPopulatorServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `bulkimportworkbookservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/bulkimport/service/BulkImportWorkbookService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `bulkimportworkbookserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/bulkimport/service/BulkImportWorkbookServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/hooks/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hookapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/api/HookApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `hookapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/api/HookApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/hooks/command/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hookcreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/command/HookCreateCommand.java` | Define Go command struct & JSON parsing |
| `hookdeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/command/HookDeleteCommand.java` | Define Go command struct & JSON parsing |
| `hookupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/command/HookUpdateCommand.java` | Define Go command struct & JSON parsing |
| `webhookcommandeventpublisher.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/infrastructure/hooks/command/WebhookCommandEventPublisher.java` | Define Go command struct & JSON parsing |
| `webhookcommandhookafter.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/infrastructure/hooks/command/WebhookCommandHookAfter.java` | Define Go command struct & JSON parsing |
| `webhookcommandhookerror.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/infrastructure/hooks/command/WebhookCommandHookError.java` | Define Go command struct & JSON parsing |

### `internal/infrastructure/hooks/data/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hookcreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `hookcreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `hookdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookData.java` | Port response/template struct with `encoding/json` tags |
| `hookdeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `hookdeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `hookdetailsdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookDetailsData.java` | Port response/template struct with `encoding/json` tags |
| `hookentitydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookEntityData.java` | Port response/template struct with `encoding/json` tags |
| `hookeventdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookEventData.java` | Port response/template struct with `encoding/json` tags |
| `hookfielddata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookFieldData.java` | Port response/template struct with `encoding/json` tags |
| `hookgroupingdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookGroupingData.java` | Port response/template struct with `encoding/json` tags |
| `hooksmsproviderdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookSmsProviderData.java` | Port response/template struct with `encoding/json` tags |
| `hooktemplatedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookTemplateData.java` | Port response/template struct with `encoding/json` tags |
| `hookupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `hookupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/data/HookUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/hooks/domain/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hook.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/Hook.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `hookconfiguration.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/HookConfiguration.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `hookconfigurationrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/HookConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `hookeventresultsetextractor.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/HookEventResultSetExtractor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `hookrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/HookRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `hookresource.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/HookResource.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `hookschema.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/HookSchema.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `hooktemplate.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/HookTemplate.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `hooktemplaterepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/domain/HookTemplateRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/hooks/event/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hookevent.go` | stub | Event | `fineract-core/src/main/java/org/apache/fineract/infrastructure/hooks/event/HookEvent.java` | Port event payload & transactional outbox emitter |
| `hookeventsource.go` | stub | Event | `fineract-core/src/main/java/org/apache/fineract/infrastructure/hooks/event/HookEventSource.java` | Port event payload & transactional outbox emitter |

### `internal/infrastructure/hooks/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hooknotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/exception/HookNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `hooktemplatenotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/exception/HookTemplateNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/hooks/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hookcreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/handler/HookCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `hookdeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/handler/HookDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `hookupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/handler/HookUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/hooks/listener/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineracthooklistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/listener/FineractHookListener.java` | Translate Java class logic to idiomatic Go |
| `hooklistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/listener/HookListener.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/hooks/mapper/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hookeventmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/mapper/HookEventMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `hookfieldmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/mapper/HookFieldMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/infrastructure/hooks/processor/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `elasticsearchhookprocessor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/ElasticSearchHookProcessor.java` | Translate Java class logic to idiomatic Go |
| `hookprocessor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/HookProcessor.java` | Translate Java class logic to idiomatic Go |
| `hookprocessorprovider.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/HookProcessorProvider.java` | Translate Java class logic to idiomatic Go |
| `messagegatewayhookprocessor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/MessageGatewayHookProcessor.java` | Translate Java class logic to idiomatic Go |
| `outboundaddressvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/OutboundAddressValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `outboundproxyselector.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/OutboundProxySelector.java` | Translate Java class logic to idiomatic Go |
| `processorhelper.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/ProcessorHelper.java` | Translate Java class logic to idiomatic Go |
| `twiliohookprocessor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/TwilioHookProcessor.java` | Translate Java class logic to idiomatic Go |
| `webhookprocessor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/WebHookProcessor.java` | Translate Java class logic to idiomatic Go |
| `webhookservice.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/processor/WebHookService.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/hooks/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `hookreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/service/HookReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `hookreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/service/HookReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `hookwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/service/HookWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `hookwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/hooks/service/HookWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/jobs/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `scheduledjobrunnerconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/ScheduledJobRunnerConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `tenantawareequalshashcodeadvice.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/TenantAwareEqualsHashCodeAdvice.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/api/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `inlinejobapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/InlineJobApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `inlinejobresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/InlineJobResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `schedulerapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/SchedulerApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `schedulerapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/SchedulerApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `schedulerjobapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/SchedulerJobApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `schedulerjobapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/SchedulerJobApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `schedulerjobapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/api/SchedulerJobApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/jobs/command/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jobexecutecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/command/JobExecuteCommand.java` | Define Go command struct & JSON parsing |
| `jobupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/command/JobUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/infrastructure/jobs/config/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fineractdatafieldmaxvalueincrementerfactory.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/config/FineractDataFieldMaxValueIncrementerFactory.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobnameproviderconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/config/JobNameProviderConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/data/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jobdetaildata.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobDetailData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobdetaildatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobDetailDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `jobdetailhistorydata.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobDetailHistoryData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobexecuterequest.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobExecuteRequest.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobexecuteresponse.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobExecuteResponse.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobparameterdto.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobParameterDTO.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobupdaterequest.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobUpdateRequest.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobupdateresponse.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/JobUpdateResponse.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerdetaildata.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/SchedulerDetailData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/data/partitionedjobs/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `partitionedjob.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/data/partitionedjobs/PartitionedJob.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/domain/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `customjobparameter.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/domain/CustomJobParameter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `customjobparameterrepository.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/domain/CustomJobParameterRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `customjobparameterrepositoryimpl.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/domain/CustomJobParameterRepositoryImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobexecutionrepository.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/JobExecutionRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobparameter.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/JobParameter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobparameterrepository.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/JobParameterRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `scheduledjobdetail.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/ScheduledJobDetail.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `scheduledjobdetailrepository.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/ScheduledJobDetailRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `scheduledjobrunhistory.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/ScheduledJobRunHistory.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `scheduledjobrunhistoryrepository.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/ScheduledJobRunHistoryRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerdetail.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/SchedulerDetail.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerdetailrepository.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/domain/SchedulerDetailRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/exception/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jobexecutionexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/exception/JobExecutionException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jobnodeidmismatchingexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/exception/JobNodeIdMismatchingException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `jobnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/exception/JobNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanidshardlockedexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/exception/LoanIdsHardLockedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `operationnotallowedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/exception/OperationNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/jobs/filter/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `cobapifilter.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/COBApiFilter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobfilterapimatcher.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/COBFilterApiMatcher.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobfilterhelper.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/COBFilterHelper.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobapifilter.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/LoanCOBApiFilter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobfilterhelper.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/LoanCOBFilterHelper.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobfilterhelperimpl.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/LoanCOBFilterHelperImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanrecalculationrequestmatcher.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/LoanRecalculationRequestMatcher.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `progressiveloanmodelcheckerfilter.go` | stub | Job / COB | `fineract-progressive-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/ProgressiveLoanModelCheckerFilter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `progressiveloanmodelcheckerhelper.go` | stub | Job / COB | `fineract-progressive-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/ProgressiveLoanModelCheckerHelper.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobapifilter.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanCOBApiFilter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobfilterhelper.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanCOBFilterHelper.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobfilterhelperimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanCOBFilterHelperImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanmodelcheckerfilter.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanModelCheckerFilter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanmodelcheckerhelper.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/jobs/filter/WorkingCapitalLoanModelCheckerHelper.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jobexecutecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/handler/JobExecuteCommandHandler.java` | Implement permission check & dispatch to write service |
| `jobupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/handler/JobUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatejobdetailcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/handler/UpdateJobDetailCommandhandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/jobs/service/` (25 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `inlineexecutorservice.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/InlineExecutorService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinejobexecutehandler.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/InlineJobExecuteHandler.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinejobtype.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/InlineJobType.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobname.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobName.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobregisterservice.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobRegisterService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobregisterserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobRegisterServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobschedulerserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobSchedulerServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobstarter.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/JobStarter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `runningjobbusinessdateservice.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/RunningJobBusinessDateService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `scheduledjobreadservice.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/ScheduledJobReadService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `scheduledjobstartservice.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/ScheduledJobStartService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `scheduledjobstartserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/ScheduledJobStartServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerjoblistener.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerjobrunnerreadservice.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerJobRunnerReadService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerjobrunnerreadserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerJobRunnerReadServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerserviceconstants.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerServiceConstants.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerstoplistener.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerStopListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulertriggerlistener.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerTriggerListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulervetoer.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerVetoer.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerwriteplatformservice.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerWritePlatformService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `schedulerwriteplatformservicejparepositoryimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/SchedulerWritePlatformServiceJpaRepositoryImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `stepname.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/jobs/service/StepName.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `stuckjobexecutorservice.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/StuckJobExecutorService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `stuckjobexecutorserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/StuckJobExecutorServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `stuckjoblistener.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/StuckJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/aggregationjob/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentryaggregationjobconfiguration.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentryaggregationjobconstant.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobConstant.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentryaggregationjobexecutiondecider.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobExecutionDecider.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentryaggregationjobreader.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentryaggregationjobwriter.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/JournalEntryAggregationJobWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/aggregationjob/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentryaggregationsummarydata.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/data/JournalEntryAggregationSummaryData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentryaggregationtrackingdata.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/data/JournalEntryAggregationTrackingData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/aggregationjob/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentryaggregationtracking.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/domain/JournalEntryAggregationTracking.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentryaggregationtrackingrepository.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/domain/JournalEntryAggregationTrackingRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentrysummary.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/domain/JournalEntrySummary.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentrysummaryrepository.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/domain/JournalEntrySummaryRepository.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/aggregationjob/listener/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentryaggregationjoblistener.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/listener/JournalEntryAggregationJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/aggregationjob/services/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentryaggregationwriterservice.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/services/JournalEntryAggregationWriterService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `journalentryaggregationwriterserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/services/JournalEntryAggregationWriterServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/aggregationjob/tasklet/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentryaggregationtrackingtasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/aggregationjob/tasklet/JournalEntryAggregationTrackingTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/executealldirtyjobs/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `executealldirtyjobsconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/executealldirtyjobs/ExecuteAllDirtyJobsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `executealldirtyjobstasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/executealldirtyjobs/ExecuteAllDirtyJobsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/increasedateby1day/increasebusinessdateby1day/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `increasebusinessdateby1dayconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/increasedateby1day/increasebusinessdateby1day/IncreaseBusinessDateBy1DayConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `increasebusinessdateby1daytasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/increasedateby1day/increasebusinessdateby1day/IncreaseBusinessDateBy1DayTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/increasedateby1day/increasecobdateby1day/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `increasecobdateby1dayconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/increasedateby1day/increasecobdateby1day/IncreaseCobDateBy1DayConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `increasecobdateby1daytasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/increasedateby1day/increasecobdateby1day/IncreaseCobDateBy1DayTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/jobname/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jobnamedata.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobname/JobNameData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobnameprovider.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobname/JobNameProvider.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobnameservice.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobname/JobNameService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `simplejobnameprovider.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobname/SimpleJobNameProvider.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/jobparameterprovider/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractjobparameterprovider.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobparameterprovider/AbstractJobParameterProvider.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `jobparameterprovider.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobparameterprovider/JobParameterProvider.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobjobparameterprovider.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobparameterprovider/LoanCOBJobParameterProvider.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingscobjobparameterprovider.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/jobparameterprovider/SavingsCOBJobParameterProvider.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/retainedearning/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `retainedearningconfigurationservice.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningConfigurationService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retainedearningjobconfiguration.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retainedearningjobconstant.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobConstant.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retainedearningjobexecutiondecider.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobExecutionDecider.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retainedearningjobreader.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retainedearningjobwriter.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/RetainedEarningJobWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/retainedearning/data/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountgljournalentryannualsummarydata.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/data/AccountGLJournalEntryAnnualSummaryData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/retainedearning/helper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dataparser.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/helper/DataParser.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/retainedearning/listener/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `retainedearningjoblistener.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/listener/RetainedEarningJobListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/retainedearning/model/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountgljournalentryannualsummaryrecord.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/model/AccountGLJournalEntryAnnualSummaryRecord.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/retainedearning/services/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `retainedearningdataservice.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/services/RetainedEarningDataService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retainedearningdataserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/retainedearning/services/RetainedEarningDataServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/jobs/service/updatenpa/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `updatenpaconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/updatenpa/UpdateNpaConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updatenpatasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/jobs/service/updatenpa/UpdateNpaTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/springbatch/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `contextualmessage.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/ContextualMessage.java` | Translate Java class logic to idiomatic Go |
| `fineractjobrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/FineractJobRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `inputchannelinterceptor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/InputChannelInterceptor.java` | Translate Java class logic to idiomatic Go |
| `managerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/ManagerConfig.java` | Translate Java class logic to idiomatic Go |
| `nextjobparametersresolver.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/springbatch/NextJobParametersResolver.java` | Translate Java class logic to idiomatic Go |
| `outputchannelinterceptor.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/OutputChannelInterceptor.java` | Translate Java class logic to idiomatic Go |
| `propertyservice.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/springbatch/PropertyService.java` | Translate Java class logic to idiomatic Go |
| `propertyserviceimpl.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/PropertyServiceImpl.java` | Translate Java class logic to idiomatic Go |
| `springbatchjobconstants.go` | stub | Constants | `fineract-core/src/main/java/org/apache/fineract/infrastructure/springbatch/SpringBatchJobConstants.java` | Port exported Go constants & typed enums |
| `stepretrypolicyfactory.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/springbatch/StepRetryPolicyFactory.java` | Translate Java class logic to idiomatic Go |
| `workerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/WorkerConfig.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/springbatch/messagehandler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `messagehandlerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/MessageHandlerConfig.java` | Translate Java class logic to idiomatic Go |
| `stepexecutionrequesthandler.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/StepExecutionRequestHandler.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/springbatch/messagehandler/conditions/jms/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jmsmanagercondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/conditions/jms/JmsManagerCondition.java` | Translate Java class logic to idiomatic Go |
| `jmsworkercondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/conditions/jms/JmsWorkerCondition.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/springbatch/messagehandler/conditions/kafka/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `kafkamanagercondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/conditions/kafka/KafkaManagerCondition.java` | Translate Java class logic to idiomatic Go |
| `kafkaremotejobtopicautocreatecondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/conditions/kafka/KafkaRemoteJobTopicAutoCreateCondition.java` | Translate Java class logic to idiomatic Go |
| `kafkaworkercondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/conditions/kafka/KafkaWorkerCondition.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/springbatch/messagehandler/conditions/spring/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `springeventmanagercondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/conditions/spring/SpringEventManagerCondition.java` | Translate Java class logic to idiomatic Go |
| `springeventworkercondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/conditions/spring/SpringEventWorkerCondition.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/springbatch/messagehandler/jms/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jmsbatchworkermessagelistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/jms/JmsBatchWorkerMessageListener.java` | Translate Java class logic to idiomatic Go |
| `jmsbrokerconfiguration.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/jms/JmsBrokerConfiguration.java` | Translate Java class logic to idiomatic Go |
| `jmsmanagerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/jms/JmsManagerConfig.java` | Translate Java class logic to idiomatic Go |
| `jmsworkerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/jms/JmsWorkerConfig.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/springbatch/messagehandler/kafka/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `kafkajobtopicconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/kafka/KafkaJobTopicConfig.java` | Translate Java class logic to idiomatic Go |
| `kafkamanagerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/kafka/KafkaManagerConfig.java` | Translate Java class logic to idiomatic Go |
| `kafkaremotemessagelistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/kafka/KafkaRemoteMessageListener.java` | Translate Java class logic to idiomatic Go |
| `kafkaworkerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/kafka/KafkaWorkerConfig.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/springbatch/messagehandler/spring/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `springeventmanagerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/spring/SpringEventManagerConfig.java` | Translate Java class logic to idiomatic Go |
| `springeventworkerconfig.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/springbatch/messagehandler/spring/SpringEventWorkerConfig.java` | Translate Java class logic to idiomatic Go |

### `internal/store/postgres/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `store.go` | stub | Store / sqlc | — (Go-native) | Implement `pgx/v5` store wrapper and generate `sqlc` queries |

