# notifications-events

> **Deployable Microservice (skeleton)** · **Wave 5 — Messaging, Events, Documents & Integrations** · Default port: `:8080 (configurable via `ADDR`)`

Owns in-app notifications (`notification`), SMS/email/GCM push gateways & campaigns (`infrastructure/sms`, `gcm`, `campaigns`), external events & Avro event schemas (`infrastructure/event`, all 103 `fineract-avro-schemas` `.avsc` files), document/image management (`infrastructure/documentmanagement`, `infrastructure/s3`), credit bureau integrations (`infrastructure/creditbureau`), and Mojaloop/interoperation APIs (`interoperation`).

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 709 |
| Implemented Go files | 0 |
| Scaffold Go files (entrypoint placeholder) | 1 |
| Stub Go files (awaiting port) | 708 |
| SQL files (migrations + sqlc queries) | 0 |
| API resource files (planned) | 13 |
| Job / COB step files | 18 |
| Unique permission codes discovered | 3 |
| Avro event schemas indexed | 102 (+1 template: `avro-templates/bigdecimal.avsc`) |

## Source Fineract Modules Mapped Here

- fineract-avro-schemas (1 Java helper + 103 `.avsc` schemas → `events/schemas/`)
- fineract-document (`infrastructure/documentmanagement` — note `contentstore` lives in `fineract-common`)
- fineract-provider / fineract-core (`notification`, `interoperation`, `infrastructure/event`, `infrastructure/sms`, `infrastructure/gcm`, `infrastructure/campaigns`, `infrastructure/creditbureau`, `infrastructure/s3`)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/avro/generator/` | 1 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/infrastructure/campaigns/` | 121 |
| `internal/infrastructure/creditbureau/` | 65 |
| `internal/infrastructure/dataintegrityerrorhandler.go/` | 1 |
| `internal/infrastructure/documentmanagement/` | 43 |
| `internal/infrastructure/event/` | 348 |
| `internal/infrastructure/gcm/` | 9 |
| `internal/infrastructure/s3/` | 4 |
| `internal/infrastructure/sms/` | 26 |
| `internal/interoperation/api/` | 2 |
| `internal/interoperation/data/` | 25 |
| `internal/interoperation/domain/` | 9 |
| `internal/interoperation/exception/` | 6 |
| `internal/interoperation/handler/` | 7 |
| `internal/interoperation/serialization/` | 1 |
| `internal/interoperation/service/` | 2 |
| `internal/interoperation/starter/` | 1 |
| `internal/interoperation/util/` | 1 |
| `internal/notification/api/` | 2 |
| `internal/notification/config/` | 1 |
| `internal/notification/data/` | 2 |
| `internal/notification/domain/` | 4 |
| `internal/notification/eventandlistener/` | 7 |
| `internal/notification/service/` | 16 |
| `internal/notification/starter/` | 1 |
| `internal/store/postgres/` | 1 |
| `events/schemas/` | 102 Avro `.avsc` schemas planned |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Domain / Repo | 305 |
| Service | 91 |
| Data DTO | 81 |
| Validator / Serialization | 66 |
| Command Handler | 41 |
| Exception / Error | 27 |
| API Resource | 23 |
| Module / Utility | 19 |
| Job / COB | 18 |
| Wiring / DI | 12 |
| Constants | 7 |
| Command | 6 |
| Event | 6 |
| Mapper | 3 |
| Config | 1 |
| Entrypoint | 1 |
| HTTP API | 1 |
| Store / sqlc | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT verification, `infrastructure/contentstore` interface, validation, errors).

**External / Cross-service integration:**
- PostgreSQL (`notifications_events` DB), Kafka/ActiveMQ/broker (optional — pluggable publisher interface), S3/local object store, SMTP/SMS/FCM providers, external credit bureaus, Mojaloop/interoperation switch.

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string (to be wired in `internal/config`). |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification. |
| `ADDR` | no | Listen address (default `:8080`). |
| `EVENT_BROKER_TYPE` | no | `noop`, `kafka`, or `activemq` (planned). |
| `OBJECT_STORE_TYPE` | no | `local` or `s3` (planned; `S3_BUCKET`, `S3_REGION`, etc.). |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Wire `cmd/server/main.go`, `internal/config/config.go`, `internal/httpapi/server.go`, `internal/store/postgres/store.go`, and `sqlc.yaml`.
- [ ] **2.** Copy/generate Go event structs from all 103 `.avsc` schemas in `fineract-avro-schemas/src/main/avro/` into `events/schemas/` (e.g., `hamba/avro` or `linkedin/goavro`).
- [ ] **3.** Port Liquibase schema migrations for `notification_*`, `m_external_event*`, `m_sms_*`, `m_campaign*`, `m_document`, `m_image`, `m_creditbureau*`, and `interop_*`.
- [ ] **4.** Port `internal/notification/*` (notification creation, read/unread tracking, user/office/role targeting).
- [ ] **5.** Port `internal/infrastructure/event/*` (transactional outbox table, external event configuration toggle per event type, batch publisher, retry/DLQ, Kafka/ActiveMQ adapters).
- [ ] **6.** Port `internal/infrastructure/documentmanagement/*` and `internal/infrastructure/s3/*` (backed by `fineract-common/internal/infrastructure/contentstore`).
- [ ] **7.** Port `internal/infrastructure/sms/*`, `internal/infrastructure/gcm/*`, and `internal/infrastructure/campaigns/*` (triggered/scheduled SMS & email campaigns, provider webhook callbacks, opt-out handling).
- [ ] **8.** Port `internal/infrastructure/creditbureau/*` (credit bureau configuration, token cache, report fetch/upload adapter interface).
- [ ] **9.** Port `internal/interoperation/*` (Mojaloop/FSPIOP-compatible party lookup, quote, transfer, account identifiers).
- [ ] **10.** Add tests for Avro schema round-trip compatibility, outbox idempotency/retry, S3/local file upload safety (MIME/size/path traversal), and campaign scheduling.

## HTTP API Endpoints

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/infrastructure/campaigns/email/api/emailapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/api/EmailApiResource.java` | `/v1/email`, `pendingEmail`, `sentEmail`, `messageByStatus`, `failedEmail`, `{resourceId}` |
| `internal/infrastructure/campaigns/email/api/emailcampaignapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/api/EmailCampaignApiResource.java` | `/v1/email/campaign`, `{resourceId}`, `preview`, `template`, `template/{resourceId}` |
| `internal/infrastructure/campaigns/email/api/emailconfigurationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/api/EmailConfigurationApiResource.java` | `/v1/email/configuration` |
| `internal/infrastructure/campaigns/sms/api/smscampaignapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/api/SmsCampaignApiResource.java` | `/v1/smscampaigns`, `template`, `{resourceId}`, `{campaignId}`, `preview` |
| `internal/infrastructure/creditbureau/api/creditbureauconfigurationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/api/CreditBureauConfigurationApiResource.java` | `/v1/CreditBureauConfiguration`, `/mappings`, `/organisationCreditBureau`, `/config/{organisationCreditBureauId}`, `/loanProduct`, `/loanProduct/{loanProductId}` (+4 more) |
| `internal/infrastructure/creditbureau/api/creditbureauintegrationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/api/CreditBureauIntegrationApiResource.java` | `/v1/creditBureauIntegration`, `creditReport`, `addCreditReport`, `saveCreditReport`, `creditReport/{creditBureauId}`, `deleteCreditReport/{creditBureauId}` |
| `internal/infrastructure/documentmanagement/api/documentapiresource.go` | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/api/DocumentApiResource.java` | `/v1/{entityType}/{entityId}/documents`, `{documentId}`, `{documentId}/attachment` |
| `internal/infrastructure/documentmanagement/api/imagesapiresource.go` | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/api/ImagesApiResource.java` | `/v1/{entityType}/{entityId}/images` |
| `internal/infrastructure/event/external/api/externaleventconfigurationapiresource.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/api/ExternalEventConfigurationApiResource.java` | `/v1/externalevents/configuration` |
| `internal/infrastructure/event/external/api/internalexternaleventsapiresource.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/api/InternalExternalEventsApiResource.java` | `/v1/internal/externalevents` |
| `internal/infrastructure/sms/api/smsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/api/SmsApiResource.java` | `/v1/sms`, `{resourceId}`, `{campaignId}/messageByStatus` |
| `internal/interoperation/api/interopapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/interoperation/api/InteropApiResource.java` | `/v1/interoperation`, `health`, `accounts/{accountId}`, `accounts/{accountId}/transactions`, `accounts/{accountId}/identifiers`, `parties/{idType}/{idValue}` (+10 more) |
| `internal/notification/api/notificationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/notification/api/NotificationApiResource.java` | `/v1/notifications` |

## Database Tables & Migrations

### Fineract Liquibase Tables to Review / Port (11 matched)

`interop_identifier`, `m_creditbureau`, `m_creditbureau_configuration`, `m_creditbureau_loanproduct_mapping`, `m_creditbureau_token`, `m_document`, `m_external_event`, `m_external_event_configuration`, `m_image`, `notification_generator`, `notification_mapper`

## Permissions Discovered (3)

`ACTIVATE_COMMAND`, `CLOSE_COMMAND`, `REACTIVATE_COMMAND`

## Background Jobs & COB Business Steps (18)

| Go File | Java Source |
| --- | --- |
| `internal/infrastructure/campaigns/jobs/reportoutputfiles.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/ReportOutputFiles.java` |
| `internal/infrastructure/campaigns/jobs/executeemail/executeemailconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/executeemail/ExecuteEmailConfig.java` |
| `internal/infrastructure/campaigns/jobs/executeemail/executeemailtasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/executeemail/ExecuteEmailTasklet.java` |
| `internal/infrastructure/campaigns/jobs/executereportmailingjobs/executereportmailingjobsconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/executereportmailingjobs/ExecuteReportMailingJobsConfig.java` |
| `internal/infrastructure/campaigns/jobs/executereportmailingjobs/executereportmailingjobstasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/executereportmailingjobs/ExecuteReportMailingJobsTasklet.java` |
| `internal/infrastructure/campaigns/jobs/getdeliveryreportsfromsmsgateway/getdeliveryreportsfromsmsgatewayconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/getdeliveryreportsfromsmsgateway/GetDeliveryReportsFromSmsGatewayConfig.java` |
| `internal/infrastructure/campaigns/jobs/getdeliveryreportsfromsmsgateway/getdeliveryreportsfromsmsgatewaytasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/getdeliveryreportsfromsmsgateway/GetDeliveryReportsFromSmsGatewayTasklet.java` |
| `internal/infrastructure/campaigns/jobs/sendmessagetosmsgateway/sendmessagetosmsgatewayconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/sendmessagetosmsgateway/SendMessageToSmsGatewayConfig.java` |
| `internal/infrastructure/campaigns/jobs/sendmessagetosmsgateway/sendmessagetosmsgatewaytasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/sendmessagetosmsgateway/SendMessageToSmsGatewayTasklet.java` |
| `internal/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/emailparammappingexception.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/EmailParamMappingException.java` |
| `internal/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/updateemailoutboundwithcampaignmessageconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/UpdateEmailOutboundWithCampaignMessageConfig.java` |
| `internal/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/updateemailoutboundwithcampaignmessagetasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/UpdateEmailOutboundWithCampaignMessageTasklet.java` |
| `internal/infrastructure/campaigns/jobs/updatesmsoutboundwithcampaignmessage/updatesmsoutboundwithcampaignmessageconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updatesmsoutboundwithcampaignmessage/UpdateSmsOutboundWithCampaignMessageConfig.java` |
| `internal/infrastructure/campaigns/jobs/updatesmsoutboundwithcampaignmessage/updatesmsoutboundwithcampaignmessagetasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updatesmsoutboundwithcampaignmessage/UpdateSmsOutboundWithCampaignMessageTasklet.java` |
| `internal/infrastructure/event/external/jobs/purgeexternaleventsconfig.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/jobs/PurgeExternalEventsConfig.java` |
| `internal/infrastructure/event/external/jobs/purgeexternaleventstasklet.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/jobs/PurgeExternalEventsTasklet.java` |
| `internal/infrastructure/event/external/jobs/sendasynchronouseventsconfig.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/jobs/SendAsynchronousEventsConfig.java` |
| `internal/infrastructure/event/external/jobs/sendasynchronouseventstasklet.go` | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/jobs/SendAsynchronousEventsTasklet.java` |

## Avro Event Schemas (`fineract-avro-schemas` → `events/schemas/`, 102 total)

Generate Go event structs from `/home/jkolaka/fineract/fineract-avro-schemas/src/main/avro/` before wiring publishers/consumers:

| Domain Folder | Schema File (`.avsc`) | Target Location |
| --- | --- | --- |
| `(root)` | `BulkMessageItemV1.avsc` | `events/schemas/BulkMessageItemV1.avsc` |
| `(root)` | `BulkMessagePayloadV1.avsc` | `events/schemas/BulkMessagePayloadV1.avsc` |
| `(root)` | `MessageV1.avsc` | `events/schemas/MessageV1.avsc` |
| `client/v1` | `client/v1/ClientCollateralManagementV1.avsc` | `events/schemas/client/v1/ClientCollateralManagementV1.avsc` |
| `client/v1` | `client/v1/ClientDataV1.avsc` | `events/schemas/client/v1/ClientDataV1.avsc` |
| `client/v1` | `client/v1/ClientTimelineDataV1.avsc` | `events/schemas/client/v1/ClientTimelineDataV1.avsc` |
| `document/v1` | `document/v1/DocumentDataV1.avsc` | `events/schemas/document/v1/DocumentDataV1.avsc` |
| `fixeddeposit/v1` | `fixeddeposit/v1/FixedDepositAccountDataV1.avsc` | `events/schemas/fixeddeposit/v1/FixedDepositAccountDataV1.avsc` |
| `generic/v1` | `generic/v1/CalendarDataV1.avsc` | `events/schemas/generic/v1/CalendarDataV1.avsc` |
| `generic/v1` | `generic/v1/CodeValueDataV1.avsc` | `events/schemas/generic/v1/CodeValueDataV1.avsc` |
| `generic/v1` | `generic/v1/CommandProcessingResultV1.avsc` | `events/schemas/generic/v1/CommandProcessingResultV1.avsc` |
| `generic/v1` | `generic/v1/CurrencyDataV1.avsc` | `events/schemas/generic/v1/CurrencyDataV1.avsc` |
| `generic/v1` | `generic/v1/EnumOptionDataV1.avsc` | `events/schemas/generic/v1/EnumOptionDataV1.avsc` |
| `generic/v1` | `generic/v1/StringEnumOptionDataV1.avsc` | `events/schemas/generic/v1/StringEnumOptionDataV1.avsc` |
| `gl/v1` | `gl/v1/GLAccountDataV1.avsc` | `events/schemas/gl/v1/GLAccountDataV1.avsc` |
| `group/v1` | `group/v1/GroupGeneralDataV1.avsc` | `events/schemas/group/v1/GroupGeneralDataV1.avsc` |
| `group/v1` | `group/v1/GroupRoleDataV1.avsc` | `events/schemas/group/v1/GroupRoleDataV1.avsc` |
| `loan/v1` | `loan/v1/CollectionDataV1.avsc` | `events/schemas/loan/v1/CollectionDataV1.avsc` |
| `loan/v1` | `loan/v1/DelinquencyBucketDataV1.avsc` | `events/schemas/loan/v1/DelinquencyBucketDataV1.avsc` |
| `loan/v1` | `loan/v1/DelinquencyPausePeriodV1.avsc` | `events/schemas/loan/v1/DelinquencyPausePeriodV1.avsc` |
| `loan/v1` | `loan/v1/DelinquencyRangeDataV1.avsc` | `events/schemas/loan/v1/DelinquencyRangeDataV1.avsc` |
| `loan/v1` | `loan/v1/DisbursementDataV1.avsc` | `events/schemas/loan/v1/DisbursementDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanAccountDataV1.avsc` | `events/schemas/loan/v1/LoanAccountDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanAccountDelinquencyRangeDataV1.avsc` | `events/schemas/loan/v1/LoanAccountDelinquencyRangeDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanAccountStayedLockedDataV1.avsc` | `events/schemas/loan/v1/LoanAccountStayedLockedDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanAccountSummaryDataV1.avsc` | `events/schemas/loan/v1/LoanAccountSummaryDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanAccountsStayedLockedDataV1.avsc` | `events/schemas/loan/v1/LoanAccountsStayedLockedDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanAmountDataV1.avsc` | `events/schemas/loan/v1/LoanAmountDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanApplicationTimelineDataV1.avsc` | `events/schemas/loan/v1/LoanApplicationTimelineDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanChargeDataRangeViewV1.avsc` | `events/schemas/loan/v1/LoanChargeDataRangeViewV1.avsc` |
| `loan/v1` | `loan/v1/LoanChargeDataV1.avsc` | `events/schemas/loan/v1/LoanChargeDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanChargeDeletedV1.avsc` | `events/schemas/loan/v1/LoanChargeDeletedV1.avsc` |
| `loan/v1` | `loan/v1/LoanChargePaidByDataV1.avsc` | `events/schemas/loan/v1/LoanChargePaidByDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanInstallmentChargeDataV1.avsc` | `events/schemas/loan/v1/LoanInstallmentChargeDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanInstallmentDelinquencyBucketDataV1.avsc` | `events/schemas/loan/v1/LoanInstallmentDelinquencyBucketDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanInterestRecalculationDataV1.avsc` | `events/schemas/loan/v1/LoanInterestRecalculationDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanOwnershipTransferDataV1.avsc` | `events/schemas/loan/v1/LoanOwnershipTransferDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanProductBorrowerCycleVariationDataV1.avsc` | `events/schemas/loan/v1/LoanProductBorrowerCycleVariationDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanProductDataV1.avsc` | `events/schemas/loan/v1/LoanProductDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanProductGuaranteeDataV1.avsc` | `events/schemas/loan/v1/LoanProductGuaranteeDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanProductInterestRecalculationDataV1.avsc` | `events/schemas/loan/v1/LoanProductInterestRecalculationDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanRepaymentDueDataV1.avsc` | `events/schemas/loan/v1/LoanRepaymentDueDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanScheduleDataV1.avsc` | `events/schemas/loan/v1/LoanScheduleDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanSchedulePeriodDataV1.avsc` | `events/schemas/loan/v1/LoanSchedulePeriodDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanStatusEnumDataV1.avsc` | `events/schemas/loan/v1/LoanStatusEnumDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanSummaryDataV1.avsc` | `events/schemas/loan/v1/LoanSummaryDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanTermVariationsDataV1.avsc` | `events/schemas/loan/v1/LoanTermVariationsDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanTransactionAdjustmentDataV1.avsc` | `events/schemas/loan/v1/LoanTransactionAdjustmentDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanTransactionDataV1.avsc` | `events/schemas/loan/v1/LoanTransactionDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanTransactionEnumDataV1.avsc` | `events/schemas/loan/v1/LoanTransactionEnumDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanTransactionFlagsDataV1.avsc` | `events/schemas/loan/v1/LoanTransactionFlagsDataV1.avsc` |
| `loan/v1` | `loan/v1/LoanTransactionRelationDataV1.avsc` | `events/schemas/loan/v1/LoanTransactionRelationDataV1.avsc` |
| `loan/v1` | `loan/v1/OriginatorDetailsV1.avsc` | `events/schemas/loan/v1/OriginatorDetailsV1.avsc` |
| `loan/v1` | `loan/v1/RepaymentDueDataV1.avsc` | `events/schemas/loan/v1/RepaymentDueDataV1.avsc` |
| `loan/v1` | `loan/v1/RepaymentPastDueDataV1.avsc` | `events/schemas/loan/v1/RepaymentPastDueDataV1.avsc` |
| `loan/v1` | `loan/v1/UnpaidChargeDataV1.avsc` | `events/schemas/loan/v1/UnpaidChargeDataV1.avsc` |
| `office/v1` | `office/v1/OfficeDataV1.avsc` | `events/schemas/office/v1/OfficeDataV1.avsc` |
| `payment/v1` | `payment/v1/PaymentDetailDataV1.avsc` | `events/schemas/payment/v1/PaymentDetailDataV1.avsc` |
| `payment/v1` | `payment/v1/PaymentTypeDataV1.avsc` | `events/schemas/payment/v1/PaymentTypeDataV1.avsc` |
| `portfolio/v1` | `portfolio/v1/ChargeDataV1.avsc` | `events/schemas/portfolio/v1/ChargeDataV1.avsc` |
| `portfolio/v1` | `portfolio/v1/PortfolioAccountDataV1.avsc` | `events/schemas/portfolio/v1/PortfolioAccountDataV1.avsc` |
| `portfolio/v1` | `portfolio/v1/RateDataV1.avsc` | `events/schemas/portfolio/v1/RateDataV1.avsc` |
| `recurringdeposit/v1` | `recurringdeposit/v1/RecurringDepositAccountDataV1.avsc` | `events/schemas/recurringdeposit/v1/RecurringDepositAccountDataV1.avsc` |
| `savings/v1` | `savings/v1/AccountTransferDataV1.avsc` | `events/schemas/savings/v1/AccountTransferDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountApplicationTimelineDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountApplicationTimelineDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountChargeDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountChargeDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountChargesPaidByDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountChargesPaidByDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountStatusEnumDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountStatusEnumDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountStayedLockedDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountStayedLockedDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountSubStatusEnumDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountSubStatusEnumDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountSummaryDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountSummaryDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountTransactionDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountTransactionDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountTransactionEnumDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountTransactionEnumDataV1.avsc` |
| `savings/v1` | `savings/v1/SavingsAccountsStayedLockedDataV1.avsc` | `events/schemas/savings/v1/SavingsAccountsStayedLockedDataV1.avsc` |
| `share/v1` | `share/v1/ShareAccountApplicationTimelineDataV1.avsc` | `events/schemas/share/v1/ShareAccountApplicationTimelineDataV1.avsc` |
| `share/v1` | `share/v1/ShareAccountDataV1.avsc` | `events/schemas/share/v1/ShareAccountDataV1.avsc` |
| `share/v1` | `share/v1/ShareAccountStatusEnumDataV1.avsc` | `events/schemas/share/v1/ShareAccountStatusEnumDataV1.avsc` |
| `share/v1` | `share/v1/ShareAccountSummaryDataV1.avsc` | `events/schemas/share/v1/ShareAccountSummaryDataV1.avsc` |
| `share/v1` | `share/v1/ShareAccountTransactionDataV1.avsc` | `events/schemas/share/v1/ShareAccountTransactionDataV1.avsc` |
| `share/v1` | `share/v1/ShareProductDataV1.avsc` | `events/schemas/share/v1/ShareProductDataV1.avsc` |
| `share/v1` | `share/v1/ShareProductMarketPriceDataV1.avsc` | `events/schemas/share/v1/ShareProductMarketPriceDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalBreachDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalBreachDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalDelinquencyBucketDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalDelinquencyBucketDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalDelinquencyMinimumPaymentPeriodAndRuleDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalDelinquencyMinimumPaymentPeriodAndRuleDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanAccountDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanAccountDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanAccountStayedLockedDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanAccountStayedLockedDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanAccountsStayedLockedDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanAccountsStayedLockedDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanBreachSchedulePeriodDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanBreachSchedulePeriodDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanChargeDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanChargeDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanChargePaidByDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanChargePaidByDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanCollectionDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanCollectionDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanDelinquencyDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanDelinquencyDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanDelinquencySchedulePeriodDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanDelinquencySchedulePeriodDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanDelinquencyScheduleTagDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanDelinquencyScheduleTagDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanDisbursementDetailDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanDisbursementDetailDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanJournalEntryDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanJournalEntryDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanPeriodPaymentRateChangeDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanPeriodPaymentRateChangeDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanSummaryDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanSummaryDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanTransactionAdjustmentDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanTransactionAdjustmentDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalLoanTransactionDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalLoanTransactionDataV1.avsc` |
| `workingcapitalloan/v1` | `workingcapitalloan/v1/WorkingCapitalNearBreachDataV1.avsc` | `events/schemas/workingcapitalloan/v1/WorkingCapitalNearBreachDataV1.avsc` |

## Notes & Scope Guidance

Currently a complete skeleton (0 implemented files). All 103 Avro schema folders now exist under `events/schemas/` and every `.avsc` file is indexed below.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (709 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `cmd/server/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `main.go` | scaffold | Entrypoint | — (Go-native) | Wire DB pool, config, routes, graceful shutdown |

### `internal/avro/generator/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bytebufferserializable.go` | stub | Module / Utility | `fineract-avro-schemas/src/main/java/org/apache/fineract/avro/generator/ByteBufferSerializable.java` | Translate Java class logic to idiomatic Go |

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

### `internal/infrastructure/campaigns/constants/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `campaigntype.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/constants/CampaignType.java` | Port exported Go constants & typed enums |

### `internal/infrastructure/campaigns/email/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emailapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/EmailApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `scheduledemailconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/ScheduledEmailConstants.java` | Port exported Go constants & typed enums |

### `internal/infrastructure/campaigns/email/api/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emailapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/api/EmailApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `emailapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/api/EmailApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `emailcampaignapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/api/EmailCampaignApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `emailconfigurationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/api/EmailConfigurationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/campaigns/email/data/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emailbusinessrulesdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailBusinessRulesData.java` | Port response/template struct with `encoding/json` tags |
| `emailcampaigndata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailCampaignData.java` | Port response/template struct with `encoding/json` tags |
| `emailcampaigntimeline.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailCampaignTimeLine.java` | Port response/template struct with `encoding/json` tags |
| `emailcampaignvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailCampaignValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `emailconfigurationdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailConfigurationData.java` | Port response/template struct with `encoding/json` tags |
| `emailconfigurationvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailConfigurationValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `emaildata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailData.java` | Port response/template struct with `encoding/json` tags |
| `emaildatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `emailmessagewithattachmentdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/EmailMessageWithAttachmentData.java` | Port response/template struct with `encoding/json` tags |
| `previewcampaignmessage.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/PreviewCampaignMessage.java` | Port response/template struct with `encoding/json` tags |
| `scheduledemailenumerations.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/data/ScheduledEmailEnumerations.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/campaigns/email/domain/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emailcampaign.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailCampaign.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailcampaignrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailCampaignRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailcampaignstatus.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailCampaignStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailcampaignstatusenumerations.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailCampaignStatusEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailcampaigntype.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailCampaignType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailconfiguration.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailConfiguration.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailconfigurationrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailmessage.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailMessage.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailmessageassembler.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailMessageAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailmessageenumerations.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailMessageEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailmessagerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailMessageRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `emailmessagestatustype.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/EmailMessageStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `scheduledemailattachmentfileformat.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/ScheduledEmailAttachmentFileFormat.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `scheduledemailstretchyreportparamdateoption.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/domain/ScheduledEmailStretchyReportParamDateOption.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/campaigns/email/exception/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emailbusinessrulenotfound.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/exception/EmailBusinessRuleNotFound.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `emailcampaignmustbeclosedtobedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/exception/EmailCampaignMustBeClosedToBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `emailcampaignmustbeclosedtoeditexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/exception/EmailCampaignMustBeClosedToEditException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `emailcampaignnotfound.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/exception/EmailCampaignNotFound.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `emailconfigurationnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/exception/EmailConfigurationNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `emailconfigurationsmtpusernamenotvalid.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/exception/EmailConfigurationSMTPUsernameNotValid.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `emailnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/exception/EmailNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/campaigns/email/handler/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activateemailcampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/ActivateEmailCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `closeemailcampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/CloseEmailCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `createemailcampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/CreateEmailCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `createemailcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/CreateEmailCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteemailcampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/DeleteEmailCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteemailcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/DeleteEmailCommandHandler.java` | Implement permission check & dispatch to write service |
| `reactivateemailcampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/ReactivateEmailCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateemailcampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/UpdateEmailCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateemailcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/UpdateEmailCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateemailconfigurationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/handler/UpdateEmailConfigurationCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/campaigns/email/service/` (16 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emailcampaigndomainservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailCampaignDomainService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailcampaigndomainserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailCampaignDomainServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailcampaignreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailCampaignReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailcampaignreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailCampaignReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailcampaignwriteplatformcommandhandlerimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailCampaignWritePlatformCommandHandlerImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailcampaignwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailCampaignWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailconfigurationreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailConfigurationReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailconfigurationreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailConfigurationReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailconfigurationwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailConfigurationWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailconfigurationwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailConfigurationWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailmessagejobemailservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailMessageJobEmailService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailmessagejobemailserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailMessageJobEmailServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `emailwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/email/service/EmailWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/campaigns/helper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsconfigutils.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/helper/SmsConfigUtils.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/campaigns/jobs/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reportoutputfiles.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/ReportOutputFiles.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/campaigns/jobs/executeemail/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `executeemailconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/executeemail/ExecuteEmailConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `executeemailtasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/executeemail/ExecuteEmailTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/campaigns/jobs/executereportmailingjobs/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `executereportmailingjobsconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/executereportmailingjobs/ExecuteReportMailingJobsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `executereportmailingjobstasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/executereportmailingjobs/ExecuteReportMailingJobsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/campaigns/jobs/getdeliveryreportsfromsmsgateway/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `getdeliveryreportsfromsmsgatewayconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/getdeliveryreportsfromsmsgateway/GetDeliveryReportsFromSmsGatewayConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `getdeliveryreportsfromsmsgatewaytasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/getdeliveryreportsfromsmsgateway/GetDeliveryReportsFromSmsGatewayTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/campaigns/jobs/sendmessagetosmsgateway/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `sendmessagetosmsgatewayconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/sendmessagetosmsgateway/SendMessageToSmsGatewayConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `sendmessagetosmsgatewaytasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/sendmessagetosmsgateway/SendMessageToSmsGatewayTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emailparammappingexception.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/EmailParamMappingException.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updateemailoutboundwithcampaignmessageconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/UpdateEmailOutboundWithCampaignMessageConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updateemailoutboundwithcampaignmessagetasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updateemailoutboundwithcampaignmessage/UpdateEmailOutboundWithCampaignMessageTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/campaigns/jobs/updatesmsoutboundwithcampaignmessage/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `updatesmsoutboundwithcampaignmessageconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updatesmsoutboundwithcampaignmessage/UpdateSmsOutboundWithCampaignMessageConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updatesmsoutboundwithcampaignmessagetasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/jobs/updatesmsoutboundwithcampaignmessage/UpdateSmsOutboundWithCampaignMessageTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/campaigns/sms/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smscampaignapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/api/SmsCampaignApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/campaigns/sms/constants/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smscampaignconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/constants/SmsCampaignConstants.java` | Port exported Go constants & typed enums |
| `smscampaignenumerations.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/constants/SmsCampaignEnumerations.java` | Port exported Go constants & typed enums |
| `smscampaignstatus.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/constants/SmsCampaignStatus.java` | Port exported Go constants & typed enums |
| `smscampaigntriggertype.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/constants/SmsCampaignTriggerType.java` | Port exported Go constants & typed enums |

### `internal/infrastructure/campaigns/sms/data/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `campaignpreviewdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/CampaignPreviewData.java` | Port response/template struct with `encoding/json` tags |
| `messagegatewayconfigurationdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/MessageGatewayConfigurationData.java` | Port response/template struct with `encoding/json` tags |
| `smsbusinessrulesdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/SmsBusinessRulesData.java` | Port response/template struct with `encoding/json` tags |
| `smscampaigndata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/SmsCampaignData.java` | Port response/template struct with `encoding/json` tags |
| `smscampaigntimeline.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/SmsCampaignTimeLine.java` | Port response/template struct with `encoding/json` tags |
| `smsproviderdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/SmsProviderData.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/campaigns/sms/data/dto/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smscampaigncreationdto.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/dto/SmsCampaignCreationDto.java` | Port response/template struct with `encoding/json` tags |
| `smscampaigndto.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/dto/SmsCampaignDto.java` | Port response/template struct with `encoding/json` tags |
| `smscampaignhandlerdto.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/dto/SmsCampaignHandlerDto.java` | Port response/template struct with `encoding/json` tags |
| `smscampaignparamreq.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/dto/SmsCampaignParamReq.java` | Port response/template struct with `encoding/json` tags |
| `smscampaignpreviewdto.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/dto/SmsCampaignPreviewDto.java` | Port response/template struct with `encoding/json` tags |
| `smscampaignupdatedto.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/data/dto/SmsCampaignUpdateDto.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/campaigns/sms/domain/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smscampaign.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/domain/SmsCampaign.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `smscampaignrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/domain/SmsCampaignRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `smscampaignstatusenumerations.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/domain/SmsCampaignStatusEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/campaigns/sms/exception/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `connectionfailureexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/exception/ConnectionFailureException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `smscampaignmustbeclosedtobedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/exception/SmsCampaignMustBeClosedToBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `smscampaignmustbeclosedtoeditexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/exception/SmsCampaignMustBeClosedToEditException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `smscampaignnamealreadyexistsexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/exception/SmsCampaignNameAlreadyExistsException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `smscampaignnotfound.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/exception/SmsCampaignNotFound.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `smsruntimeexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/exception/SmsRuntimeException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/campaigns/sms/handler/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activatesmscampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/handler/ActivateSmsCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `closesmscampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/handler/CloseSmsCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `createsmscampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/handler/CreateSmsCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletesmscampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/handler/DeleteSmsCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `reactivatesmscampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/handler/ReactivateSmsCampaignCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatesmscampaigncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/handler/UpdateSmsCampaignCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/campaigns/sms/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smscampaignvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/serialization/SmsCampaignValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/campaigns/sms/service/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smscampaigndomainservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/service/SmsCampaignDomainService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smscampaigndomainserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/service/SmsCampaignDomainServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smscampaigndropdownreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/service/SmsCampaignDropdownReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smscampaigndropdownreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/service/SmsCampaignDropdownReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smscampaignreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/service/SmsCampaignReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smscampaignreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/service/SmsCampaignReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smscampaignwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/service/SmsCampaignWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smscampaignwriteplatformservicejpaimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/campaigns/sms/service/SmsCampaignWritePlatformServiceJpaImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/creditbureau/api/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `creditbureauconfigurationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/api/CreditBureauConfigurationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `creditbureauconfigurationapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/api/CreditBureauConfigurationApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `creditbureauintegrationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/api/CreditBureauIntegrationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `creditbureauintegrationapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/api/CreditBureauIntegrationApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/creditbureau/data/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `creditbureauconfigurationdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditBureauConfigurationData.java` | Port response/template struct with `encoding/json` tags |
| `creditbureauconfigurations.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditBureauConfigurations.java` | Port response/template struct with `encoding/json` tags |
| `creditbureaudata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditBureauData.java` | Port response/template struct with `encoding/json` tags |
| `creditbureauloanproductmappingdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditBureauLoanProductMappingData.java` | Port response/template struct with `encoding/json` tags |
| `creditbureaumasterdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditBureauMasterData.java` | Port response/template struct with `encoding/json` tags |
| `creditbureauproduct.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditBureauProduct.java` | Port response/template struct with `encoding/json` tags |
| `creditbureaureportdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditBureauReportData.java` | Port response/template struct with `encoding/json` tags |
| `creditreportdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditReportData.java` | Port response/template struct with `encoding/json` tags |
| `creditreportreadplatformserviceimpl.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/CreditReportReadPlatformServiceImpl.java` | Port response/template struct with `encoding/json` tags |
| `organisationcreditbureaudata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/data/OrganisationCreditBureauData.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/creditbureau/domain/` (17 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `creditbureau.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureau.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureauconfiguration.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauConfiguration.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureauconfigurationprojection.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauConfigurationProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureauconfigurationrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureauconfigurationrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauConfigurationRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureauloanproductmapping.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauLoanProductMapping.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureauloanproductmappingprojection.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauLoanProductMappingProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureauloanproductmappingrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauLoanProductMappingRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureaurepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditbureautoken.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditBureauToken.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditreport.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditReport.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditreportrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/CreditReportRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `organisationcreditbureau.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/OrganisationCreditBureau.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `organisationcreditbureauprojection.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/OrganisationCreditBureauProjection.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `organisationcreditbureaurepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/OrganisationCreditBureauRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tokenrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/TokenRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `tokenrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/domain/TokenRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/creditbureau/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `creditreportnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/exception/CreditReportNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/creditbureau/handler/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addcreditbureauconfigurationdatacommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/AddCreditBureauConfigurationDataCommandHandler.java` | Implement permission check & dispatch to write service |
| `addorganisationcreditbureaucommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/AddOrganisationCreditBureauCommandHandler.java` | Implement permission check & dispatch to write service |
| `createcreditbureauloanproductmappingcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/CreateCreditBureauLoanProductMappingCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletecreditreportcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/DeleteCreditReportCommandHandler.java` | Implement permission check & dispatch to write service |
| `getcreditreportcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/GetCreditReportCommandHandler.java` | Implement permission check & dispatch to write service |
| `savecreditreportcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/SaveCreditReportCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatecreditbureaucommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/UpdateCreditBureauCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatecreditbureauconfigurationdatacommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/UpdateCreditBureauConfigurationDataCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatecreditbureauloanproductmappingcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/handler/UpdateCreditBureauLoanProductMappingCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/creditbureau/serialization/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `creditbureaucommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/serialization/CreditBureauCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `creditbureauconfigurationcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/serialization/CreditBureauConfigurationCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `creditbureauloanproductcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/serialization/CreditBureauLoanProductCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `creditbureautokencommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/serialization/CreditBureauTokenCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/creditbureau/service/` (20 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `creditbureauconfigurationwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauConfigurationWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureauconfigurationwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauConfigurationWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureauloanproductmappingreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauLoanProductMappingReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureauloanproductmappingreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauLoanProductMappingReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureauloanproductmappingwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauLoanProductMappingWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureauloanproductmappingwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauLoanProductMappingWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureaumasterreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauMasterReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureaureadconfigurationservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauReadConfigurationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureaureadconfigurationserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauReadConfigurationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureaureadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditbureaureadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditBureauReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditreportreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditReportReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditreportwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditReportWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `creditreportwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/CreditReportWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalcreditbureauintegrationwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/ExternalCreditBureauIntegrationWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalcreditbureauintegrationwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/ExternalCreditBureauIntegrationWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `organisationcreditbureaureadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/OrganisationCreditBureauReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `organisationcreditbureaureadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/OrganisationCreditBureauReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `organisationcreditbureauwriteplatflormservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/OrganisationCreditBureauWritePlatflormService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `organisationcreditbureauwriteplatflormserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/creditbureau/service/OrganisationCreditBureauWritePlatflormServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/documentmanagement/adapter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `entityimageidadapter.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/infrastructure/documentmanagement/adapter/EntityImageIdAdapter.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/documentmanagement/api/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentapiconstants.go` | stub | API Resource | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/api/DocumentApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `documentapiresource.go` | stub | API Resource | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/api/DocumentApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fileuploadvalidator.go` | stub | API Resource | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/api/FileUploadValidator.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `imageapiconstants.go` | stub | API Resource | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/api/ImageApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `imagesapiresource.go` | stub | API Resource | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/api/ImagesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/documentmanagement/command/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentcreatecommand.go` | stub | Command | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/command/DocumentCreateCommand.java` | Define Go command struct & JSON parsing |
| `documentdeletecommand.go` | stub | Command | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/command/DocumentDeleteCommand.java` | Define Go command struct & JSON parsing |
| `documentupdatecommand.go` | stub | Command | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/command/DocumentUpdateCommand.java` | Define Go command struct & JSON parsing |
| `imagecreatecommand.go` | stub | Command | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/command/ImageCreateCommand.java` | Define Go command struct & JSON parsing |
| `imagedeletecommand.go` | stub | Command | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/command/ImageDeleteCommand.java` | Define Go command struct & JSON parsing |

### `internal/infrastructure/documentmanagement/data/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentcontent.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/DocumentContent.java` | Port response/template struct with `encoding/json` tags |
| `documentcreaterequest.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/DocumentCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `documentcreateresponse.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/DocumentCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `documentdata.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/DocumentData.java` | Port response/template struct with `encoding/json` tags |
| `documentdeleterequest.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/DocumentDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `documentdeleteresponse.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/DocumentDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `documentupdaterequest.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/DocumentUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `documentupdateresponse.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/DocumentUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `imagecreaterequest.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/ImageCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `imagecreateresponse.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/ImageCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `imagedeleterequest.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/ImageDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `imagedeleteresponse.go` | stub | Data DTO | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/data/ImageDeleteResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/documentmanagement/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `document.go` | stub | Domain / Repo | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/domain/Document.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `documentrepository.go` | stub | Domain / Repo | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/domain/DocumentRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `image.go` | stub | Domain / Repo | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/domain/Image.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `imagerepository.go` | stub | Domain / Repo | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/domain/ImageRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/documentmanagement/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentinvalidrequestexception.go` | stub | Exception / Error | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/exception/DocumentInvalidRequestException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `documentnotfoundexception.go` | stub | Exception / Error | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/exception/DocumentNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/documentmanagement/handler/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentcreatecommandhandler.go` | stub | Command Handler | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/handler/DocumentCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `documentdeletecommandhandler.go` | stub | Command Handler | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/handler/DocumentDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `documentupdatecommandhandler.go` | stub | Command Handler | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/handler/DocumentUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `imagecreatecommandhandler.go` | stub | Command Handler | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/handler/ImageCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `imagedeletecommandhandler.go` | stub | Command Handler | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/handler/ImageDeleteCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/documentmanagement/mapping/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentmapper.go` | stub | Mapper | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/mapping/DocumentMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/infrastructure/documentmanagement/service/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentreadplatformservice.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/service/DocumentReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `documentreadplatformserviceimpl.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/service/DocumentReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `documentwriteplatformservice.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/service/DocumentWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `documentwriteplatformserviceimpl.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/service/DocumentWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `imagereadplatformservice.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/service/ImageReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `imagereadplatformserviceimpl.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/service/ImageReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `imagewriteplatformservice.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/service/ImageWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `imagewriteplatformserviceimpl.go` | stub | Service | `fineract-document/src/main/java/org/apache/fineract/infrastructure/documentmanagement/service/ImageWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/event/business/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businesseventlistener.go` | stub | Event | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/BusinessEventListener.java` | Port event payload & transactional outbox emitter |

### `internal/infrastructure/event/business/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/AbstractBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `bulkbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/BulkBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `businessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/BusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `dependentexternalevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/DependentExternalEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `noexternalevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/NoExternalEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/client/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientactivatebusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientActivateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientclosebusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientCloseBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientcreatebusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientreactivatebusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientReactivateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientrejectbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientRejectBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientundorejectionbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientUndoRejectionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientundowithdrawalbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientUndoWithdrawalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientwithdrawbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/client/ClientWithdrawBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/datatable/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `datatableentrybusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/datatable/DatatableEntryBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `datatableentrycreatedbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/datatable/DatatableEntryCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `datatableentrydeletedbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/datatable/DatatableEntryDeletedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `datatableentrydetails.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/datatable/DatatableEntryDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `datatableentryupdatedbusinessevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/domain/datatable/DatatableEntryUpdatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/deposit/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fixeddepositaccountbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/deposit/FixedDepositAccountBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fixeddepositaccountcreatebusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/deposit/FixedDepositAccountCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recurringdepositaccountbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/deposit/RecurringDepositAccountBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recurringdepositaccountcreatebusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/deposit/RecurringDepositAccountCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/document/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentbusinessevent.go` | stub | Domain / Repo | `fineract-document/src/main/java/org/apache/fineract/infrastructure/event/business/domain/document/DocumentBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `documentcreatedbusinessevent.go` | stub | Domain / Repo | `fineract-document/src/main/java/org/apache/fineract/infrastructure/event/business/domain/document/DocumentCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `documentdeletedbusinessevent.go` | stub | Domain / Repo | `fineract-document/src/main/java/org/apache/fineract/infrastructure/event/business/domain/document/DocumentDeletedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/group/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `centerscreatebusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/group/CentersCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `groupsbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/group/GroupsBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `groupscreatebusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/group/GroupsCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/journalentry/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `journalentrybusinessevent.go` | stub | Domain / Repo | `fineract-accounting/src/main/java/org/apache/fineract/infrastructure/event/business/domain/journalentry/JournalEntryBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanjournalentrycreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/journalentry/LoanJournalEntryCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/` (35 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanaccepttransferbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanAcceptTransferBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanaccountcustomsnapshotbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanAccountCustomSnapshotBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanaccountdelinquencypausechangedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanAccountDelinquencyPauseChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanaccountsnapshotbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanAccountSnapshotBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanadjusttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanAdjustTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanapplicationmodifiedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanApplicationModifiedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanapplyoverduechargebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanApplyOverdueChargeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanapprovedamountchangedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanApprovedAmountChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanapprovedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanApprovedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbalancechangedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanBalanceChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargebacktransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanChargebackTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancloseasreschedulebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanCloseAsRescheduleBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanclosebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanCloseBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandelinquencyrangechangebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanDelinquencyRangeChangeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandisbursalbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanDisbursalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loaninitiatetransferbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanInitiateTransferBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loaninterestrecalculationbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanInterestRecalculationBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanreassignofficerbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanReassignOfficerBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrejectedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanRejectedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrejecttransferbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanRejectTransferBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanremoveofficerbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanRemoveOfficerBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrescheduleddueadjustschedulebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanRescheduledDueAdjustScheduleBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrescheduledduecalendarchangebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanRescheduledDueCalendarChangeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrescheduleddueholidaybusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanRescheduledDueHolidayBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanschedulevariationsaddedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanScheduleVariationsAddedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanschedulevariationsdeletedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanScheduleVariationsDeletedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanstatuschangedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanStatusChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundoapprovalbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanUndoApprovalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundodisbursalbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanUndoDisbursalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundolastdisbursalbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanUndoLastDisbursalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanupdatedisbursementdatabusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanUpdateDisbursementDataBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanwithdrawnbyapplicantbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanWithdrawnByApplicantBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanwithdrawtransferbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/LoanWithdrawTransferBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/charge/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanaddchargebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/charge/LoanAddChargeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/charge/LoanChargeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandeletechargebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/charge/LoanDeleteChargeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanupdatechargebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/charge/LoanUpdateChargeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanwaivechargebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/charge/LoanWaiveChargeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanwaivechargeundobusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/charge/LoanWaiveChargeUndoBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/product/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproductbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/product/LoanProductBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductcreatebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/product/LoanProductCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/reaging/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreagebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/reaging/LoanReAgeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundoreagebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/reaging/LoanUndoReAgeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/reamortization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreamortizebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/reamortization/LoanReAmortizeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundoreamortizebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/reamortization/LoanUndoReAmortizeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/repayment/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanrepaymentbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/repayment/LoanRepaymentBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentduebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/repayment/LoanRepaymentDueBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentoverduebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/repayment/LoanRepaymentOverdueBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/transaction/` (59 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanaccrualadjustmenttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanAccrualAdjustmentTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanaccrualtransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanAccrualTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeeadjustmenttransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanBuyDownFeeAdjustmentTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeeamortizationadjustmenttransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanBuyDownFeeAmortizationAdjustmentTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeeamortizationtransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanBuyDownFeeAmortizationTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeetransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanBuyDownFeeTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincomeadjustmenttransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanCapitalizedIncomeAdjustmentTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincomeamortizationadjustmenttransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanCapitalizedIncomeAmortizationAdjustmentTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincomeamortizationtransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanCapitalizedIncomeAmortizationTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincometransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanCapitalizedIncomeTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargeadjustmentpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanChargeAdjustmentPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargeadjustmentprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanChargeAdjustmentPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargeoffpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanChargeOffPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargeoffprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanChargeOffPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargepaymentpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanChargePaymentPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargepaymentprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanChargePaymentPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargerefundbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanChargeRefundBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancreditbalancerefundpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanCreditBalanceRefundPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancreditbalancerefundprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanCreditBalanceRefundPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandeferredchargeamortizationadjustmenttransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanDeferredChargeAmortizationAdjustmentTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandeferredchargeamortizationtransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanDeferredChargeAmortizationTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandeferredchargetransactioncreatedbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanDeferredChargeTransactionCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandisbursaltransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanDisbursalTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanforeclosurepostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanForeClosurePostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanforeclosureprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanForeClosurePreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrefundpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanRefundPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrefundprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanRefundPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionaccrualactivitypostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionAccrualActivityPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionaccrualactivityprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionAccrualActivityPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactioncontractterminationpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionContractTerminationPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactiondownpaymentpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionDownPaymentPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactiondownpaymentprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionDownPaymentPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionfeerefundpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionFeeRefundPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionfeerefundprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionFeeRefundPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionflagsdata.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionFlagsData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactiongoodwillcreditpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionGoodwillCreditPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactiongoodwillcreditprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionGoodwillCreditPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactioninterestpaymentwaiverpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionInterestPaymentWaiverPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactioninterestpaymentwaiverprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionInterestPaymentWaiverPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactioninterestrefundpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionInterestRefundPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactioninterestrefundprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionInterestRefundPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionloanwithdrawalpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionLoanWithdrawalPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionmakerepaymentpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionMakeRepaymentPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionmakerepaymentprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionMakeRepaymentPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionmerchantissuedrefundpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionMerchantIssuedRefundPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionmerchantissuedrefundprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionMerchantIssuedRefundPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionpayoutrefundpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionPayoutRefundPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionpayoutrefundprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionPayoutRefundPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionrecoverypaymentpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionRecoveryPaymentPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionrecoverypaymentprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionRecoveryPaymentPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactiontypeexternalevents.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanTransactionTypeExternalEvents.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundochargeoffbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanUndoChargeOffBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundocontractterminationbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanUndoContractTerminationBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundoloanwithdrawalbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanUndoLoanWithdrawalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundowrittenoffbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanUndoWrittenOffBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanwaiveinterestbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanWaiveInterestBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanwrittenoffpostbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanWrittenOffPostBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanwrittenoffprebusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/LoanWrittenOffPreBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/transaction/reaging/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreagetransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/reaging/LoanReAgeTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundoreagetransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/reaging/LoanUndoReAgeTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/loan/transaction/reamortization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreamortizetransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/reamortization/LoanReAmortizeTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanundoreamortizetransactionbusinessevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/loan/transaction/reamortization/LoanUndoReAmortizeTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/savings/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `savingsaccountbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/SavingsAccountBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsactivatebusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/SavingsActivateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsapprovebusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/SavingsApproveBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsclosebusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/SavingsCloseBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingscreatebusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/SavingsCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingspostinterestbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/SavingsPostInterestBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsrejectbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/SavingsRejectBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/savings/transaction/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `savingsaccountforcewithdrawalbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/transaction/SavingsAccountForceWithdrawalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/transaction/SavingsAccountTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsdepositbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/transaction/SavingsDepositBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingswithdrawalbusinessevent.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/business/domain/savings/transaction/SavingsWithdrawalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/share/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareaccountapprovebusinessevent.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/infrastructure/event/business/domain/share/ShareAccountApproveBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountbusinessevent.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/infrastructure/event/business/domain/share/ShareAccountBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountcreatebusinessevent.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/infrastructure/event/business/domain/share/ShareAccountCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareproductdividentscreatebusinessevent.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/infrastructure/event/business/domain/share/ShareProductDividentsCreateBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/workingcapitalloan/charge/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanaddchargebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/charge/WorkingCapitalLoanAddChargeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/workingcapitalloan/journalentry/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanjournalentrybusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/journalentry/WorkingCapitalLoanJournalEntryBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanjournalentrycreatedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/journalentry/WorkingCapitalLoanJournalEntryCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/workingcapitalloan/loan/` (34 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanapplicationmodifiedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanApplicationModifiedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanapprovedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanApprovedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbalancechangedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBalanceChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachchangebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachChangeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachdisablebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachDisableBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachenablebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachEnableBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachpastduechangebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachPastDueChangeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachpausebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachPauseBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachreschedulebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachRescheduleBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachresetbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachResetBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachresumebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachResumeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachschedulechangedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachScheduleChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachundoresetbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBreachUndoResetBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargeoffbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanChargeOffBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloancreatedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanCreatedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencydisablebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyDisableBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyenablebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyEnableBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencypausebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyPauseBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyrangechangebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyRangeChangeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyreschedulebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyRescheduleBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyresetbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyResetBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyresumebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyResumeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyschedulechangedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyScheduleChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyundoresetbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDelinquencyUndoResetBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandisbursalbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanDisbursalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanfraudchangedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanFraudChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloannearbreachchangebusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanNearBreachChangeBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanperiodpaymentratechangedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanPeriodPaymentRateChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanrejectedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanRejectedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanstatuschangedbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanStatusChangedBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanundoapprovalbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanUndoApprovalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanundochargeoffbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanUndoChargeOffBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanundodisbursalbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/loan/WorkingCapitalLoanUndoDisbursalBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/domain/workingcapitalloan/transaction/` (22 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanaccrualadjustmenttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanAccrualAdjustmentTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanaccrualtransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanAccrualTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanadjusttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanAdjustTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargeadjustmenttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanChargeAdjustmentTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargebacktransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanChargebackTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargeofftransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanChargeOffTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargewaivertransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanChargeWaiverTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloancreditbalancerefundtransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanCreditBalanceRefundTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandisbursaltransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanDisbursalTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandiscountfeeadjustmenttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanDiscountFeeAdjustmentTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandiscountfeeamortizationadjustmenttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanDiscountFeeAmortizationAdjustmentTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandiscountfeeamortizationtransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanDiscountFeeAmortizationTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandiscountfeetransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanDiscountFeeTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloangoodwillcredittransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanGoodwillCreditTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanpayoutrefundtransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanPayoutRefundTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanrecoverypaymenttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanRecoveryPaymentTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanrepaymenttransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanRepaymentTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactiontypeexternalevents.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanTransactionTypeExternalEvents.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanundodisbursaltransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanUndoDisbursalTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanundowriteofftransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanUndoWriteOffTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanwriteofftransactionbusinessevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/business/domain/workingcapitalloan/transaction/WorkingCapitalLoanWriteOffTransactionBusinessEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/business/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `businesseventnotifierservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/service/BusinessEventNotifierService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `businesseventnotifierserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/service/BusinessEventNotifierServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalbusinesseventconfigurationservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/service/ExternalBusinessEventConfigurationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externalbusinesseventconfigurationserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/service/ExternalBusinessEventConfigurationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `transactionhelper.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/business/service/TransactionHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/event/external/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externaleventconfigurationapiresource.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/api/ExternalEventConfigurationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `internalexternaleventsapiresource.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/api/InternalExternalEventsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/event/external/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externalconfigurationsupdatecommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/command/ExternalConfigurationsUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/infrastructure/event/external/config/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `enableexternaleventqueuecondition.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/config/EnableExternalEventQueueCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `enableexternaleventtopiccondition.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/config/EnableExternalEventTopicCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `eventtaskexecutorconfig.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/config/EventTaskExecutorConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `externalbusinesseventconfiguration.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/config/ExternalBusinessEventConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `externaleventjmsconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/config/ExternalEventJMSConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `externaleventkafkaconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/config/ExternalEventKafkaConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `externaleventskafkatopicautocreatecondition.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/config/ExternalEventsKafkaTopicAutoCreateCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `kafkaexternaleventtopicconfig.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/config/KafkaExternalEventTopicConfig.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `taskexecutorconstant.go` | stub | Wiring / DI | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/config/TaskExecutorConstant.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/infrastructure/event/external/data/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externaleventconfigurationitemresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/data/ExternalEventConfigurationItemResponse.java` | Port response/template struct with `encoding/json` tags |
| `externaleventconfigurationresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/data/ExternalEventConfigurationResponse.java` | Port response/template struct with `encoding/json` tags |
| `externaleventconfigurationupdaterequest.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/data/ExternalEventConfigurationUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `externaleventconfigurationupdateresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/data/ExternalEventConfigurationUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `externaleventresponse.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/data/ExternalEventResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/event/external/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `acknowledgementtimeoutexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/exception/AcknowledgementTimeoutException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `externaleventconfigurationnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/exception/ExternalEventConfigurationNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `externaleventmarkassentexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/exception/ExternalEventMarkAsSentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/event/external/handler/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externaleventconfigurationupdatehandler.go` | stub | Command Handler | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/handler/ExternalEventConfigurationUpdateHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/event/external/jobs/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `purgeexternaleventsconfig.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/jobs/PurgeExternalEventsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `purgeexternaleventstasklet.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/jobs/PurgeExternalEventsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `sendasynchronouseventsconfig.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/jobs/SendAsynchronousEventsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `sendasynchronouseventstasklet.go` | stub | Job / COB | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/jobs/SendAsynchronousEventsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/infrastructure/event/external/producer/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externaleventproducer.go` | stub | Event | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/producer/ExternalEventProducer.java` | Port event payload & transactional outbox emitter |
| `noopexternaleventenabled.go` | stub | Event | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/producer/NoopExternalEventEnabled.java` | Port event payload & transactional outbox emitter |
| `noopexternaleventproducer.go` | stub | Event | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/producer/NoopExternalEventProducer.java` | Port event payload & transactional outbox emitter |

### `internal/infrastructure/event/external/producer/jms/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `jmsmultiexternaleventproducer.go` | stub | Event | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/producer/jms/JMSMultiExternalEventProducer.java` | Port event payload & transactional outbox emitter |

### `internal/infrastructure/event/external/producer/kafka/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `kafkaexternaleventproducer.go` | stub | Event | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/producer/kafka/KafkaExternalEventProducer.java` | Port event payload & transactional outbox emitter |

### `internal/infrastructure/event/external/repository/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `customexternaleventconfigurationrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/CustomExternalEventConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `customexternaleventconfigurationrepositoryimpl.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/CustomExternalEventConfigurationRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `customexternaleventrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/CustomExternalEventRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `customexternaleventrepositoryimpl.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/CustomExternalEventRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externaleventconfigurationrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/ExternalEventConfigurationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externaleventrepository.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/ExternalEventRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/external/repository/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externalevent.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/domain/ExternalEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externaleventconfiguration.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/domain/ExternalEventConfiguration.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externaleventstatus.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/domain/ExternalEventStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `externaleventview.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/repository/domain/ExternalEventView.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/external/service/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externaleventconfigurationreadplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/ExternalEventConfigurationReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventconfigurationreadplatformserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/ExternalEventConfigurationReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventconfigurationvalidationservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/ExternalEventConfigurationValidationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventconfigurationwriteplatformservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/ExternalEventConfigurationWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventconfigurationwriteplatformserviceimpl.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/ExternalEventConfigurationWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventsconfigurationmapper.go` | stub | Mapper | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/ExternalEventsConfigurationMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `externaleventservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/ExternalEventService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `internalexternaleventservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/InternalExternalEventService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/event/external/service/idempotency/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `defaultexternaleventidempotencykeygenerator.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/idempotency/DefaultExternalEventIdempotencyKeyGenerator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventidempotencykeygenerator.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/idempotency/ExternalEventIdempotencyKeyGenerator.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/event/external/service/message/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bulkmessageitemfactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/BulkMessageItemFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `messagefactory.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/MessageFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/event/external/service/message/domain/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bulkmessagedata.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/BulkMessageData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messagebusinessdate.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageBusinessDate.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messagecategory.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageCategory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messagecreatedat.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageCreatedAt.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messagedata.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messagedataschema.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageDataSchema.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messageid.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageId.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messageidempotencykey.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageIdempotencyKey.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messagesource.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageSource.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `messagetype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/message/domain/MessageType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/event/external/service/serialization/mapper/client/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientdatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/client/ClientDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/document/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentdatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/document/DocumentDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/fixeddeposit/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fixeddepositaccountdatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/fixeddeposit/FixedDepositAccountDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/generic/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commandprocessingresultmapper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/generic/CommandProcessingResultMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `currencydatamapper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/generic/CurrencyDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/loan/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanaccountdatamapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/LoanAccountDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanaccountsstayedlockeddatamapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/LoanAccountsStayedLockedDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanchargedatamapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/LoanChargeDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loandelinquencypauseperiodmapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/LoanDelinquencyPausePeriodMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loandelinquencyrangedatamapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/LoanDelinquencyRangeDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanproductdatamapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/LoanProductDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanrepaymentpastduedatamapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/LoanRepaymentPastDueDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loantransactiondatamapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/LoanTransactionDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `unpaidchargedatamapper.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/loan/UnpaidChargeDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/recurringdeposit/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `recurringdepositaccountdatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/recurringdeposit/RecurringDepositAccountDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/savings/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `savingsaccountdatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/savings/SavingsAccountDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccountsstayedlockeddatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/savings/SavingsAccountsStayedLockedDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccounttransactiondatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/savings/SavingsAccountTransactionDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/share/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareaccountdatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/share/ShareAccountDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `shareproductdatamapper.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/share/ShareProductDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/support/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `avrodatetimemapper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/support/AvroDateTimeMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `avromapperconfig.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/support/AvroMapperConfig.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `avromonthdaymapper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/support/AvroMonthDayMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `externalidmapper.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/support/ExternalIdMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/mapper/workingcapitalloan/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanaccountsstayedlockeddatamapper.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/workingcapitalloan/WorkingCapitalLoanAccountsStayedLockedDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanjournalentrydatamapper.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/workingcapitalloan/WorkingCapitalLoanJournalEntryDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloantransactiondatamapper.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/mapper/workingcapitalloan/WorkingCapitalLoanTransactionDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractbusinesseventwithcustomdataserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/AbstractBusinessEventWithCustomDataSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `businesseventserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/BusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `businesseventserializerfactory.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/BusinessEventSerializerFactory.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `externaleventcustomdataserializer.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/ExternalEventCustomDataSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/client/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/client/ClientBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/document/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `documentbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/document/DocumentBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/fixeddeposit/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fixeddepositaccountbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/fixeddeposit/FixedDepositAccountBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/group/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `groupsbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/group/GroupsBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/loan/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanaccountsstayedlockedbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanAccountsStayedLockedBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanadjusttransactionbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanAdjustTransactionBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanchargebusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanChargeBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanchargedeletedbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanChargeDeletedBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanchargeoffbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanChargeOffBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loandelinquencyrangechangebusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanDelinquencyRangeChangeBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loaninstallmentleveldelinquencyeventproducer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanInstallmentLevelDelinquencyEventProducer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanproductbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanProductBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanrepaymentbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanRepaymentBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loantransactionbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/loan/LoanTransactionBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/recurringdeposit/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `recurringdepositaccountbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/recurringdeposit/RecurringDepositAccountBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/savings/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `savingsaccountbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/savings/SavingsAccountBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccountsstayedlockedbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/savings/SavingsAccountsStayedLockedBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccounttransactionbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/savings/SavingsAccountTransactionBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/share/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareaccountbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/share/ShareAccountBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `shareproductdividentscreatebusinesseventserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/share/ShareProductDividentsCreateBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/serialization/serializer/workingcapitalloan/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanaccountsstayedlockedbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/workingcapitalloan/WorkingCapitalLoanAccountsStayedLockedBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanadjusttransactionbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/workingcapitalloan/WorkingCapitalLoanAdjustTransactionBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanjournalentrybusinesseventserializer.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/workingcapitalloan/WorkingCapitalLoanJournalEntryBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloantransactionbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/infrastructure/event/external/service/serialization/serializer/workingcapitalloan/WorkingCapitalLoanTransactionBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/infrastructure/event/external/service/support/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bytebufferconverter.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/support/ByteBufferConverter.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/event/external/service/validation/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `externaleventsourcedata.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/validation/ExternalEventSourceData.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventsourceprovider.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/validation/ExternalEventSourceProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventsourceproviderconfig.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/validation/ExternalEventSourceProviderConfig.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `externaleventsourceservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/validation/ExternalEventSourceService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `simpleexternaleventsourceprovider.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/infrastructure/event/external/service/validation/SimpleExternalEventSourceProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/gcm/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `gcmconstants.go` | stub | Constants | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/GcmConstants.java` | Port exported Go constants & typed enums |

### `internal/infrastructure/gcm/domain/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `message.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/domain/Message.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `multicastresult.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/domain/MulticastResult.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notification.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/domain/Notification.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notificationconfigurationdata.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/domain/NotificationConfigurationData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `result.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/domain/Result.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `sender.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/domain/Sender.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/gcm/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `invalidrequestexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/exception/InvalidRequestException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/gcm/service/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notificationsenderservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/gcm/service/NotificationSenderService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/infrastructure/s3/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `amazons3config.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/s3/AmazonS3Config.java` | Translate Java class logic to idiomatic Go |
| `amazons3configcondition.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/s3/AmazonS3ConfigCondition.java` | Translate Java class logic to idiomatic Go |
| `localstacks3clientcustomizer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/s3/LocalstackS3ClientCustomizer.java` | Translate Java class logic to idiomatic Go |
| `s3clientcustomizer.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/s3/S3ClientCustomizer.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/sms/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/SmsApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/sms/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/api/SmsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/infrastructure/sms/data/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/data/SmsData.java` | Port response/template struct with `encoding/json` tags |
| `smsdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/data/SmsDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `smsmessageapiqueueresourcedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/data/SmsMessageApiQueueResourceData.java` | Port response/template struct with `encoding/json` tags |
| `smsmessageapireportresourcedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/data/SmsMessageApiReportResourceData.java` | Port response/template struct with `encoding/json` tags |
| `smsmessageapiresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/data/SmsMessageApiResponseData.java` | Port response/template struct with `encoding/json` tags |
| `smsmessagedeliveryreportdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/data/SmsMessageDeliveryReportData.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/sms/data/request/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smscreationrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/data/request/SmsCreationRequest.java` | Port response/template struct with `encoding/json` tags |
| `smsupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/data/request/SmsUpdateRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/infrastructure/sms/domain/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsmessage.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/domain/SmsMessage.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `smsmessageassembler.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/domain/SmsMessageAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `smsmessageenumerations.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/domain/SmsMessageEnumerations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `smsmessagerepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/domain/SmsMessageRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `smsmessagestatustype.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/domain/SmsMessageStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/infrastructure/sms/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/exception/SmsNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/sms/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createsmscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/handler/CreateSmsCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletesmscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/handler/DeleteSmsCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatesmscommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/handler/UpdateSmsCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/infrastructure/sms/param/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsrequestparam.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/param/SmsRequestParam.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/sms/scheduler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsmessagescheduledjobservice.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/scheduler/SmsMessageScheduledJobService.java` | Translate Java class logic to idiomatic Go |
| `smsmessagescheduledjobserviceimpl.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/scheduler/SmsMessageScheduledJobServiceImpl.java` | Translate Java class logic to idiomatic Go |

### `internal/infrastructure/sms/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `smsreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/service/SmsReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smsreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/service/SmsReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smswriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/service/SmsWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `smswriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/infrastructure/sms/service/SmsWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/interoperation/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interopapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/interoperation/api/InteropApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `interopwrapperbuilder.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/interoperation/api/InteropWrapperBuilder.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/interoperation/data/` (25 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `extensiondata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/ExtensionData.java` | Port response/template struct with `encoding/json` tags |
| `geocodedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/GeoCodeData.java` | Port response/template struct with `encoding/json` tags |
| `iddocument.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/IdDocument.java` | Port response/template struct with `encoding/json` tags |
| `interopaccountdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/interoperation/data/InteropAccountData.java` | Port response/template struct with `encoding/json` tags |
| `interopidentifieraccountresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropIdentifierAccountResponseData.java` | Port response/template struct with `encoding/json` tags |
| `interopidentifierdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/interoperation/data/InteropIdentifierData.java` | Port response/template struct with `encoding/json` tags |
| `interopidentifierrequestdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropIdentifierRequestData.java` | Port response/template struct with `encoding/json` tags |
| `interopidentifiersresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropIdentifiersResponseData.java` | Port response/template struct with `encoding/json` tags |
| `interopkycdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropKycData.java` | Port response/template struct with `encoding/json` tags |
| `interopkycresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropKycResponseData.java` | Port response/template struct with `encoding/json` tags |
| `interopquoterequestdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropQuoteRequestData.java` | Port response/template struct with `encoding/json` tags |
| `interopquoteresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropQuoteResponseData.java` | Port response/template struct with `encoding/json` tags |
| `interoprefunddata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropRefundData.java` | Port response/template struct with `encoding/json` tags |
| `interoprequestdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropRequestData.java` | Port response/template struct with `encoding/json` tags |
| `interopresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropResponseData.java` | Port response/template struct with `encoding/json` tags |
| `interoptransactiondata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `interoptransactionrequestdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropTransactionRequestData.java` | Port response/template struct with `encoding/json` tags |
| `interoptransactionrequestresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropTransactionRequestResponseData.java` | Port response/template struct with `encoding/json` tags |
| `interoptransactionsdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropTransactionsData.java` | Port response/template struct with `encoding/json` tags |
| `interoptransactiontypedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropTransactionTypeData.java` | Port response/template struct with `encoding/json` tags |
| `interoptransferrequestdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropTransferRequestData.java` | Port response/template struct with `encoding/json` tags |
| `interoptransferresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/InteropTransferResponseData.java` | Port response/template struct with `encoding/json` tags |
| `moneydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/MoneyData.java` | Port response/template struct with `encoding/json` tags |
| `postaladdress.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/PostalAddress.java` | Port response/template struct with `encoding/json` tags |
| `subjectname.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/interoperation/data/SubjectName.java` | Port response/template struct with `encoding/json` tags |

### `internal/interoperation/domain/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interopactionstate.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/interoperation/domain/InteropActionState.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interopamounttype.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/interoperation/domain/InteropAmountType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interopidentifier.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/interoperation/domain/InteropIdentifier.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interopidentifierrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/interoperation/domain/InteropIdentifierRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interopidentifiertype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/interoperation/domain/InteropIdentifierType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interopinitiatortype.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/interoperation/domain/InteropInitiatorType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interoptransactionrole.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/interoperation/domain/InteropTransactionRole.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interoptransactionscenario.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/interoperation/domain/InteropTransactionScenario.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interoptransferactiontype.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/interoperation/domain/InteropTransferActionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/interoperation/exception/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interopaccountnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/interoperation/exception/InteropAccountNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `interopaccounttransactionnotallowedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/interoperation/exception/InteropAccountTransactionNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `interopkycdatanotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/interoperation/exception/InteropKycDataNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `interoptransferalreadycommittedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/interoperation/exception/InteropTransferAlreadyCommittedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `interoptransferalreadyonholdexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/interoperation/exception/InteropTransferAlreadyOnHoldException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `interoptransfermissingexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/interoperation/exception/InteropTransferMissingException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/interoperation/handler/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `commitinteroptransferhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/interoperation/handler/CommitInteropTransferHandler.java` | Implement permission check & dispatch to write service |
| `createinteropidentifierhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/interoperation/handler/CreateInteropIdentifierHandler.java` | Implement permission check & dispatch to write service |
| `createinteropquotehandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/interoperation/handler/CreateInteropQuoteHandler.java` | Implement permission check & dispatch to write service |
| `createinteroprequesthandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/interoperation/handler/CreateInteropRequestHandler.java` | Implement permission check & dispatch to write service |
| `deleteinteropidentifierhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/interoperation/handler/DeleteInteropIdentifierHandler.java` | Implement permission check & dispatch to write service |
| `prepareinteroptransferhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/interoperation/handler/PrepareInteropTransferHandler.java` | Implement permission check & dispatch to write service |
| `releaseinteroptransferhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/interoperation/handler/ReleaseInteropTransferHandler.java` | Implement permission check & dispatch to write service |

### `internal/interoperation/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interopdatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/interoperation/serialization/InteropDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/interoperation/service/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interopservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/interoperation/service/InteropService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interopserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/interoperation/service/InteropServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/interoperation/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interoperationconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/interoperation/starter/InteroperationConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/interoperation/util/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interoputil.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/interoperation/util/InteropUtil.java` | Translate Java class logic to idiomatic Go |

### `internal/notification/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notificationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/notification/api/NotificationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `notificationapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/notification/api/NotificationApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/notification/config/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `messagingconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/notification/config/MessagingConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/notification/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notificationdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/notification/data/NotificationData.java` | Port response/template struct with `encoding/json` tags |
| `notificationmapperdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/notification/data/NotificationMapperData.java` | Port response/template struct with `encoding/json` tags |

### `internal/notification/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notification.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/notification/domain/Notification.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notificationmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/notification/domain/NotificationMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `notificationmapperrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/notification/domain/NotificationMapperRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notificationrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/notification/domain/NotificationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/notification/eventandlistener/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activemqnotificationeventlistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/notification/eventandlistener/ActiveMQNotificationEventListener.java` | Translate Java class logic to idiomatic Go |
| `activemqnotificationeventpublisher.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/notification/eventandlistener/ActiveMQNotificationEventPublisher.java` | Translate Java class logic to idiomatic Go |
| `notificationevent.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/notification/eventandlistener/NotificationEvent.java` | Translate Java class logic to idiomatic Go |
| `notificationeventlistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/notification/eventandlistener/NotificationEventListener.java` | Translate Java class logic to idiomatic Go |
| `notificationeventpublisher.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/notification/eventandlistener/NotificationEventPublisher.java` | Translate Java class logic to idiomatic Go |
| `springnotificationeventlistener.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/notification/eventandlistener/SpringNotificationEventListener.java` | Translate Java class logic to idiomatic Go |
| `springnotificationeventpublisher.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/notification/eventandlistener/SpringNotificationEventPublisher.java` | Translate Java class logic to idiomatic Go |

### `internal/notification/service/` (16 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notificationdomainservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationDomainService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationdomainserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationDomainServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationgeneratorreadrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationGeneratorReadRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notificationgeneratorreadrepositorywrapperimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationGeneratorReadRepositoryWrapperImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notificationgeneratorwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationGeneratorWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationgeneratorwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationGeneratorWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationmapperreadrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationMapperReadRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notificationmapperreadrepositorywrapperimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationMapperReadRepositoryWrapperImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `notificationmapperwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationMapperWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationmapperwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationMapperWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `notificationwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/NotificationWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `usernotificationservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/notification/service/UserNotificationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `usernotificationserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/notification/service/UserNotificationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/notification/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `notificationconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/notification/starter/NotificationConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/store/postgres/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `store.go` | stub | Store / sqlc | — (Go-native) | Implement `pgx/v5` store wrapper and generate `sqlc` queries |

