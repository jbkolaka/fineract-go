# loan

> **Deployable Microservice** · **Wave 3 — Lending Core** · Default port: `:8080 (configurable via `ADDR`)`

Largest bounded context in Fineract: owns loan products, loan origination, standard & progressive loan schedules, working capital loans, loan servicing (disbursal, repayment, undo, waive, write-off, reschedule, charge-off, re-age, re-amortize, buy-down fee, capitalized income, contract termination), delinquency buckets/tags, interest recalculation, guarantors, collateral, loan COB steps, and loan accounting event emission.

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 1620 |
| Implemented Go files | 25 |
| Scaffold Go files (entrypoint placeholder) | 0 |
| Stub Go files (awaiting port) | 1595 |
| SQL files (migrations + sqlc queries) | 4 |
| API resource files (planned) | 44 |
| Job / COB step files | 94 |
| Unique permission codes discovered | 24 |

## Source Fineract Modules Mapped Here

- fineract-loan (858 files + 42 Liquibase changelogs)
- fineract-working-capital-loan (509 files + 99 Liquibase changelogs)
- fineract-progressive-loan (94 files + 5 Liquibase changelogs)
- fineract-progressive-loan-embeddable-schedule-generator (1 file)
- fineract-loan-origination (62 files + 6 Liquibase changelogs)
- fineract-provider / fineract-core (`portfolio/loan*`, `portfolio/products`, `portfolio/delinquency`, `portfolio/repaymentwithpostdatedchecks`, `portfolio/interestratechart`, `cob/loan`)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/cob/abstractaccountitemreader.go/` | 1 |
| `internal/cob/cobbusinessstep.go/` | 1 |
| `internal/cob/cobbusinessstepservice.go/` | 1 |
| `internal/cob/cobbusinessstepserviceimpl.go/` | 1 |
| `internal/cob/cobconstant.go/` | 1 |
| `internal/cob/loan/` | 35 |
| `internal/cob/workingcapitalloan/` | 31 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/loanshandlers.go/` | 1 |
| `internal/httpapi/middleware.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/httpapi/server_test.go/` | 1 |
| `internal/infrastructure/core/` | 4 |
| `internal/portfolio/collateral/` | 22 |
| `internal/portfolio/collateralmanagement/` | 66 |
| `internal/portfolio/collectionsheet/` | 30 |
| `internal/portfolio/delinquency/` | 69 |
| `internal/portfolio/interestpauses/` | 11 |
| `internal/portfolio/interestratechart/` | 75 |
| `internal/portfolio/loanaccount/` | 690 |
| `internal/portfolio/loanorigination/` | 63 |
| `internal/portfolio/loanproduct/` | 126 |
| `internal/portfolio/portfolioproducttype.go/` | 1 |
| `internal/portfolio/products/` | 7 |
| `internal/portfolio/repaymentwithpostdatedchecks/` | 16 |
| `internal/portfolio/transactionentrytype.go/` | 1 |
| `internal/portfolio/workingcapitalloan/` | 271 |
| `internal/portfolio/workingcapitalloanbreach/` | 16 |
| `internal/portfolio/workingcapitalloannearbreach/` | 15 |
| `internal/portfolio/workingcapitalloanproduct/` | 55 |
| `internal/store/postgres/` | 5 |
| `db/queries/` + `internal/store/postgres/migrations/` | 4 `.sql` |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Service | 388 |
| Domain / Repo | 339 |
| Data DTO | 223 |
| Command Handler | 162 |
| Exception / Error | 101 |
| Job / COB | 94 |
| API Resource | 93 |
| Validator / Serialization | 73 |
| Module / Utility | 44 |
| Mapper | 43 |
| Command | 24 |
| Wiring / DI | 20 |
| Constants | 5 |
| Store / sqlc | 5 |
| HTTP API | 3 |
| Config | 1 |
| Entrypoint | 1 |
| HTTP Test | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT verification, validation, errors, money/date helpers).

**External / Cross-service integration:**
- PostgreSQL (`loan` DB). Calls/integrates with `client-organisation` (client/group/office validation), `charges-pricing` (charges, taxes, floating rates, payment types), `accounting` (cash/accrual GL postings), `savings-shares` (linked savings transfers), and `notifications-events` (39 `loan/v1` + 20 `workingcapitalloan/v1` Avro events).

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string. |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification. |
| `ADDR` | no | Listen address (default `:8080`). |
| `TEST_DATABASE_URL` | test | Disposable PostgreSQL database for integration tests. |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Preserve existing working slice (`loanproduct` + `loanaccount` create/approve/reject/withdraw/disburse/undo/repayment, `001_init.sql`, `002_loanaccounts.sql`, integration tests).
- [ ] **2.** Phase A — Standard Loan Products & Policies: loan charges, product mix templates, floating rates/borrower cycle variations, credit/payment allocation rules, accounting mappings (`acc_product_mapping` sync).
- [ ] **3.** Phase B — Standard Loan Servicing Completeness: multi-tranche disbursement, interest recalculation & compounding, waivers, write-offs, undo write-off, recovery repayments, refunds, charge-off, re-age, re-amortize, reschedule requests, postdated checks, guarantors, loan collateral, top-up loans, GLIM/JLG group loans.
- [ ] **4.** Phase C — Delinquency & Arrears: delinquency buckets, ranges, installment/loan delinquency tags, aging, pause delinquency, classifications.
- [ ] **5.** Phase D — Progressive Loan Engine: port `fineract-progressive-loan` + `embeddable-schedule-generator` (`EMICalculationModel`, `ProgressiveLoanInterestScheduleModel`, capitalized income, buy-down fees, contract termination, accrual activity posting).
- [ ] **6.** Phase E — Loan Origination: port `fineract-loan-origination` (origination pipeline, external IDs, validation rules, origination events).
- [ ] **7.** Phase F — Working Capital Loan: port `fineract-working-capital-loan` (509 files + 99 Liquibase changelogs) as a cleanly isolated sub-tree under `internal/portfolio/workingcapitalloan/`.
- [ ] **8.** Phase G — Loan COB Steps & Events: port `internal/cob/loan/*` business steps (coordinated by `batch-cob`) and emit all 39 `loan/v1` + 20 `workingcapitalloan/v1` Avro events via transactional outbox.
- [ ] **9.** Phase H — Comprehensive golden-file schedule tests comparing Go decimal output directly against Apache Fineract Java test outputs (rounding, leap years, holiday shifting, progressive recalculation).

## HTTP API Endpoints

### Currently Implemented Routes

- `GET /healthz`
- `GET /readyz`
- `GET /v1/loanproducts`
- `GET /v1/loanproducts/template`
- `POST /v1/loanproducts`
- `GET /v1/loanproducts/{productId}`
- `PUT /v1/loanproducts/{productId}`
- `GET /v1/loanproducts/external-id/{externalProductId}`
- `PUT /v1/loanproducts/external-id/{externalProductId}`
- `/v1/loans`
- `/v1/loans/{path...}`

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/portfolio/collateral/api/collateralsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/api/CollateralsApiResource.java` | `/v1/loans/{loanId}/collaterals`, `template`, `{collateralId}` |
| `internal/portfolio/collateralmanagement/api/clientcollateralmanagementapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/api/ClientCollateralManagementApiResource.java` | `/v1/clients/{clientId}/collaterals`, `{clientCollateralId}`, `template`, `{collateralId}` |
| `internal/portfolio/collateralmanagement/api/collateralmanagementapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/api/CollateralManagementApiResource.java` | `/v1/collateral-management`, `{collateralId}`, `template` |
| `internal/portfolio/collateralmanagement/api/loancollateralmanagementapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/api/LoanCollateralManagementApiResource.java` | `/v1/loan-collateral-management`, `{id}`, `{collateralId}` |
| `internal/portfolio/collectionsheet/api/collectionsheetapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/api/CollectionSheetApiResource.java` | `/v1/collectionsheet` |
| `internal/portfolio/delinquency/api/delinquencyapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/DelinquencyApiResource.java` | `/v1/delinquency`, `ranges`, `ranges/{delinquencyRangeId}`, `buckets/template`, `buckets`, `buckets/{delinquencyBucketId}` |
| `internal/portfolio/interestpauses/api/loaninterestpauseapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/api/LoanInterestPauseApiResource.java` | `/v1/loans`, `/{loanId}/interest-pauses`, `/external-id/{loanExternalId}/interest-pauses`, `/{loanId}/interest-pauses/{variationId}`, `/external-id/{loanExternalId}/interest-pauses/{variationId}` |
| `internal/portfolio/interestratechart/api/interestratechartsapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/api/InterestRateChartsApiResource.java` | `/v1/interestratecharts`, `template`, `{chartId}` |
| `internal/portfolio/interestratechart/api/interestratechartslabsapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/api/InterestRateChartSlabsApiResource.java` | `/v1/interestratecharts/{chartId}/chartslabs`, `template`, `{chartSlabId}` |
| `internal/portfolio/loanaccount/api/bulkloansapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/BulkLoansApiResource.java` | `/v1/loans/loanreassignment`, `template` |
| `internal/portfolio/loanaccount/api/internalloaninformationapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/InternalLoanInformationApiResource.java` | `/v1/internal/loan`, `{loanId}/audit`, `{loanId}/transaction/{transactionId}/audit`, `status/{statusId}`, `{loanId}/advanced-payment-allocation-rules`, `maxTransactionDateOfActiveLoan` (+1 more) |
| `internal/portfolio/loanaccount/api/loanbuydownfeeapiresource.go` | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanBuyDownFeeApiResource.java` | `/v1/loans`, `/{loanId}/buydown-fees`, `/external-id/{loanExternalId}/buydown-fees`, `{loanId}/buydown-fees/{loanTransactionId}`, `external-id/{loanExternalId}/buydown-fees/{loanTransactionId}`, `{loanId}/buydown-fees/external-id/{loanTransactionExternalId}` (+1 more) |
| `internal/portfolio/loanaccount/api/loancapitalizedincomeapiresource.go` | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanCapitalizedIncomeApiResource.java` | `/v1/loans`, `/{loanId}/deferredincome`, `/external-id/{loanExternalId}/deferredincome`, `/{loanId}/capitalized-incomes`, `/external-id/{loanExternalId}/capitalized-incomes`, `{loanId}/capitalized-incomes/{loanTransactionId}` (+3 more) |
| `internal/portfolio/loanaccount/api/loanchargesapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanChargesApiResource.java` | `/v1/loans`, `{loanId}/charges`, `external-id/{loanExternalId}/charges`, `{loanId}/charges/template`, `external-id/{loanExternalId}/charges/template`, `{loanId}/charges/{loanChargeId}` (+3 more) |
| `internal/portfolio/loanaccount/api/loandisbursementdetailapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanDisbursementDetailApiResource.java` | `/v1/loans/{loanId}/disbursements`, `{disbursementId}`, `editDisbursements` |
| `internal/portfolio/loanaccount/api/loansapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoansApiResource.java` | `/v1/loans`, `{loanId}/template`, `template`, `{loanId}` |
| `internal/portfolio/loanaccount/api/loanscheduleapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanScheduleApiResource.java` | `/v1/loans/{loanId}/schedule` |
| `internal/portfolio/loanaccount/api/loantransactionsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanTransactionsApiResource.java` | `/v1/loans`, `{loanId}/transactions/template`, `external-id/{loanExternalId}/transactions/template`, `{loanId}/transactions/{transactionId}`, `{loanId}/transactions/external-id/{externalTransactionId}`, `external-id/{loanExternalId}/transactions/{transactionId}` (+5 more) |
| `internal/portfolio/loanaccount/api/pointintime/loanspointintimeapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/pointintime/LoansPointInTimeApiResource.java` | `/v1/loans/at-date`, `{loanId}`, `external-id/{loanExternalId}`, `search`, `search/external-id` |
| `internal/portfolio/loanaccount/guarantor/api/guarantorsapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/api/GuarantorsApiResource.java` | `/v1/loans/{loanId}/guarantors`, `template`, `{guarantorId}`, `accounts/template`, `downloadtemplate`, `uploadtemplate` |
| `internal/portfolio/loanaccount/payoffpreview/api/payoffschedulepreviewapiresource.go` | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/api/PayoffSchedulePreviewApiResource.java` | `/v1/payoff-schedule-preview` |
| `internal/portfolio/loanaccount/rescheduleloan/api/rescheduleloansapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/api/RescheduleLoansApiResource.java` | `/v1/rescheduleloans`, `template`, `{scheduleId}` |
| `internal/portfolio/loanaccount/service/internalprogressiveloanapiresource.go` | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/InternalProgressiveLoanApiResource.java` | `v1/internal/loan/progressive`, `{loanId}/model` |
| `internal/portfolio/loanorigination/api/loanoriginatorapiresource.go` | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/api/LoanOriginatorApiResource.java` | `/v1/loan-originators`, `template`, `{originatorId}`, `external-id/{externalId}` |
| `internal/portfolio/loanorigination/api/loanoriginatorsapiresource.go` | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/api/LoanOriginatorsApiResource.java` | `/v1/loans`, `{loanId}/originators`, `external-id/{loanExternalId}/originators`, `{loanId}/originators/{originatorId}`, `{loanId}/originators/external-id/{originatorExternalId}`, `external-id/{loanExternalId}/originators/{originatorId}` (+1 more) |
| `internal/portfolio/loanorigination/api/workingcapitalloanoriginatorsapiresource.go` | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/api/WorkingCapitalLoanOriginatorsApiResource.java` | `/v1/working-capital-loans`, `{loanId}/originators`, `external-id/{loanExternalId}/originators`, `{loanId}/originators/{originatorId}`, `{loanId}/originators/external-id/{originatorExternalId}`, `external-id/{loanExternalId}/originators/{originatorId}` (+1 more) |
| `internal/portfolio/loanproduct/api/loanproductsapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/api/LoanProductsApiResource.java` | `/v1/loanproducts`, `template`, `{productId}`, `external-id/{externalProductId}` |
| `internal/portfolio/loanproduct/api/loanproductsdetailsapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/api/LoanProductsDetailsApiResource.java` | `/v1/loanproducts`, `basic-details` |
| `internal/portfolio/loanproduct/productmix/api/productmixapiresource.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/api/ProductMixApiResource.java` | `/v1/loanproducts/{productId}/productmix` |
| `internal/portfolio/products/api/productsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/products/api/ProductsApiResource.java` | `/v1/products/{type}`, `template`, `{productId}` |
| `internal/portfolio/repaymentwithpostdatedchecks/api/repaymentwithpostdatedchecksapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/api/RepaymentWithPostDatedChecksApiResource.java` | `/v1/loans/{loanId}/postdatedchecks`, `{installmentId}`, `{postDatedCheckId}` |
| `internal/portfolio/workingcapitalloan/api/internalworkingcapitalloanapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/InternalWorkingCapitalLoanApiResource.java` | `v1/internal/working-capital-loans`, `{loanId}/amortization-schedule`, `{loanId}/activate`, `{loanId}/generate-next-delinquency-period` |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloanamortizationscheduleapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanAmortizationScheduleApiResource.java` | `/v1/working-capital-loans`, `{loanId}/amortization-schedule` |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloanapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanApiResource.java` | `/v1/working-capital-loans`, `template`, `{loanId}`, `external-id/{loanExternalId}`, `{loanId}/mark-as-fraud`, `external-id/{loanExternalId}/mark-as-fraud` (+8 more) |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloanbreachactionapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanBreachActionApiResource.java` | `/v1/working-capital-loans`, `{loanId}/breach-actions`, `external-id/{loanExternalId}/breach-actions` |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloanbreachscheduleapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanBreachScheduleApiResource.java` | `/v1/working-capital-loans/{loanId}/breach-schedule` |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloanchargesapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanChargesApiResource.java` | `/v1/working-capital-loans`, `{loanId}/charges/template`, `external-id/{loanExternalId}/charges/template`, `{loanId}/charges`, `external-id/{loanExternalId}/charges`, `{loanId}/charges/{loanChargeId}` (+3 more) |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloandelinquencyactionapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanDelinquencyActionApiResource.java` | `/v1/working-capital-loans`, `{loanId}/delinquency-actions`, `external-id/{loanExternalId}/delinquency-actions` |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloandelinquencyrangescheduleapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanDelinquencyRangeScheduleApiResource.java` | `/v1/working-capital-loans/{loanId}/delinquency-range-schedule` |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloannearbreachactionapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanNearBreachActionApiResource.java` | `/v1/working-capital-loans`, `{loanId}/near-breach-actions`, `external-id/{loanExternalId}/near-breach-actions` |
| `internal/portfolio/workingcapitalloan/api/workingcapitalloantransactionsapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanTransactionsApiResource.java` | `/v1/working-capital-loans`, `{loanId}/transactions`, `external-id/{loanExternalId}/transactions`, `{loanId}/transactions/{transactionId}`, `{loanId}/transactions/external-id/{externalTransactionId}`, `external-id/{loanExternalId}/transactions/{transactionId}` (+6 more) |
| `internal/portfolio/workingcapitalloanbreach/api/workingcapitalbreachapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/api/WorkingCapitalBreachApiResource.java` | `/v1/working-capital/breach`, `template`, `breaches`, `breaches/{breachId}` |
| `internal/portfolio/workingcapitalloannearbreach/api/workingcapitalnearbreachapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/api/WorkingCapitalNearBreachApiResource.java` | `/v1/working-capital/near-breach`, `{breachId}` |
| `internal/portfolio/workingcapitalloanproduct/api/workingcapitalloanproductapiresource.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/api/WorkingCapitalLoanProductApiResource.java` | `/v1/working-capital-loan-products`, `template`, `{productId}`, `external-id/{externalProductId}` |

## Database Tables & Migrations

### Already Migrated Tables

`m_currency`, `m_fund`, `m_product_loan`, `m_loan`, `m_loan_repayment_schedule`, `m_loan_transaction`

### Existing SQL Files

- `db/queries/loanaccounts.sql`
- `db/queries/loanproducts.sql`
- `internal/store/postgres/migrations/001_init.sql`
- `internal/store/postgres/migrations/002_loanaccounts.sql`

### Fineract Liquibase Tables to Review / Port (91 matched)

`m_delinquency_bucket`, `m_delinquency_bucket_mappings`, `m_delinquency_payment_rule`, `m_delinquency_range`, `m_guarantor`, `m_guarantor_funding_details`, `m_guarantor_transaction`, `m_loan`, `m_loan_account_locks`, `m_loan_amortization_allocation_mapping`, `m_loan_approved_amount_history`, `m_loan_arrears_aging`, `m_loan_buy_down_fee_balance`, `m_loan_capitalized_income_balance`, `m_loan_charge`, `m_loan_charge_paid_by`, `m_loan_charge_tax_details`, `m_loan_collateral`, `m_loan_collateral_management`, `m_loan_credit_allocation_rule`, `m_loan_deferred_charge_balance`, `m_loan_delinquency_action`, `m_loan_delinquency_tag_history`, `m_loan_disbursement_detail`, `m_loan_installment_charge`, `m_loan_installment_delinquency_tag_history`, `m_loan_interest_recalculation_additional_details`, `m_loan_officer_assignment_history`, `m_loan_originator`, `m_loan_originator_mapping`, `m_loan_overdue_installment_charge`, `m_loan_paid_in_advance`, `m_loan_payment_allocation_rule`, `m_loan_product`, `m_loan_product_credit_allocation_rule`, `m_loan_product_payment_allocation_rule`, `m_loan_progressive_model`, `m_loan_rate`, `m_loan_reage_parameter`, `m_loan_reamortization_parameter`, `m_loan_recalculation_details`, `m_loan_repayment_schedule`, `m_loan_repayment_schedule_history`, `m_loan_reschedule_request`, `m_loan_reschedule_request_term_variations_mapping`, `m_loan_status_change_history`, `m_loan_term_variations`, `m_loan_topup`, `m_loan_tranche_charges`, `m_loan_tranche_disbursement_charge`, `m_loan_transaction`, `m_loan_transaction_relation`, `m_loan_transaction_repayment_schedule_mapping`, `m_loanproduct_provisioning_entry`, `m_loanproduct_provisioning_mapping`, `m_product_loan`, `m_product_loan_charge`, `m_product_loan_configurable_attributes`, `m_product_loan_floating_rates`, `m_product_loan_guarantee_details`, `m_product_loan_rate`, `m_product_loan_recalculation_details`, `m_product_loan_variable_installment_config`, `m_product_loan_variations_borrower_cycle`, `m_product_mix`, `m_wc_loan`, `m_wc_loan_account_locks`, `m_wc_loan_amortization_model`, `m_wc_loan_balance`, `m_wc_loan_breach_action`, `m_wc_loan_breach_reset_history`, `m_wc_loan_breach_schedule`, `m_wc_loan_charge`, `m_wc_loan_charge_paid_by`, `m_wc_loan_credit_allocation_rule`, `m_wc_loan_delinquency_action`, `m_wc_loan_delinquency_range_schedule`, `m_wc_loan_disbursement_detail`, `m_wc_loan_near_breach_action`, `m_wc_loan_note`, `m_wc_loan_originator_mapping`, `m_wc_loan_payment_allocation_rule`, `m_wc_loan_period_payment_rate_change`, `m_wc_loan_product`, `m_wc_loan_product_configurable_attributes`, `m_wc_loan_product_credit_allocation_rule`, `m_wc_loan_product_payment_allocation_rule`, `m_wc_loan_range_delinquency_tag`, `m_wc_loan_transaction`, `m_wc_loan_transaction_allocation`, `m_wc_loan_transaction_relation`

## Permissions Discovered (24)

`ADJUST_BY_DELTA_COMMAND`, `ADJUST_COMMAND`, `ASSIGNMENT_DATE`, `CHARGE_ADJUSTMENT`, `CHARGE_OFF_COMMAND_VALUE`, `CHARGE_OFF_LOAN_COMMAND`, `CHARGE_OFF_REASONS`, `CREATE_LOAN_ORIGINATOR`, `DELETE_LOAN_ORIGINATOR`, `READ_LOAN`, `READ_LOAN_ORIGINATOR`, `READ_WORKINGCAPITALLOAN`, `REPAYMENT_LOAN_COMMAND`, `REPAYMENT_START_DATE_TYPE`, `UNDO_CHARGE_OFF_COMMAND_VALUE`, `UNDO_CHARGE_OFF_LOAN_COMMAND`, `UNDO_COMMAND`, `UNDO_REAGE`, `UNDO_REAMORTIZE`, `UNDO_WRITE_OFF_LOAN_COMMAND`, `UPDATE_APPROVED_AMOUNT`, `UPDATE_LOAN_ORIGINATOR`, `WAIVE_CHARGES`, `WAIVE_LOAN_CHARGE_COMMAND`

## Background Jobs & COB Business Steps (94)

| Go File | Java Source |
| --- | --- |
| `internal/cob/abstractaccountitemreader.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/AbstractAccountItemReader.java` |
| `internal/cob/cobbusinessstep.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStep.java` |
| `internal/cob/cobbusinessstepservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepService.java` |
| `internal/cob/cobbusinessstepserviceimpl.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepServiceImpl.java` |
| `internal/cob/cobconstant.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBConstant.java` |
| `internal/cob/loan/abstractloanitemwriter.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/AbstractLoanItemWriter.java` |
| `internal/cob/loan/accrualactivitypostingbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/AccrualActivityPostingBusinessStep.java` |
| `internal/cob/loan/addperiodicaccrualentriesbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/AddPeriodicAccrualEntriesBusinessStep.java` |
| `internal/cob/loan/applychargetooverdueloansbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/ApplyChargeToOverdueLoansBusinessStep.java` |
| `internal/cob/loan/applyloanlocktasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/ApplyLoanLockTasklet.java` |
| `internal/cob/loan/buydownfeeamortizationbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/BuyDownFeeAmortizationBusinessStep.java` |
| `internal/cob/loan/capitalizedincomeamortizationbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/CapitalizedIncomeAmortizationBusinessStep.java` |
| `internal/cob/loan/checkdueinstallmentsbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/CheckDueInstallmentsBusinessStep.java` |
| `internal/cob/loan/checkloanrepaymentduebusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/CheckLoanRepaymentDueBusinessStep.java` |
| `internal/cob/loan/checkloanrepaymentoverduebusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/CheckLoanRepaymentOverdueBusinessStep.java` |
| `internal/cob/loan/deferredchargeamortizationbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/DeferredChargeAmortizationBusinessStep.java` |
| `internal/cob/loan/inlinecobloanitemreader.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/InlineCOBLoanItemReader.java` |
| `internal/cob/loan/inlinecobloanitemwriter.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/InlineCOBLoanItemWriter.java` |
| `internal/cob/loan/inlineloancobbuildexecutioncontexttasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/InlineLoanCOBBuildExecutionContextTasklet.java` |
| `internal/cob/loan/loanaccountsstayedlockedbusinessevent.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanAccountsStayedLockedBusinessEvent.java` |
| `internal/cob/loan/loancobbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBBusinessStep.java` |
| `internal/cob/loan/loancobconstant.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBConstant.java` |
| `internal/cob/loan/loancobmanagerconfiguration.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBManagerConfiguration.java` |
| `internal/cob/loan/loancobpartitioner.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBPartitioner.java` |
| `internal/cob/loan/loancobworkerconfiguration.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBWorkerConfiguration.java` |
| `internal/cob/loan/loaninlinecobconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanInlineCOBConfig.java` |
| `internal/cob/loan/loaninterestrecalculationcobbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanInterestRecalculationCOBBusinessStep.java` |
| `internal/cob/loan/loanitemreader.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanItemReader.java` |
| `internal/cob/loan/loanitemwriter.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanItemWriter.java` |
| `internal/cob/loan/loanlockingconfiguration.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanLockingConfiguration.java` |
| `internal/cob/loan/loanlockingserviceimpl.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanLockingServiceImpl.java` |
| `internal/cob/loan/resolveloancobcustomjobparameterstasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/ResolveLoanCOBCustomJobParametersTasklet.java` |
| `internal/cob/loan/retrieveallnonclosedidserviceimpl.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/RetrieveAllNonClosedIdServiceImpl.java` |
| `internal/cob/loan/retrieveloanidconfiguration.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/RetrieveLoanIdConfiguration.java` |
| `internal/cob/loan/setloandelinquencytagsbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/SetLoanDelinquencyTagsBusinessStep.java` |
| `internal/cob/loan/stayedlockedloanstasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/StayedLockedLoansTasklet.java` |
| `internal/cob/loan/unlockprocessedloanstasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/UnlockProcessedLoansTasklet.java` |
| `internal/cob/loan/updateloanarrearsagingbusinessstep.go` | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/UpdateLoanArrearsAgingBusinessStep.java` |
| `internal/cob/loan/workingcapitalinlinecobloanitemreader.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/loan/WorkingCapitalInlineCOBLoanItemReader.java` |
| `internal/cob/loan/workingcapitalloaninlinecobconfig.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/loan/WorkingCapitalLoanInlineCOBConfig.java` |
| `internal/cob/workingcapitalloan/abstractworkingcapitalloancobworkeritemwriter.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/AbstractWorkingCapitalLoanCOBWorkerItemWriter.java` |
| `internal/cob/workingcapitalloan/applyworkingcapitalloanlocktasklet.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/ApplyWorkingCapitalLoanLockTasklet.java` |
| `internal/cob/workingcapitalloan/inlineworkingcapitalloancobworkeritemlistener.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/InlineWorkingCapitalLoanCOBWorkerItemListener.java` |
| `internal/cob/workingcapitalloan/inlineworkingcapitalloancobworkeritemwriter.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/InlineWorkingCapitalLoanCOBWorkerItemWriter.java` |
| `internal/cob/workingcapitalloan/stayedlockedworkingcapitalloanstasklet.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/StayedLockedWorkingCapitalLoansTasklet.java` |
| `internal/cob/workingcapitalloan/unlockprocessedworkingcapitalloanstasklet.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/UnlockProcessedWorkingCapitalLoansTasklet.java` |
| `internal/cob/workingcapitalloan/workingcapitalaccountlockserviceimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalAccountLockServiceImpl.java` |
| `internal/cob/workingcapitalloan/workingcapitalloanaccountsstayedlockedbusinessevent.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanAccountsStayedLockedBusinessEvent.java` |
| `internal/cob/workingcapitalloan/workingcapitalloanaccountsstayedlockeddata.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanAccountsStayedLockedData.java` |
| `internal/cob/workingcapitalloan/workingcapitalloancobconstant.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBConstant.java` |
| `internal/cob/workingcapitalloan/workingcapitalloancobcustomjobparametersresolvertasklet.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBCustomJobParametersResolverTasklet.java` |
| `internal/cob/workingcapitalloan/workingcapitalloancobmanagerconfiguration.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBManagerConfiguration.java` |
| `internal/cob/workingcapitalloan/workingcapitalloancobpartitioner.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBPartitioner.java` |
| `internal/cob/workingcapitalloan/workingcapitalloancobworkerconfiguration.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBWorkerConfiguration.java` |
| `internal/cob/workingcapitalloan/workingcapitalloancobworkeritemlistener.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBWorkerItemListener.java` |
| `internal/cob/workingcapitalloan/workingcapitalloancobworkeritemreader.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBWorkerItemReader.java` |
| `internal/cob/workingcapitalloan/workingcapitalloancobworkeritemwriter.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBWorkerItemWriter.java` |
| `internal/cob/workingcapitalloan/workingcapitalloanlockingconfiguration.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanLockingConfiguration.java` |
| `internal/cob/workingcapitalloan/workingcapitalloanlockingserviceimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanLockingServiceImpl.java` |
| `internal/cob/workingcapitalloan/workingcapitalloanretrieveidconfiguration.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanRetrieveIdConfiguration.java` |
| `internal/cob/workingcapitalloan/workingcapitalloanretrieveidservice.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanRetrieveIdService.java` |
| `internal/cob/workingcapitalloan/workingcapitalloanretrieveidserviceimpl.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanRetrieveIdServiceImpl.java` |
| `internal/cob/workingcapitalloan/businessstep/breachschedulebusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/BreachScheduleBusinessStep.java` |
| `internal/cob/workingcapitalloan/businessstep/chargeaccrualbusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/ChargeAccrualBusinessStep.java` |
| `internal/cob/workingcapitalloan/businessstep/delinquencyrangeschedulebusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/DelinquencyRangeScheduleBusinessStep.java` |
| `internal/cob/workingcapitalloan/businessstep/discountfeeamortizationbusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/DiscountFeeAmortizationBusinessStep.java` |
| `internal/cob/workingcapitalloan/businessstep/dummybusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/DummyBusinessStep.java` |
| `internal/cob/workingcapitalloan/businessstep/missedpaymentacknowledgementbusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/MissedPaymentAcknowledgementBusinessStep.java` |
| `internal/cob/workingcapitalloan/businessstep/nearbreachevaluationbusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/NearBreachEvaluationBusinessStep.java` |
| `internal/cob/workingcapitalloan/businessstep/workingcapitalloancobbusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/WorkingCapitalLoanCOBBusinessStep.java` |
| `internal/cob/workingcapitalloan/businessstep/workingcapitalloandelinquencyclassificationbusinessstep.go` | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/WorkingCapitalLoanDelinquencyClassificationBusinessStep.java` |
| `internal/portfolio/loanaccount/jobs/accrualactivityposting/accrualactivitypostingconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/accrualactivityposting/AccrualActivityPostingConfig.java` |
| `internal/portfolio/loanaccount/jobs/accrualactivityposting/accrualactivitypostingtasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/accrualactivityposting/AccrualActivityPostingTasklet.java` |
| `internal/portfolio/loanaccount/jobs/addaccrualentries/addaccrualentriesconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addaccrualentries/AddAccrualEntriesConfig.java` |
| `internal/portfolio/loanaccount/jobs/addaccrualentries/addaccrualentriestasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addaccrualentries/AddAccrualEntriesTasklet.java` |
| `internal/portfolio/loanaccount/jobs/addperiodicaccrualentries/addperiodicaccrualentriesconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addperiodicaccrualentries/AddPeriodicAccrualEntriesConfig.java` |
| `internal/portfolio/loanaccount/jobs/addperiodicaccrualentries/addperiodicaccrualentriestasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addperiodicaccrualentries/AddPeriodicAccrualEntriesTasklet.java` |
| `internal/portfolio/loanaccount/jobs/addperiodicaccrualentriesforloanswithincomepostedastransactions/addperiodicaccrualentriesforloansconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addperiodicaccrualentriesforloanswithincomepostedastransactions/AddPeriodicAccrualEntriesForLoansConfig.java` |
| `internal/portfolio/loanaccount/jobs/addperiodicaccrualentriesforloanswithincomepostedastransactions/addperiodicaccrualentriesforloanstasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addperiodicaccrualentriesforloanswithincomepostedastransactions/AddPeriodicAccrualEntriesForLoansTasklet.java` |
| `internal/portfolio/loanaccount/jobs/applychargetooverdueloaninstallment/applychargetooverdueloaninstallmentconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/applychargetooverdueloaninstallment/ApplyChargeToOverdueLoanInstallmentConfig.java` |
| `internal/portfolio/loanaccount/jobs/applychargetooverdueloaninstallment/applychargetooverdueloaninstallmenttasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/applychargetooverdueloaninstallment/ApplyChargeToOverdueLoanInstallmentTasklet.java` |
| `internal/portfolio/loanaccount/jobs/applyholidaystoloans/applyholidaystoloansconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/applyholidaystoloans/ApplyHolidaysToLoansConfig.java` |
| `internal/portfolio/loanaccount/jobs/applyholidaystoloans/applyholidaystoloanstasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/applyholidaystoloans/ApplyHolidaysToLoansTasklet.java` |
| `internal/portfolio/loanaccount/jobs/generateloanlossprovisioning/generateloanlossprovisioningconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/generateloanlossprovisioning/GenerateLoanlossProvisioningConfig.java` |
| `internal/portfolio/loanaccount/jobs/generateloanlossprovisioning/generateloanlossprovisioningtasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/generateloanlossprovisioning/GenerateLoanlossProvisioningTasklet.java` |
| `internal/portfolio/loanaccount/jobs/recalculateinterestforloan/recalculateinterestforloanconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/recalculateinterestforloan/RecalculateInterestForLoanConfig.java` |
| `internal/portfolio/loanaccount/jobs/recalculateinterestforloan/recalculateinterestforloantasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/recalculateinterestforloan/RecalculateInterestForLoanTasklet.java` |
| `internal/portfolio/loanaccount/jobs/setloandelinquencytags/setloandelinquencytagsconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/setloandelinquencytags/SetLoanDelinquencyTagsConfig.java` |
| `internal/portfolio/loanaccount/jobs/setloandelinquencytags/setloandelinquencytagstasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/setloandelinquencytags/SetLoanDelinquencyTagsTasklet.java` |
| `internal/portfolio/loanaccount/jobs/transferfeechargeforloans/transferfeechargeforloansconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/transferfeechargeforloans/TransferFeeChargeForLoansConfig.java` |
| `internal/portfolio/loanaccount/jobs/transferfeechargeforloans/transferfeechargeforloanstasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/transferfeechargeforloans/TransferFeeChargeForLoansTasklet.java` |
| `internal/portfolio/loanaccount/jobs/updateloanarrearsageing/loanarrearsageingupdatehandler.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/updateloanarrearsageing/LoanArrearsAgeingUpdateHandler.java` |
| `internal/portfolio/loanaccount/jobs/updateloanarrearsageing/updateloanarrearsageingconfig.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/updateloanarrearsageing/UpdateLoanArrearsAgeingConfig.java` |
| `internal/portfolio/loanaccount/jobs/updateloanarrearsageing/updateloanarrearsageingtasklet.go` | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/updateloanarrearsageing/UpdateLoanArrearsAgeingTasklet.java` |

## Notes & Scope Guidance

All financial math MUST use exact arbitrary-precision decimals (`math/big.Rat` or `shopspring/decimal`) with explicit Fineract `RoundingMode` parity. Never use `float64` for schedules, interest, fees, or balances. The 4 loan-specific exception mappers from `fineract-loan/infrastructure/core/exception*` live under `internal/infrastructure/core/` here to keep `fineract-common` domain-free.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (1620 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `cmd/server/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `main.go` | implemented | Entrypoint | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/cob/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractaccountitemreader.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/AbstractAccountItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstep.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstepservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstepserviceimpl.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobconstant.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBConstant.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/loan/` (35 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractloanitemwriter.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/AbstractLoanItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `accrualactivitypostingbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/AccrualActivityPostingBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `addperiodicaccrualentriesbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/AddPeriodicAccrualEntriesBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `applychargetooverdueloansbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/ApplyChargeToOverdueLoansBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `applyloanlocktasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/ApplyLoanLockTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `buydownfeeamortizationbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/BuyDownFeeAmortizationBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `capitalizedincomeamortizationbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/CapitalizedIncomeAmortizationBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `checkdueinstallmentsbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/CheckDueInstallmentsBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `checkloanrepaymentduebusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/CheckLoanRepaymentDueBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `checkloanrepaymentoverduebusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/CheckLoanRepaymentOverdueBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `deferredchargeamortizationbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/DeferredChargeAmortizationBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinecobloanitemreader.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/InlineCOBLoanItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinecobloanitemwriter.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/InlineCOBLoanItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlineloancobbuildexecutioncontexttasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/InlineLoanCOBBuildExecutionContextTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanaccountsstayedlockedbusinessevent.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanAccountsStayedLockedBusinessEvent.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobconstant.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBConstant.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobmanagerconfiguration.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBManagerConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobpartitioner.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBPartitioner.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loancobworkerconfiguration.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanCOBWorkerConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loaninlinecobconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanInlineCOBConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loaninterestrecalculationcobbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanInterestRecalculationCOBBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanitemreader.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanitemwriter.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanlockingconfiguration.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanLockingConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `loanlockingserviceimpl.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/LoanLockingServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `resolveloancobcustomjobparameterstasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/ResolveLoanCOBCustomJobParametersTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retrieveallnonclosedidserviceimpl.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/RetrieveAllNonClosedIdServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retrieveloanidconfiguration.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/RetrieveLoanIdConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `setloandelinquencytagsbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/SetLoanDelinquencyTagsBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `stayedlockedloanstasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/StayedLockedLoansTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `unlockprocessedloanstasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/UnlockProcessedLoansTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updateloanarrearsagingbusinessstep.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/cob/loan/UpdateLoanArrearsAgingBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalinlinecobloanitemreader.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/loan/WorkingCapitalInlineCOBLoanItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloaninlinecobconfig.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/loan/WorkingCapitalLoanInlineCOBConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/workingcapitalloan/` (22 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractworkingcapitalloancobworkeritemwriter.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/AbstractWorkingCapitalLoanCOBWorkerItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `applyworkingcapitalloanlocktasklet.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/ApplyWorkingCapitalLoanLockTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlineworkingcapitalloancobworkeritemlistener.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/InlineWorkingCapitalLoanCOBWorkerItemListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlineworkingcapitalloancobworkeritemwriter.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/InlineWorkingCapitalLoanCOBWorkerItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `stayedlockedworkingcapitalloanstasklet.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/StayedLockedWorkingCapitalLoansTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `unlockprocessedworkingcapitalloanstasklet.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/UnlockProcessedWorkingCapitalLoansTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalaccountlockserviceimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalAccountLockServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanaccountsstayedlockedbusinessevent.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanAccountsStayedLockedBusinessEvent.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanaccountsstayedlockeddata.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanAccountsStayedLockedData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobconstant.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBConstant.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobcustomjobparametersresolvertasklet.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBCustomJobParametersResolverTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobmanagerconfiguration.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBManagerConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobpartitioner.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBPartitioner.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobworkerconfiguration.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBWorkerConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobworkeritemlistener.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBWorkerItemListener.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobworkeritemreader.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBWorkerItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobworkeritemwriter.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanCOBWorkerItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanlockingconfiguration.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanLockingConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanlockingserviceimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanLockingServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanretrieveidconfiguration.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanRetrieveIdConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanretrieveidservice.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanRetrieveIdService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloanretrieveidserviceimpl.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/WorkingCapitalLoanRetrieveIdServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/workingcapitalloan/businessstep/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `breachschedulebusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/BreachScheduleBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `chargeaccrualbusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/ChargeAccrualBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `delinquencyrangeschedulebusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/DelinquencyRangeScheduleBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `discountfeeamortizationbusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/DiscountFeeAmortizationBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `dummybusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/DummyBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `missedpaymentacknowledgementbusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/MissedPaymentAcknowledgementBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `nearbreachevaluationbusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/NearBreachEvaluationBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloancobbusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/WorkingCapitalLoanCOBBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `workingcapitalloandelinquencyclassificationbusinessstep.go` | stub | Job / COB | `fineract-working-capital-loan/src/main/java/org/apache/fineract/cob/workingcapitalloan/businessstep/WorkingCapitalLoanDelinquencyClassificationBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/config/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `config.go` | implemented | Config | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/httpapi/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanshandlers.go` | implemented | HTTP API | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `middleware.go` | implemented | HTTP API | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `server.go` | implemented | HTTP API | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `server_test.go` | implemented | HTTP Test | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

### `internal/infrastructure/core/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `linkedaccountrequiredexceptionmapper.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/core/exception/LinkedAccountRequiredExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanidshardlockedexceptionmapper.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/core/exception/LoanIdsHardLockedExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `multidisbursementdatarequiredexceptionmapper.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/core/exception/MultiDisbursementDataRequiredExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/infrastructure/core/exceptionmapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanaccountlockcannotbeoverruledexceptionmapper.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/infrastructure/core/exceptionmapper/LoanAccountLockCannotBeOverruledExceptionMapper.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `portfolioproducttype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/PortfolioProductType.java` | Translate Java class logic to idiomatic Go |
| `transactionentrytype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/TransactionEntryType.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/collateral/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateralapiconstants.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/collateral/api/CollateralApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `collateralsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/api/CollateralsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `collateralsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/api/CollateralsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/collateral/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateralcommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/command/CollateralCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/collateral/data/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateraldata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/collateral/data/CollateralData.java` | Port response/template struct with `encoding/json` tags |
| `loansloandidcollateralscollateralidrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/data/LoansLoandIdCollateralsCollateralIdRequest.java` | Port response/template struct with `encoding/json` tags |
| `loansloanidcollateralsrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/data/LoansLoanIdCollateralsRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/collateral/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loancollateral.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/collateral/domain/LoanCollateral.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancollateralrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/domain/LoanCollateralRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/collateral/exception/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateralcannotbecreatedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/exception/CollateralCannotBeCreatedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `collateralcannotbedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/exception/CollateralCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `collateralcannotbeupdatedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/exception/CollateralCannotBeUpdatedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `collateralnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/exception/CollateralNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/collateral/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createcollateralcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/handler/CreateCollateralCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletecollateralcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/handler/DeleteCollateralCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatecollateralcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/handler/UpdateCollateralCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/collateral/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateralcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/serialization/CollateralCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/collateral/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateralreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/service/CollateralReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collateralreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/service/CollateralReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collateralwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/service/CollateralWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collateralwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/service/CollateralWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/collateral/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateralconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateral/starter/CollateralConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/collateralmanagement/api/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientcollateralmanagementapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/api/ClientCollateralManagementApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `collateralmanagementapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/api/CollateralManagementApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `collateralmanagementjsoninputparams.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/collateralmanagement/api/CollateralManagementJsonInputParams.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loancollateralmanagementapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/api/LoanCollateralManagementApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/collateralmanagement/command/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientcollateralcreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/command/ClientCollateralCreateCommand.java` | Define Go command struct & JSON parsing |
| `clientcollateraldeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/command/ClientCollateralDeleteCommand.java` | Define Go command struct & JSON parsing |
| `clientcollateralupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/command/ClientCollateralUpdateCommand.java` | Define Go command struct & JSON parsing |
| `collateralproductcreatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/command/CollateralProductCreateCommand.java` | Define Go command struct & JSON parsing |
| `collateralproductdeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/command/CollateralProductDeleteCommand.java` | Define Go command struct & JSON parsing |
| `collateralproductupdatecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/command/CollateralProductUpdateCommand.java` | Define Go command struct & JSON parsing |
| `loancollateraldeletecommand.go` | stub | Command | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/command/LoanCollateralDeleteCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/collateralmanagement/data/` (19 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientcollateralcreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/ClientCollateralCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `clientcollateralcreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/ClientCollateralCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `clientcollateraldeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/ClientCollateralDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `clientcollateraldeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/ClientCollateralDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `clientcollateralmanagementdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/ClientCollateralManagementData.java` | Port response/template struct with `encoding/json` tags |
| `clientcollateralupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/ClientCollateralUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `clientcollateralupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/ClientCollateralUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `collateralmanagementdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/CollateralManagementData.java` | Port response/template struct with `encoding/json` tags |
| `collateralproductcreaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/CollateralProductCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `collateralproductcreateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/CollateralProductCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `collateralproductdeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/CollateralProductDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `collateralproductdeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/CollateralProductDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `collateralproductupdaterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/CollateralProductUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `collateralproductupdateresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/CollateralProductUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `loancollateraldeleterequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/LoanCollateralDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `loancollateraldeleteresponse.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/LoanCollateralDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `loancollateralresponsedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/LoanCollateralResponseData.java` | Port response/template struct with `encoding/json` tags |
| `loancollateraltemplatedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/LoanCollateralTemplateData.java` | Port response/template struct with `encoding/json` tags |
| `loantransactiondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/collateralmanagement/data/LoanTransactionData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/collateralmanagement/domain/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientcollateralmanagement.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/collateralmanagement/domain/ClientCollateralManagement.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientcollateralmanagementrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/domain/ClientCollateralManagementRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `clientcollateralmanagementrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/domain/ClientCollateralManagementRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `collateralmanagementdomain.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/collateralmanagement/domain/CollateralManagementDomain.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `collateralmanagementdomainrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/domain/CollateralManagementDomainRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `collateralmanagementrepositorywrapper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/domain/CollateralManagementRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/collateralmanagement/exception/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientcollateralcannotbedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/exception/ClientCollateralCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `clientcollateralnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/exception/ClientCollateralNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `collateralcannotbedeletedexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/exception/CollateralCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `collateralnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/exception/CollateralNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loancollateralamountnotsufficientexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/exception/LoanCollateralAmountNotSufficientException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loancollateralmanagementnotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/exception/LoanCollateralManagementNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/collateralmanagement/handler/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientcollateralcreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/handler/ClientCollateralCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `clientcollateraldeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/handler/ClientCollateralDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `clientcollateralupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/handler/ClientCollateralUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `collateralproductcreatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/handler/CollateralProductCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `collateralproductdeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/handler/CollateralProductDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `collateralproductupdatecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/handler/CollateralProductUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `loancollateraldeletecommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/handler/LoanCollateralDeleteCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/collateralmanagement/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateralmanagementcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/serialization/CollateralManagementCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/collateralmanagement/service/` (15 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientcollateralmanagementreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/ClientCollateralManagementReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientcollateralmanagementreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/ClientCollateralManagementReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientcollateralmanagementwriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/ClientCollateralManagementWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientcollateralmanagementwriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/ClientCollateralManagementWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientcollateralreadservice.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/ClientCollateralReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientcollateralreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/ClientCollateralReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collateralmanagementreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/CollateralManagementReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collateralmanagementreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/CollateralManagementReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collateralmanagementwriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/CollateralManagementWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collateralmanagementwriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/CollateralManagementWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancollateralassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/LoanCollateralAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancollateralmanagementreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/LoanCollateralManagementReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancollateralmanagementreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/LoanCollateralManagementReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancollateralmanagementwriteservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/LoanCollateralManagementWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancollateralmanagementwriteserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/service/LoanCollateralManagementWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/collateralmanagement/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collateralmanagementconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collateralmanagement/starter/CollateralManagementConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/collectionsheet/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collectionsheetconstants.go` | stub | Constants | `fineract-core/src/main/java/org/apache/fineract/portfolio/collectionsheet/CollectionSheetConstants.java` | Port exported Go constants & typed enums |

### `internal/portfolio/collectionsheet/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collectionsheetapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/api/CollectionSheetApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `collectionsheetapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/api/CollectionSheetApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/collectionsheet/command/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collectionsheetbulkdisbursalcommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/collectionsheet/command/CollectionSheetBulkDisbursalCommand.java` | Define Go command struct & JSON parsing |
| `collectionsheetbulkrepaymentcommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/collectionsheet/command/CollectionSheetBulkRepaymentCommand.java` | Define Go command struct & JSON parsing |
| `singledisbursalcommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/collectionsheet/command/SingleDisbursalCommand.java` | Define Go command struct & JSON parsing |
| `singlerepaymentcommand.go` | stub | Command | `fineract-core/src/main/java/org/apache/fineract/portfolio/collectionsheet/command/SingleRepaymentCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/collectionsheet/data/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collectionsheetrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/CollectionSheetRequest.java` | Port response/template struct with `encoding/json` tags |
| `collectionsheettransactiondatavalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/CollectionSheetTransactionDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `disbursementtransactionsrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/DisbursementTransactionsRequest.java` | Port response/template struct with `encoding/json` tags |
| `individualclientdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/IndividualClientData.java` | Port response/template struct with `encoding/json` tags |
| `individualcollectionsheetdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/IndividualCollectionSheetData.java` | Port response/template struct with `encoding/json` tags |
| `individualcollectionsheetloanflatdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/IndividualCollectionSheetLoanFlatData.java` | Port response/template struct with `encoding/json` tags |
| `jlgclientdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/JLGClientData.java` | Port response/template struct with `encoding/json` tags |
| `jlgcollectionsheetdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/JLGCollectionSheetData.java` | Port response/template struct with `encoding/json` tags |
| `jlgcollectionsheetflatdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/JLGCollectionSheetFlatData.java` | Port response/template struct with `encoding/json` tags |
| `jlggroupdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/JLGGroupData.java` | Port response/template struct with `encoding/json` tags |
| `loanduedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/LoanDueData.java` | Port response/template struct with `encoding/json` tags |
| `repaymenttransactionrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/RepaymentTransactionRequest.java` | Port response/template struct with `encoding/json` tags |
| `savingduetransactionrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/SavingDueTransactionRequest.java` | Port response/template struct with `encoding/json` tags |
| `savingsduedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/data/SavingsDueData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/collectionsheet/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `saveindividualcollectionsheetcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/handler/SaveIndividualCollectionSheetCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatecollectionsheetcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/handler/UpdateCollectionSheetCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/collectionsheet/serialization/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collectionsheetbulkdisbursalcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/serialization/CollectionSheetBulkDisbursalCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `collectionsheetbulkrepaymentcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/serialization/CollectionSheetBulkRepaymentCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `collectionsheetgeneratecommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/serialization/CollectionSheetGenerateCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/collectionsheet/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `collectionsheetreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/service/CollectionSheetReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collectionsheetreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/service/CollectionSheetReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collectionsheetwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/service/CollectionSheetWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `collectionsheetwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/collectionsheet/service/CollectionSheetWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/delinquency/api/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencyapiconstants.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/DelinquencyApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `delinquencyapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/DelinquencyApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `delinquencyapiresourceswagger.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/DelinquencyApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `delinquencybucketrequest.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/DelinquencyBucketRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `delinquencyrangerequest.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/DelinquencyRangeRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/delinquency/api/data/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencybucketresponse.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/data/DelinquencyBucketResponse.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `delinquencybuckettemplateresponse.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/data/DelinquencyBucketTemplateResponse.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `delinquencyminimumpaymentperiodandruleresponse.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/data/DelinquencyMinimumPaymentPeriodAndRuleResponse.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `delinquencyrangeresponse.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/api/data/DelinquencyRangeResponse.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/delinquency/data/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencybucketdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/data/DelinquencyBucketData.java` | Port response/template struct with `encoding/json` tags |
| `delinquencyminimumpaymentperiodandruledata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/data/DelinquencyMinimumPaymentPeriodAndRuleData.java` | Port response/template struct with `encoding/json` tags |
| `delinquencyrangedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/data/DelinquencyRangeData.java` | Port response/template struct with `encoding/json` tags |
| `loandelinquencytaghistorydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/data/LoanDelinquencyTagHistoryData.java` | Port response/template struct with `encoding/json` tags |
| `loaninstallmentdelinquencytagdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/data/LoanInstallmentDelinquencyTagData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/delinquency/domain/` (18 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencyaction.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyAction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencybucket.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyBucket.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencybucketmappings.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyBucketMappings.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencybucketmappingsrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyBucketMappingsRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencybucketrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyBucketRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencybuckettype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyBucketType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencyfrequencytype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyFrequencyType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencyminimumpaymentperiodandrule.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyMinimumPaymentPeriodAndRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencyminimumpaymentperiodandrulerepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyMinimumPaymentPeriodAndRuleRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencyminimumpaymenttype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyMinimumPaymentType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencyrange.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyRange.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `delinquencyrangerepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/DelinquencyRangeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandelinquencyaction.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/LoanDelinquencyAction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandelinquencyactionrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/LoanDelinquencyActionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandelinquencytaghistory.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/LoanDelinquencyTagHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandelinquencytaghistoryrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/LoanDelinquencyTagHistoryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loaninstallmentdelinquencytag.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/LoanInstallmentDelinquencyTag.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loaninstallmentdelinquencytagrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/domain/LoanInstallmentDelinquencyTagRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/delinquency/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencybucketagesoverlapedexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/exception/DelinquencyBucketAgesOverlapedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `delinquencybucketnotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/exception/DelinquencyBucketNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `delinquencyrangeinvalidagesexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/exception/DelinquencyRangeInvalidAgesException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/delinquency/handler/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createdelinquencyactioncommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/handler/CreateDelinquencyActionCommandHandler.java` | Implement permission check & dispatch to write service |
| `createdelinquencybucketcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/handler/CreateDelinquencyBucketCommandHandler.java` | Implement permission check & dispatch to write service |
| `createdelinquencyrangecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/handler/CreateDelinquencyRangeCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletedelinquencybucketcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/handler/DeleteDelinquencyBucketCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletedelinquencyrangecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/handler/DeleteDelinquencyRangeCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatedelinquencybucketcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/handler/UpdateDelinquencyBucketCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatedelinquencyrangecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/handler/UpdateDelinquencyRangeCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateloandelinquencybucketcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/handler/UpdateLoanDelinquencyBucketCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/delinquency/helper/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencyeffectivepausehelper.go` | stub | Module / Utility | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/helper/DelinquencyEffectivePauseHelper.java` | Translate Java class logic to idiomatic Go |
| `delinquencyeffectivepausehelperimpl.go` | stub | Module / Utility | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/helper/DelinquencyEffectivePauseHelperImpl.java` | Translate Java class logic to idiomatic Go |
| `installmentdelinquencyaggregator.go` | stub | Module / Utility | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/helper/InstallmentDelinquencyAggregator.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/delinquency/mapper/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencybucketmapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/mapper/DelinquencyBucketMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `delinquencyminimumpaymentperiodandrulemapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/mapper/DelinquencyMinimumPaymentPeriodAndRuleMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `delinquencyrangemapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/mapper/DelinquencyRangeMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `delinquencyresponsemapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/mapper/DelinquencyResponseMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loandelinquencytagmapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/mapper/LoanDelinquencyTagMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/delinquency/service/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractpossiblenextrepaymentcalculationservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/AbstractPossibleNextRepaymentCalculationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `delinquencyreadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/DelinquencyReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `delinquencyreadplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/DelinquencyReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `delinquencywriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/DelinquencyWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `delinquencywriteplatformservicehelper.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/DelinquencyWritePlatformServiceHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `delinquencywriteplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/DelinquencyWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandelinquencydomainservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/LoanDelinquencyDomainService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandelinquencydomainserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/LoanDelinquencyDomainServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `possiblenextrepaymentcalculationservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/PossibleNextRepaymentCalculationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `possiblenextrepaymentcalculationservicediscovery.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/PossibleNextRepaymentCalculationServiceDiscovery.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressivepossiblenextrepaymentcalculationserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/delinquency/service/ProgressivePossibleNextRepaymentCalculationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/delinquency/spi/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencybucketusagechecker.go` | stub | Module / Utility | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/spi/DelinquencyBucketUsageChecker.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/delinquency/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencyconfiguration.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/starter/DelinquencyConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/delinquency/validator/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `delinquencyactionparameters.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/validator/DelinquencyActionParameters.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `delinquencyactionparseandvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/validator/DelinquencyActionParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `delinquencybucketparseandvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/validator/DelinquencyBucketParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `delinquencyrangeparseandvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/validator/DelinquencyRangeParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loandelinquencyactiondata.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/delinquency/validator/LoanDelinquencyActionData.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/interestpauses/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loaninterestpauseapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/api/LoanInterestPauseApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/interestpauses/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestpauserequestdto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/data/InterestPauseRequestDto.java` | Port response/template struct with `encoding/json` tags |
| `interestpauseresponsedto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/data/InterestPauseResponseDto.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/interestpauses/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createinterestpausecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/handler/CreateInterestPauseCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteinterestpausecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/handler/DeleteInterestPauseCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateinterestpausecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/handler/UpdateInterestPauseCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/interestpauses/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestpausereadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/service/InterestPauseReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestpausereadplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/service/InterestPauseReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestpausewriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/service/InterestPauseWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestpausewriteplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/service/InterestPauseWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccounttransfersservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/interestpauses/service/LoanAccountTransfersService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/interestratechart/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestincentiveapiconstants.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/InterestIncentiveApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `interestratechartapiconstants.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/InterestRateChartApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `interestratechartslabapiconstants.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/InterestRateChartSlabApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/interestratechart/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestratechartsapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/api/InterestRateChartsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `interestratechartsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/api/InterestRateChartsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `interestratechartslabsapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/api/InterestRateChartSlabsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/interestratechart/command/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestratechartcreatecommand.go` | stub | Command | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/command/InterestRateChartCreateCommand.java` | Define Go command struct & JSON parsing |
| `interestratechartdeletecommand.go` | stub | Command | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/command/InterestRateChartDeleteCommand.java` | Define Go command struct & JSON parsing |
| `interestratechartslabscreatecommand.go` | stub | Command | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/command/InterestRateChartSlabsCreateCommand.java` | Define Go command struct & JSON parsing |
| `interestratechartslabsdeletecommand.go` | stub | Command | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/command/InterestRateChartSlabsDeleteCommand.java` | Define Go command struct & JSON parsing |
| `interestratechartslabsupdatecommand.go` | stub | Command | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/command/InterestRateChartSlabsUpdateCommand.java` | Define Go command struct & JSON parsing |
| `interestratechartupdatecommand.go` | stub | Command | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/command/InterestRateChartUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/interestratechart/data/` (19 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestincentivedata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestIncentiveData.java` | Port response/template struct with `encoding/json` tags |
| `interestincentivedatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestIncentiveDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `interestratechartcreaterequest.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartcreateresponse.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartData.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartdatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `interestratechartdeleterequest.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartdeleteresponse.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartslabdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartSlabData.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartslabdatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartSlabDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `interestratechartslabscreaterequest.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartSlabsCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartslabscreateresponse.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartSlabsCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartslabsdeleterequest.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartSlabsDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartslabsdeleteresponse.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartSlabsDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartslabsupdaterequest.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartSlabsUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartslabsupdateresponse.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartSlabsUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartupdaterequest.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartupdateresponse.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartUpdateResponse.java` | Port response/template struct with `encoding/json` tags |
| `interestratechartvalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/data/InterestRateChartValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/interestratechart/domain/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestincentives.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestIncentives.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestincentivesfields.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestIncentivesFields.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechart.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChart.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechartfields.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChartFields.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechartrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChartRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechartrepositorywrapper.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChartRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechartslab.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChartSlab.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechartslabcomparator.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChartSlabComparator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechartslabfields.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChartSlabFields.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechartslabrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChartSlabRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestratechartslabrepositorywrapper.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/domain/InterestRateChartSlabRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/interestratechart/exception/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestratechartnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/exception/InterestRateChartNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `interestratechartslabnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/exception/InterestRateChartSlabNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/interestratechart/handler/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestratechartcreatecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/handler/InterestRateChartCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `interestratechartdeletecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/handler/InterestRateChartDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `interestratechartslabscreatecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/handler/InterestRateChartSlabsCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `interestratechartslabsdeletecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/handler/InterestRateChartSlabsDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `interestratechartslabsupdatecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/handler/InterestRateChartSlabsUpdateCommandHandler.java` | Implement permission check & dispatch to write service |
| `interestratechartupdatecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/handler/InterestRateChartUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/interestratechart/incentive/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `attributeincentivecalculation.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/incentive/AttributeIncentiveCalculation.java` | Translate Java class logic to idiomatic Go |
| `attributeincentivecalculationfactory.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/incentive/AttributeIncentiveCalculationFactory.java` | Translate Java class logic to idiomatic Go |
| `clientattributeincentivecalculation.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/incentive/ClientAttributeIncentiveCalculation.java` | Translate Java class logic to idiomatic Go |
| `incentivedto.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/incentive/IncentiveDTO.java` | Translate Java class logic to idiomatic Go |
| `interestincentiveattributename.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/incentive/InterestIncentiveAttributeName.java` | Translate Java class logic to idiomatic Go |
| `interestincentiveentitytype.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/incentive/InterestIncentiveEntityType.java` | Translate Java class logic to idiomatic Go |
| `interestincentivetype.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/incentive/InterestIncentiveType.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/interestratechart/service/` (17 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestincentiveassembler.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestIncentiveAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestincentivedropdownreadservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestIncentiveDropdownReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestincentivesdropdownreadserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestIncentivesDropdownReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestincentivesenumerations.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestIncentivesEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartassembler.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartdropdownreadservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartDropdownReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartdropdownreadserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartDropdownReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartenumerations.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartreadservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartreadserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartslabassembler.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartSlabAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartslabsreadservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartSlabsReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartslabsreadserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartSlabsReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartslabswriteservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartSlabsWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartslabswriteserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartSlabsWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartwriteservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestratechartwriteserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/service/InterestRateChartWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/interestratechart/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestratechartconfiguration.go` | stub | Wiring / DI | `fineract-savings/src/main/java/org/apache/fineract/portfolio/interestratechart/starter/InterestRateChartConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/loanaccount/api/` (20 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bulkloansapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/BulkLoansApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `internalloaninformationapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/InternalLoanInformationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanamortizationallocationapiresourceswagger.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanAmortizationAllocationApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanapiconstants.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanbuydownfeeapiresource.go` | stub | API Resource | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanBuyDownFeeApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loancapitalizedincomeapiresource.go` | stub | API Resource | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanCapitalizedIncomeApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanchargesapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanChargesApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanchargesapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanChargesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanchargesapiresourceswagger.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanChargesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loandisbursementdetailapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanDisbursementDetailApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loandisbursementdetailapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanDisbursementDetailApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanreagingapiconstants.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanReAgingApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanreamortizationapiconstants.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanReAmortizationApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loansapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoansApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loansapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoansApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanscheduleapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanScheduleApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanscheduleapiresourceswagger.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanScheduleApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loantransactionapiconstants.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanTransactionApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loantransactionsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanTransactionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loantransactionsapiresourceswagger.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/api/LoanTransactionsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanaccount/api/pointintime/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanspointintimeapi.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/pointintime/LoansPointInTimeApi.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanspointintimeapidelegate.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/pointintime/LoansPointInTimeApiDelegate.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanspointintimeapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/pointintime/LoansPointInTimeApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanaccount/api/pointintime/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `retrieveloanspointintimeexternalidsrequest.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/pointintime/data/RetrieveLoansPointInTimeExternalIdsRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `retrieveloanspointintimerequest.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/pointintime/data/RetrieveLoansPointInTimeRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanaccount/api/request/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `reagepreviewrequest.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/request/ReAgePreviewRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `reamortizationpreviewrequest.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/api/request/ReAmortizationPreviewRequest.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanaccount/calculate/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `proratedinterestcalculator.go` | stub | Module / Utility | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/calculate/ProratedInterestCalculator.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/loanaccount/command/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanchargecommand.go` | stub | Command | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/command/LoanChargeCommand.java` | Define Go command struct & JSON parsing |
| `loanupdatecommand.go` | stub | Command | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/command/LoanUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/loanaccount/data/` (62 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accrualbalances.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/AccrualBalances.java` | Port response/template struct with `encoding/json` tags |
| `accrualchargedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/AccrualChargeData.java` | Port response/template struct with `encoding/json` tags |
| `accrualperioddata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/AccrualPeriodData.java` | Port response/template struct with `encoding/json` tags |
| `accrualperiodsdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/AccrualPeriodsData.java` | Port response/template struct with `encoding/json` tags |
| `amortizationallocationbasetransactiondto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/AmortizationAllocationBaseTransactionDTO.java` | Port response/template struct with `encoding/json` tags |
| `amortizationallocationmappingdto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/AmortizationAllocationMappingDTO.java` | Port response/template struct with `encoding/json` tags |
| `bulktransferloanofficerdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/BulkTransferLoanOfficerData.java` | Port response/template struct with `encoding/json` tags |
| `buydownfeeamortizationdetails.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/BuyDownFeeAmortizationDetails.java` | Port response/template struct with `encoding/json` tags |
| `capitalizedincomedetails.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/CapitalizedIncomeDetails.java` | Port response/template struct with `encoding/json` tags |
| `collectiondata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/CollectionData.java` | Port response/template struct with `encoding/json` tags |
| `cumulativeincomefromincomeposting.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/CumulativeIncomeFromIncomePosting.java` | Port response/template struct with `encoding/json` tags |
| `delinquencypauseperiod.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/DelinquencyPausePeriod.java` | Port response/template struct with `encoding/json` tags |
| `disbursementdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/DisbursementData.java` | Port response/template struct with `encoding/json` tags |
| `glimcontainer.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/GLIMContainer.java` | Port response/template struct with `encoding/json` tags |
| `glimrepaymenttemplate.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/GlimRepaymentTemplate.java` | Port response/template struct with `encoding/json` tags |
| `grouploanindividualmonitoringaccountdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/GroupLoanIndividualMonitoringAccountData.java` | Port response/template struct with `encoding/json` tags |
| `holidaydetaildto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/HolidayDetailDTO.java` | Port response/template struct with `encoding/json` tags |
| `installmentleveldelinquency.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/InstallmentLevelDelinquency.java` | Port response/template struct with `encoding/json` tags |
| `loanaccountdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanAccountData.java` | Port response/template struct with `encoding/json` tags |
| `loanamortizationallocationdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanAmortizationAllocationData.java` | Port response/template struct with `encoding/json` tags |
| `loanapplicationtimelinedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanApplicationTimelineData.java` | Port response/template struct with `encoding/json` tags |
| `loanapprovaldata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanApprovalData.java` | Port response/template struct with `encoding/json` tags |
| `loanapprovedamounthistorydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanApprovedAmountHistoryData.java` | Port response/template struct with `encoding/json` tags |
| `loanborrowercycledata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanBorrowerCycleData.java` | Port response/template struct with `encoding/json` tags |
| `loancapitalizedincomedata.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanCapitalizedIncomeData.java` | Port response/template struct with `encoding/json` tags |
| `loanchargedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanChargeData.java` | Port response/template struct with `encoding/json` tags |
| `loanchargepaidbydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanChargePaidByData.java` | Port response/template struct with `encoding/json` tags |
| `loanchargepaiddetail.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanChargePaidDetail.java` | Port response/template struct with `encoding/json` tags |
| `loancollateralmanagementdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanCollateralManagementData.java` | Port response/template struct with `encoding/json` tags |
| `loandata.go` | implemented | Data DTO | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loandelinquencydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanDelinquencyData.java` | Port response/template struct with `encoding/json` tags |
| `loanfeedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanFeeData.java` | Port response/template struct with `encoding/json` tags |
| `loaninstallmentchargedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanInstallmentChargeData.java` | Port response/template struct with `encoding/json` tags |
| `loaninterestdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanInterestData.java` | Port response/template struct with `encoding/json` tags |
| `loaninterestrecalculationdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanInterestRecalculationData.java` | Port response/template struct with `encoding/json` tags |
| `loanpenaltydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanPenaltyData.java` | Port response/template struct with `encoding/json` tags |
| `loanpointintimedata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanPointInTimeData.java` | Port response/template struct with `encoding/json` tags |
| `loanprincipaldata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanPrincipalData.java` | Port response/template struct with `encoding/json` tags |
| `loanprincipalrelateddataholder.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanPrincipalRelatedDataHolder.java` | Port response/template struct with `encoding/json` tags |
| `loanrefundrequestdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanRefundRequestData.java` | Port response/template struct with `encoding/json` tags |
| `loanrepaymentpastduedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanRepaymentPastDueData.java` | Port response/template struct with `encoding/json` tags |
| `loanrepaymentscheduleinstallmentdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanRepaymentScheduleInstallmentData.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduledelinquencydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanScheduleDelinquencyData.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduleperioddatawrapper.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanSchedulePeriodDataWrapper.java` | Port response/template struct with `encoding/json` tags |
| `loanstatusenumdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanStatusEnumData.java` | Port response/template struct with `encoding/json` tags |
| `loansummarydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `loantermvariationsdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTermVariationsData.java` | Port response/template struct with `encoding/json` tags |
| `loantermvariationsdatawrapper.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTermVariationsDataWrapper.java` | Port response/template struct with `encoding/json` tags |
| `loantotalamountdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTotalAmountData.java` | Port response/template struct with `encoding/json` tags |
| `loantransactionbalance.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTransactionBalance.java` | Port response/template struct with `encoding/json` tags |
| `loantransactionbalancewithloanid.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTransactionBalanceWithLoanId.java` | Port response/template struct with `encoding/json` tags |
| `loantransactiondata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `loantransactionenumdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTransactionEnumData.java` | Port response/template struct with `encoding/json` tags |
| `loantransactionownertaggingdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTransactionOwnerTaggingData.java` | Port response/template struct with `encoding/json` tags |
| `loantransactionrelationdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/LoanTransactionRelationData.java` | Port response/template struct with `encoding/json` tags |
| `outstandingamountsdto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/OutstandingAmountsDTO.java` | Port response/template struct with `encoding/json` tags |
| `paidinadvancedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/PaidInAdvanceData.java` | Port response/template struct with `encoding/json` tags |
| `repaymentschedulerelatedloandata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/RepaymentScheduleRelatedLoanData.java` | Port response/template struct with `encoding/json` tags |
| `schedulegeneratordto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/ScheduleGeneratorDTO.java` | Port response/template struct with `encoding/json` tags |
| `staffaccountsummarycollectiondata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/data/StaffAccountSummaryCollectionData.java` | Port response/template struct with `encoding/json` tags |
| `transactionchangedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/TransactionChangeData.java` | Port response/template struct with `encoding/json` tags |
| `unpaidchargedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/data/UnpaidChargeData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/loanaccount/domain/` (88 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountingruletypeconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/AccountingRuleTypeConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `amortizationtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/AmortizationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `changedtransactiondetail.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/ChangedTransactionDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `defaultloanlifecyclestatemachine.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/DefaultLoanLifecycleStateMachine.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `downpaymentfees.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/DownPaymentFees.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `errors.go` | implemented | Exception / Error | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `expecteddisbursementdatevalidator.go` | stub | Validator / Serialization | `fineract-core/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/ExpectedDisbursementDateValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `glimaccountinforepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/GLIMAccountInfoRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `grouploanindividualmonitoringaccount.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/GroupLoanIndividualMonitoringAccount.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loan.go` | implemented | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/Loan.java` | Implemented (maintain & expand to full Fineract parity) |
| `loanaccountdomainservice.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanAccountDomainService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanaccountdomainservicejpa.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanAccountDomainServiceJpa.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanaccountdomainservicejpahelper.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanAccountDomainServiceJpaHelper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanaccountservice.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanAccountService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanaccrualactivityrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanAccrualActivityRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanamortizationallocationmapping.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanAmortizationAllocationMapping.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanamortizationallocationmappingrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanAmortizationAllocationMappingRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanamortizedchargeaccrualhelper.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanAmortizedChargeAccrualHelper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanapprovedamounthistory.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanApprovedAmountHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanapprovedamounthistoryrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanApprovedAmountHistoryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeebalance.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanBuyDownFeeBalance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeecalculationtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanBuyDownFeeCalculationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeeincometype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanBuyDownFeeIncomeType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeestrategy.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanBuyDownFeeStrategy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincomebalance.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanCapitalizedIncomeBalance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincomecalculationtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanCapitalizedIncomeCalculationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincomestrategy.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanCapitalizedIncomeStrategy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincometype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanCapitalizedIncomeType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancharge.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargeeffectiveduedatecomparator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanChargeEffectiveDueDateComparator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargeoffbehaviour.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanChargeOffBehaviour.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargepaidby.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanChargePaidBy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargepaidbyrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanChargePaidByRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargerepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanChargeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargetaxdetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanChargeTaxDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancollateralmanagement.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanCollateralManagement.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancollateralmanagementrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanCollateralManagementRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancreditallocationrule.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanCreditAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandeferredchargebalance.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanDeferredChargeBalance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandisbursementdetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanDisbursementDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandisbursementdetailsrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanDisbursementDetailsRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanenums.go` | implemented | Domain / Repo | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loanevent.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanforeclosurenonamortizedfeehelper.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanForeclosureNonAmortizedFeeHelper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loaninstallmentcharge.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanInstallmentCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loaninterestrecalcualtionadditionaldetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanInterestRecalcualtionAdditionalDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loaninterestrecalculationdetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanInterestRecalculationDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanlifecyclestatemachine.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanLifecycleStateMachine.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanofficerassignmenthistory.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanOfficerAssignmentHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanoverappliedcalculationtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanOverAppliedCalculationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanoverdueinstallmentcharge.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanOverdueInstallmentCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanpaymentallocationrule.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanPaymentAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentscheduleinstallment.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanRepaymentScheduleInstallment.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentscheduleinstallmentrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanRepaymentScheduleInstallmentRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentscheduleprocessingwrapper.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanRepaymentScheduleProcessingWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentscheduletransactionprocessorfactory.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanRepaymentScheduleTransactionProcessorFactory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepositorywrapper.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanreschedulerequesttotermvariationmapping.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanRescheduleRequestToTermVariationMapping.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanstatus.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanstatuschangehistory.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanStatusChangeHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanstatuschangehistoryrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanStatusChangeHistoryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanstatusconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanStatusConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loansubstatus.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanSubStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loansubstatusconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanSubStatusConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loansummary.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanSummary.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loansummarybalancesrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanSummaryBalancesRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantermvariations.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTermVariations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantermvariationscomparator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTermVariationsComparator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantermvariationtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTermVariationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantopupdetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTopupDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantranchecharge.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTrancheCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantranchedisbursementcharge.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTrancheDisbursementCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransaction.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactioncomparator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionComparator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionrelation.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionRelation.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionrelationrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionRelationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionrelationtypeenum.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionRelationTypeEnum.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionrelationtypeenumconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionRelationTypeEnumConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionrepaymentperioddata.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionRepaymentPeriodData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactionrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactiontorepaymentschedulemapping.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionToRepaymentScheduleMapping.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactiontype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantransactiontypeconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/LoanTransactionTypeConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `progressiveloanmodel.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/ProgressiveLoanModel.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `refundtransactionresult.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/RefundTransactionResult.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `schedule.go` | implemented | Domain / Repo | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `singleloanchargerepaymentscheduleprocessingwrapper.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/SingleLoanChargeRepaymentScheduleProcessingWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/domain/arrears/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanarrearsdata.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/arrears/LoanArrearsData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/domain/reaging/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreageinteresthandlingtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/reaging/LoanReAgeInterestHandlingType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanreageparameter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/reaging/LoanReAgeParameter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanreagingparameterrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/reaging/LoanReAgingParameterRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/domain/reamortization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreamortizationinteresthandlingtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/reamortization/LoanReAmortizationInterestHandlingType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanreamortizationparameter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/reamortization/LoanReAmortizationParameter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/domain/transactionprocessor/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/AbstractLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanchargeselector.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/LoanChargeSelector.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/LoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `moneyholder.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/MoneyHolder.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `transactionctx.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/TransactionCtx.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/domain/transactionprocessor/impl/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `advancedpaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/AdvancedPaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `changeoperation.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/ChangeOperation.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creocoreloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/CreocoreLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `duepenfeeintpriinadvancepripenfeeintloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/DuePenFeeIntPriInAdvancePriPenFeeIntLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `duepenintprifeeinadvancepenintprifeeloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/DuePenIntPriFeeInAdvancePenIntPriFeeLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `earlypaymentloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/EarlyPaymentLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fineractstyleloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/FineractStyleLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `heavensfamilyloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/HeavensFamilyLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestprincipalpenaltyfeesorderloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/InterestPrincipalPenaltyFeesOrderLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `principalinterestpenaltyfeesorderloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/PrincipalInterestPenaltyFeesOrderLoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `progressivetransactionctx.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/ProgressiveTransactionCtx.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `rbiloanrepaymentscheduletransactionprocessor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/domain/transactionprocessor/impl/RBILoanRepaymentScheduleTransactionProcessor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/exception/` (33 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `datemismatchexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/DateMismatchException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `exceedingtranchecountexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/ExceedingTrancheCountException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `installmentnotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/InstallmentNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidamountofcollateralquantity.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/InvalidAmountOfCollateralQuantity.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidamountofcollaterals.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/InvalidAmountOfCollaterals.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidloanstatetransitionexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/InvalidLoanStateTransitionException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidloantransactiontypeexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/InvalidLoanTransactionTypeException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidloantypeexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/InvalidLoanTypeException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidpaidinadvanceamountexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/InvalidPaidInAdvanceAmountException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidrefunddateexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/InvalidRefundDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanapplicationdateexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanApplicationDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanapplicationnotinsubmittedandpendingapprovalstatecannotbedeleted.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanApplicationNotInSubmittedAndPendingApprovalStateCannotBeDeleted.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanapplicationnotinsubmittedandpendingapprovalstatecannotbemodified.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanApplicationNotInSubmittedAndPendingApprovalStateCannotBeModified.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargeadjustmentexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanChargeAdjustmentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargedeactivationexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanChargeDeactivationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanchargerefundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanChargeRefundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loandisbursalexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanDisbursalException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanforeclosureexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanForeclosureException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanmultidisbursementexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanMultiDisbursementException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loannotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanofficerassignmentdateexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanOfficerAssignmentDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanofficerassignmentexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanOfficerAssignmentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanofficerunassignmentdateexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanOfficerUnassignmentDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanofficerunassignmentexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanOfficerUnassignmentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanrepaymentschedulenotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanRepaymentScheduleNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loantemplatetyperequiredexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanTemplateTypeRequiredException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loantransactionnotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanTransactionNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loantransactionprocessingexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanTransactionProcessingException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loantransactionprocessingstrategynotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/LoanTransactionProcessingStrategyNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `mindaysbetweendisbursalandfirstrepaymentviolationexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/MinDaysBetweenDisbursalAndFirstRepaymentViolationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `multidisbursementdatanotallowedexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/MultiDisbursementDataNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `multidisbursementdatarequiredexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/MultiDisbursementDataRequiredException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `notsupportedloantemplatetypeexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/exception/NotSupportedLoanTemplateTypeException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/loanaccount/guarantor/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantorconstants.go` | stub | Constants | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/GuarantorConstants.java` | Port exported Go constants & typed enums |

### `internal/portfolio/loanaccount/guarantor/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantorsapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/api/GuarantorsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanaccount/guarantor/command/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantorcommand.go` | stub | Command | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/command/GuarantorCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/loanaccount/guarantor/data/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantordata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/data/GuarantorData.java` | Port response/template struct with `encoding/json` tags |
| `guarantorfundingdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/data/GuarantorFundingData.java` | Port response/template struct with `encoding/json` tags |
| `guarantorsrequest.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/data/GuarantorsRequest.java` | Port response/template struct with `encoding/json` tags |
| `guarantortransactiondata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/data/GuarantorTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `iguarantor.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/data/IGuarantor.java` | Port response/template struct with `encoding/json` tags |
| `obligeedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/data/ObligeeData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/loanaccount/guarantor/domain/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantor.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/domain/Guarantor.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `guarantorfundingdetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/domain/GuarantorFundingDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `guarantorfundingrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/domain/GuarantorFundingRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `guarantorfundingtransaction.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/domain/GuarantorFundingTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `guarantorfundingtransactionrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/domain/GuarantorFundingTransactionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `guarantorfundstatustype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/domain/GuarantorFundStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `guarantorrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/domain/GuarantorRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `guarantortype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/domain/GuarantorType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/guarantor/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `duplicateguarantorexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/exception/DuplicateGuarantorException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `guarantornotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/exception/GuarantorNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `invalidguarantorexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/exception/InvalidGuarantorException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/loanaccount/guarantor/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createguarantorcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/handler/CreateGuarantorCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteguarantorcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/handler/DeleteGuarantorCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateguarantorcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/handler/UpdateGuarantorCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanaccount/guarantor/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantorcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/serialization/GuarantorCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/loanaccount/guarantor/service/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `guarantordomainservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/service/GuarantorDomainService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `guarantordomainserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/service/GuarantorDomainServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `guarantorenumerations.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/service/GuarantorEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `guarantorreadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/service/GuarantorReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `guarantorreadplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/service/GuarantorReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `guarantorwriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/service/GuarantorWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `guarantorwriteplatformservicejparepositoryiimpl.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/guarantor/service/GuarantorWritePlatformServiceJpaRepositoryIImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/handler/` (63 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addanddeleteloandisbursedetailscommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/AddAndDeleteLoanDisburseDetailsCommandHandler.java` | Implement permission check & dispatch to write service |
| `addbuydownfeecommandhandler.go` | stub | Command Handler | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/AddBuyDownFeeCommandHandler.java` | Implement permission check & dispatch to write service |
| `addcapitalizedincomecommandhandler.go` | stub | Command Handler | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/AddCapitalizedIncomeCommandHandler.java` | Implement permission check & dispatch to write service |
| `addloanchargecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/AddLoanChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `bulkupdateloanofficercommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/BulkUpdateLoanOfficerCommandHandler.java` | Implement permission check & dispatch to write service |
| `buydownfeeadjustmentcommandhandler.go` | stub | Command Handler | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/BuyDownFeeAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `capitalizedincomeadjustmentcommandhandler.go` | stub | Command Handler | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/CapitalizedIncomeAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `chargeoffloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/ChargeOffLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `closeloanasrescheduledcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/CloseLoanAsRescheduledCommandHandler.java` | Implement permission check & dispatch to write service |
| `closeloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/CloseLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `creditbalancerefundcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/CreditBalanceRefundCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteloanchargecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/DeleteLoanChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `disburseloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/DisburseLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `disburseloantosavingscommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/DisburseLoanToSavingsCommandHandler.java` | Implement permission check & dispatch to write service |
| `disburseloanwithoutautopaymenthandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/DisburseLoanWithoutAutoPaymentHandler.java` | Implement permission check & dispatch to write service |
| `foreclosurecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/ForeClosureCommandHandler.java` | Implement permission check & dispatch to write service |
| `glimapplicationrejectioncommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/GLIMApplicationRejectionCommandHandler.java` | Implement permission check & dispatch to write service |
| `glimbulkrepaymentcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/GLIMBulkRepaymentCommandHandler.java` | Implement permission check & dispatch to write service |
| `glimloanapplicationapprovalcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/GLIMLoanApplicationApprovalCommandHandler.java` | Implement permission check & dispatch to write service |
| `glimloanapplicationdisbursecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/GlimLoanApplicationDisburseCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanapplicationapprovalcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanApplicationApprovalCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanapplicationapprovalundocommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanApplicationApprovalUndoCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanapplicationdeletioncommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanApplicationDeletionCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanapplicationmodificationcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanApplicationModificationCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanapplicationrejectedcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanApplicationRejectedCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanapplicationsubmittalcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanApplicationSubmittalCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanapplicationwithdrawnbyapplicantcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanApplicationWithdrawnByApplicantCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanapprovedamountmodificationcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanApprovedAmountModificationCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanavailabledisbursementamountmodificationcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanAvailableDisbursementAmountModificationCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanchargeadjustmentcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanChargeAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanchargedeactivateoverduecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanChargeDeactivateOverdueCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanchargerefundcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanChargeRefundCommandHandler.java` | Implement permission check & dispatch to write service |
| `loandownpaymentcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanDownPaymentCommandHandler.java` | Implement permission check & dispatch to write service |
| `loangoodwillcreditcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanGoodwillCreditCommandHandler.java` | Implement permission check & dispatch to write service |
| `loaninterestpaymentwaivercommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanInterestPaymentWaiverCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanmerchantissuedrefundcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanMerchantIssuedRefundCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanpayoutrefundcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanPayoutRefundCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanrecoverypaymentcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanRecoveryPaymentCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanrefundbycashcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanRefundByCashCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanrepaymentadjustmentcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanRepaymentAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanrepaymentchargebackcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanRepaymentChargebackCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanrepaymentcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanRepaymentCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanschedulecreatevariationcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanScheduleCreateVariationCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanscheduledeletevariationcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/LoanScheduleDeleteVariationCommandHandler.java` | Implement permission check & dispatch to write service |
| `manualfeerefundcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/ManualFeeRefundCommandHandler.java` | Implement permission check & dispatch to write service |
| `manualinterestrefundcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/ManualInterestRefundCommandHandler.java` | Implement permission check & dispatch to write service |
| `markloanasfraudcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/MarkLoanAsFraudCommandHandler.java` | Implement permission check & dispatch to write service |
| `payloanchargecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/PayLoanChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `recoverfromguarantorcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/RecoverFromGuarantorCommandHandler.java` | Implement permission check & dispatch to write service |
| `removeloanofficercommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/RemoveLoanOfficerCommandHandler.java` | Implement permission check & dispatch to write service |
| `undochargeoffloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UndoChargeOffLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `undodisbursalloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UndoDisbursalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `undoglimloanapplicationapproval.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UndoGLIMLoanApplicationApproval.java` | Implement permission check & dispatch to write service |
| `undoglimloandisbursalcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UndoGLIMLoanDisbursalCommandHandler.java` | Implement permission check & dispatch to write service |
| `undolastdisbursalloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UndoLastDisbursalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `undoloanchargewaivecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UndoLoanChargeWaiveCommandHandler.java` | Implement permission check & dispatch to write service |
| `undowriteoffloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UndoWriteOffLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateloanchargecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UpdateLoanChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateloandisbursedatecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UpdateLoanDisburseDateCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateloanofficercommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/UpdateLoanOfficerCommandHandler.java` | Implement permission check & dispatch to write service |
| `waiveinterestportiononloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/WaiveInterestPortionOnLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `waiveloanchargecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/WaiveLoanChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `writeoffloancommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/WriteOffLoanCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanaccount/handler/loan/earlytermination/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loancontractterminationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/earlytermination/LoanContractTerminationCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanwithdrawalcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/earlytermination/LoanWithdrawalCommandHandler.java` | Implement permission check & dispatch to write service |
| `undoloancontractterminationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/earlytermination/UndoLoanContractTerminationCommandHandler.java` | Implement permission check & dispatch to write service |
| `undoloanwithdrawalcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/earlytermination/UndoLoanWithdrawalCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanaccount/handler/loan/reaging/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreagingcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/reaging/LoanReAgingCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanundoreagingcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/reaging/LoanUndoReAgingCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanaccount/handler/loan/reamortization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreamortizationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/reamortization/LoanReAmortizationCommandHandler.java` | Implement permission check & dispatch to write service |
| `loanundoreamortizationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/reamortization/LoanUndoReAmortizationCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanaccount/handler/loan/recalculation/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `recalculateloancommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/handler/loan/recalculation/RecalculateLoanCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanaccount/jobs/accrualactivityposting/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accrualactivitypostingconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/accrualactivityposting/AccrualActivityPostingConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `accrualactivitypostingtasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/accrualactivityposting/AccrualActivityPostingTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/addaccrualentries/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addaccrualentriesconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addaccrualentries/AddAccrualEntriesConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `addaccrualentriestasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addaccrualentries/AddAccrualEntriesTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/addperiodicaccrualentries/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addperiodicaccrualentriesconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addperiodicaccrualentries/AddPeriodicAccrualEntriesConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `addperiodicaccrualentriestasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addperiodicaccrualentries/AddPeriodicAccrualEntriesTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/addperiodicaccrualentriesforloanswithincomepostedastransactions/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addperiodicaccrualentriesforloansconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addperiodicaccrualentriesforloanswithincomepostedastransactions/AddPeriodicAccrualEntriesForLoansConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `addperiodicaccrualentriesforloanstasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/addperiodicaccrualentriesforloanswithincomepostedastransactions/AddPeriodicAccrualEntriesForLoansTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/applychargetooverdueloaninstallment/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `applychargetooverdueloaninstallmentconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/applychargetooverdueloaninstallment/ApplyChargeToOverdueLoanInstallmentConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `applychargetooverdueloaninstallmenttasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/applychargetooverdueloaninstallment/ApplyChargeToOverdueLoanInstallmentTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/applyholidaystoloans/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `applyholidaystoloansconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/applyholidaystoloans/ApplyHolidaysToLoansConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `applyholidaystoloanstasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/applyholidaystoloans/ApplyHolidaysToLoansTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/generateloanlossprovisioning/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `generateloanlossprovisioningconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/generateloanlossprovisioning/GenerateLoanlossProvisioningConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `generateloanlossprovisioningtasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/generateloanlossprovisioning/GenerateLoanlossProvisioningTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/recalculateinterestforloan/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `recalculateinterestforloanconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/recalculateinterestforloan/RecalculateInterestForLoanConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `recalculateinterestforloantasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/recalculateinterestforloan/RecalculateInterestForLoanTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/setloandelinquencytags/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `setloandelinquencytagsconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/setloandelinquencytags/SetLoanDelinquencyTagsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `setloandelinquencytagstasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/setloandelinquencytags/SetLoanDelinquencyTagsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/transferfeechargeforloans/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `transferfeechargeforloansconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/transferfeechargeforloans/TransferFeeChargeForLoansConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `transferfeechargeforloanstasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/transferfeechargeforloans/TransferFeeChargeForLoansTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/jobs/updateloanarrearsageing/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanarrearsageingupdatehandler.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/updateloanarrearsageing/LoanArrearsAgeingUpdateHandler.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updateloanarrearsageingconfig.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/updateloanarrearsageing/UpdateLoanArrearsAgeingConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updateloanarrearsageingtasklet.go` | stub | Job / COB | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/jobs/updateloanarrearsageing/UpdateLoanArrearsAgeingTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/loanaccount/loanschedule/data/` (12 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `interestrecalculationadditionaldetaildata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/InterestRecalculationAdditionalDetailData.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduledata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanScheduleData.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduledto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanScheduleDTO.java` | Port response/template struct with `encoding/json` tags |
| `loanschedulemodeldownpaymentperiod.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanScheduleModelDownPaymentPeriod.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduleparams.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanScheduleParams.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduleperioddata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanSchedulePeriodData.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduleplan.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanSchedulePlan.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduleplandisbursementperiod.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanSchedulePlanDisbursementPeriod.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduleplandownpaymentperiod.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanSchedulePlanDownPaymentPeriod.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduleplanperiod.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanSchedulePlanPeriod.java` | Port response/template struct with `encoding/json` tags |
| `loanscheduleplanrepaymentperiod.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/LoanSchedulePlanRepaymentPeriod.java` | Port response/template struct with `encoding/json` tags |
| `overdueloanscheduledata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/data/OverdueLoanScheduleData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/loanaccount/loanschedule/domain/` (31 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractcumulativeloanschedulegenerator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/AbstractCumulativeLoanScheduleGenerator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `aprcalculator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/AprCalculator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `cumulativedecliningbalanceinterestloanschedulegenerator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/CumulativeDecliningBalanceInterestLoanScheduleGenerator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `cumulativeflatinterestloanschedulegenerator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/CumulativeFlatInterestLoanScheduleGenerator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `defaultloanschedulegeneratorfactory.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/DefaultLoanScheduleGeneratorFactory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `defaultpaymentperiodsinoneyearcalculator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/DefaultPaymentPeriodsInOneYearCalculator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `defaultscheduleddategenerator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/DefaultScheduledDateGenerator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `embeddableprogressiveloanschedulegenerator.go` | stub | Domain / Repo | `fineract-progressive-loan-embeddable-schedule-generator/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/EmbeddableProgressiveLoanScheduleGenerator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `finanicalfunctions.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/FinanicalFunctions.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanapplicationterms.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanApplicationTerms.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentschedulehistory.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanRepaymentScheduleHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentschedulehistoryrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanRepaymentScheduleHistoryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanrepaymentschedulemodeldata.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanRepaymentScheduleModelData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanschedulegenerator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanScheduleGenerator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanschedulegeneratorfactory.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanScheduleGeneratorFactory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanschedulemodel.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanScheduleModel.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanschedulemodeldisbursementperiod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanScheduleModelDisbursementPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanschedulemodelperiod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanScheduleModelPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanschedulemodelrepaymentperiod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanScheduleModelRepaymentPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanscheduleprocessingtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanScheduleProcessingType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanscheduletype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanScheduleType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantermvariationparams.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/LoanTermVariationParams.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `paymentperiodsinoneyearcalculator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/PaymentPeriodsInOneYearCalculator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `principalinterest.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/PrincipalInterest.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `progressiveloanschedulegenerator.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/ProgressiveLoanScheduleGenerator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recalculationdetail.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/RecalculationDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `schedulecurrentperiodparams.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/ScheduleCurrentPeriodParams.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `scheduleddategenerator.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/ScheduledDateGenerator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `semimonthlyduedays.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/SemiMonthlyDueDays.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `semimonthlyduedaysvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/SemiMonthlyDueDaysValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `semimonthlyscheduledates.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/domain/SemiMonthlyScheduleDates.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/loanschedule/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `multidisbursementemiamountexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/exception/MultiDisbursementEmiAmountException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `multidisbursementoutstandingamoutexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/exception/MultiDisbursementOutstandingAmoutException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `scheduledateexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/exception/ScheduleDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/loanaccount/loanschedule/service/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanscheduleassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulecalculationplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleCalculationPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulecalculationplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleCalculationPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulehistoryreadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleHistoryReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulehistoryreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleHistoryReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulehistorywriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleHistoryWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulehistorywriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleHistoryWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulewriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulewriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/loanschedule/service/LoanScheduleWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/mapper/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanchargemapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/mapper/LoanChargeMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loanchargepaidbymapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/mapper/LoanChargePaidByMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loancollateralmanagementmapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/mapper/LoanCollateralManagementMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loanconfigurationdetailsmapper.go` | stub | Mapper | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/mapper/LoanConfigurationDetailsMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loanmapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/mapper/LoanMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loantermvariationsmapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/mapper/LoanTermVariationsMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loantransactionmapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/mapper/LoanTransactionMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loantransactionrelationmapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/mapper/LoanTransactionRelationMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/loanaccount/payoffpreview/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `payoffschedulepreviewapiresource.go` | stub | API Resource | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/api/PayoffSchedulePreviewApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `payoffschedulepreviewapiresourceswagger.go` | stub | API Resource | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/api/PayoffSchedulePreviewApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanaccount/payoffpreview/data/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `payoffscheduledata.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/data/PayoffScheduleData.java` | Port response/template struct with `encoding/json` tags |
| `payoffscheduleinstallmentdata.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/data/PayoffScheduleInstallmentData.java` | Port response/template struct with `encoding/json` tags |
| `payoffschedulepreviewparameters.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/data/PayoffSchedulePreviewParameters.java` | Port response/template struct with `encoding/json` tags |
| `payoffschedulepreviewperiod.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/data/PayoffSchedulePreviewPeriod.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/loanaccount/payoffpreview/service/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `payoffschedulepreviewservice.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/service/PayoffSchedulePreviewService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `payoffschedulepreviewserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/service/PayoffSchedulePreviewServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/payoffpreview/validator/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `payoffschedulepreviewparseandvalidator.go` | stub | Validator / Serialization | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/payoffpreview/validator/PayoffSchedulePreviewParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/loanaccount/repository/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `customizedloancapitalizedincomebalancerepository.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/repository/CustomizedLoanCapitalizedIncomeBalanceRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `customizedloancapitalizedincomebalancerepositoryimpl.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/repository/CustomizedLoanCapitalizedIncomeBalanceRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanbuydownfeebalancerepository.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/repository/LoanBuyDownFeeBalanceRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loancapitalizedincomebalancerepository.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/repository/LoanCapitalizedIncomeBalanceRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loandeferredchargebalancerepository.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/repository/LoanDeferredChargeBalanceRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `progressiveloanmodelrepository.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/repository/ProgressiveLoanModelRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/rescheduleloan/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `rescheduleloansapiconstants.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/RescheduleLoansApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanaccount/rescheduleloan/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `rescheduleloansapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/api/RescheduleLoansApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `rescheduleloansapiresourceswagger.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/api/RescheduleLoansApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanaccount/rescheduleloan/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreschedulerequestdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/data/LoanRescheduleRequestData.java` | Port response/template struct with `encoding/json` tags |
| `loanreschedulerequestdatavalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/data/LoanRescheduleRequestDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanreschedulerequestdatavalidatorimpl.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/data/LoanRescheduleRequestDataValidatorImpl.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanreschedulerequestenumerations.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/data/LoanRescheduleRequestEnumerations.java` | Port response/template struct with `encoding/json` tags |
| `loanreschedulerequeststatusenumdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/data/LoanRescheduleRequestStatusEnumData.java` | Port response/template struct with `encoding/json` tags |
| `loanreschedulerequesttimelinedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/data/LoanRescheduleRequestTimelineData.java` | Port response/template struct with `encoding/json` tags |
| `progressiveloanreschedulerequestdatavalidator.go` | stub | Validator / Serialization | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/data/ProgressiveLoanRescheduleRequestDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/loanaccount/rescheduleloan/domain/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreschedulerequest.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/domain/LoanRescheduleRequest.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanreschedulerequestrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/domain/LoanRescheduleRequestRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanreschedulerequestrepositorywrapper.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/domain/LoanRescheduleRequestRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loantermvariationsrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/domain/LoanTermVariationsRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanaccount/rescheduleloan/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreschedulerequestnotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/exception/LoanRescheduleRequestNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/loanaccount/rescheduleloan/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `approveloanreschedulerequestcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/handler/ApproveLoanRescheduleRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `createloanreschedulerequestcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/handler/CreateLoanRescheduleRequestCommandHandler.java` | Implement permission check & dispatch to write service |
| `rejectloanreschedulerequestcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/handler/RejectLoanRescheduleRequestCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanaccount/rescheduleloan/service/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreschedulepreviewplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/service/LoanReschedulePreviewPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreschedulepreviewplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/service/LoanReschedulePreviewPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreschedulerequestreadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/service/LoanRescheduleRequestReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreschedulerequestreadplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/service/LoanRescheduleRequestReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreschedulerequestwriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/service/LoanRescheduleRequestWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreschedulerequestwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/rescheduleloan/service/LoanRescheduleRequestWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/serialization/` (19 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `expecteddisbursementdatevalidatorimpl.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/ExpectedDisbursementDateValidatorImpl.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanapplicationtransitionvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanApplicationTransitionValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanapplicationvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanApplicationValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanapprovedamountvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanApprovedAmountValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanapprovedamountvalidatorimpl.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanApprovedAmountValidatorImpl.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanchargeapijsonvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanChargeApiJsonValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanchargevalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanChargeValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loancommands.go` | implemented | Validator / Serialization | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loandisbursementvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanDisbursementValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loandownpaymenttransactionvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanDownPaymentTransactionValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanforeclosurevalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanForeclosureValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanofficervalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanOfficerValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanrefundvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanRefundValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanschedulevalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanScheduleValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loantransactionvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanTransactionValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loantransactionvalidatorimpl.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanTransactionValidatorImpl.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanupdatecommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/LoanUpdateCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanvalidator.go` | implemented | Validator / Serialization | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `variableloanschedulefromapijsonvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/serialization/VariableLoanScheduleFromApiJsonValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/loanaccount/service/` (180 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bulkloansreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/BulkLoansReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `bulkloansreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/BulkLoansReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `buydownfeeamortizationstrategyservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/BuyDownFeeAmortizationStrategyService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `buydownfeeamortizationstrategyservicenoop.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/BuyDownFeeAmortizationStrategyServiceNoOp.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `buydownfeeplatformservice.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/BuyDownFeePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `buydownfeereadplatformservice.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/BuyDownFeeReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `buydownfeereadplatformserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/BuyDownFeeReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `buydownfeewriteplatformserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/BuyDownFeeWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `capitalizedincomeamortizationstrategyservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CapitalizedIncomeAmortizationStrategyService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `capitalizedincomeamortizationstrategyservicenoop.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CapitalizedIncomeAmortizationStrategyServiceNoOp.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `capitalizedincomebalancereadservice.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CapitalizedIncomeBalanceReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `capitalizedincomebalancereadserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CapitalizedIncomeBalanceReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `capitalizedincomebalanceservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CapitalizedIncomeBalanceService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `capitalizedincomebalanceserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CapitalizedIncomeBalanceServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `capitalizedincomeplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CapitalizedIncomePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `capitalizedincomewriteplatformserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CapitalizedIncomeWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientloanreadserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ClientLoanReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `commonloansummarydataprovider.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CommonLoanSummaryDataProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `cumulativeloansummarydataprovider.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CumulativeLoanSummaryDataProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `currencymapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/CurrencyMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `glimaccountinforeadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/GLIMAccountInfoReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glimaccountinforeadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/GLIMAccountInfoReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glimaccountinfowriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/GLIMAccountInfoWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `glimaccountinfowriteplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/GLIMAccountInfoWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `iloanutilservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ILoanUtilService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestrefundservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/InterestRefundService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestrefundservicedelegate.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/InterestRefundServiceDelegate.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `interestschedulemodelrepositorywrapper.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/InterestScheduleModelRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestschedulemodelrepositorywrapperimpl.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/InterestScheduleModelRepositoryWrapperImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestschedulemodelservicegsoncontext.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/InterestScheduleModelServiceGsonContext.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `internalprogressiveloanapiresource.go` | stub | API Resource | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/InternalProgressiveLoanApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanaccountdatamapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccountDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loanaccountdatareadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccountDataReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccountdatareadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccountDataReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccountservice.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loanaccountserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccountServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualactivityprocessingservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualActivityProcessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualactivityprocessingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualActivityProcessingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualeventservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualEventService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualreprocessingservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualReprocessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualreprocessingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualReprocessingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualsprocessingservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualsProcessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualsprocessingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualsProcessingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualtransactionbusinesseventservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualTransactionBusinessEventService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualtransactionbusinesseventserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualTransactionBusinessEventServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualtransactionservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualTransactionService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanaccrualtransactionserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAccrualTransactionServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanamortizationallocationservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAmortizationAllocationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanamortizationallocationserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAmortizationAllocationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanapplicationwriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanApplicationWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanapplicationwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanApplicationWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanapprovedamountwriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanApprovedAmountWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanapprovedamountwriteplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanApprovedAmountWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanarrearsagingservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanArrearsAgingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanarrearsagingserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanArrearsAgingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanassembler.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanassemblerimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanAssemblerImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanbalanceservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanBalanceService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanbuydownfeeamortizationeventservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanBuyDownFeeAmortizationEventService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanbuydownfeeamortizationprocessingservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanBuyDownFeeAmortizationProcessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanbuydownfeeamortizationprocessingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanBuyDownFeeAmortizationProcessingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancalculaterepaymentpastdueservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanCalculateRepaymentPastDueService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancapitalizedincomeamortizationeventservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanCapitalizedIncomeAmortizationEventService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancapitalizedincomeamortizationprocessingservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanCapitalizedIncomeAmortizationProcessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancapitalizedincomeamortizationprocessingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanCapitalizedIncomeAmortizationProcessingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargeaddupdatewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeAddUpdateWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargeassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargepaidbyreadservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargePaidByReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargepaymentwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargePaymentWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargereadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargeservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargewaiverwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeWaiverWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargewritehelper.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeWriteHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargewriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanchargewriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanChargeWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanclosurewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanClosureWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanclosurewriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanClosureWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancounterservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanCounterService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancounterserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanCounterServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loancurrencydatamapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanCurrencyDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loandeferredchargeamortizationeventservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDeferredChargeAmortizationEventService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandeferredchargeamortizationprocessingservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDeferredChargeAmortizationProcessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandeferredchargeamortizationprocessingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDeferredChargeAmortizationProcessingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandeferredchargewriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDeferredChargeWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandeferredchargewriteplatformserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDeferredChargeWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandisbursementdatareadservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDisbursementDataReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandisbursementdatareadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDisbursementDataReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandisbursementdetailmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDisbursementDetailMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loandisbursementdetailsassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDisbursementDetailsAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandisbursementservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDisbursementService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandisbursementwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDisbursementWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandisbursementwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDisbursementWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandownpaymentfeeeventnotifier.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDownPaymentFeeEventNotifier.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandownpaymenthandlerservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDownPaymentHandlerService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandownpaymenthandlerserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanDownPaymentHandlerServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanfeerefundservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanFeeRefundService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanforeclosuredetailservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanForeclosureDetailService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanidentifierresolverservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanIdentifierResolverService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanidentifierresolverserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanIdentifierResolverServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanincomepostingservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanIncomePostingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanincomepostingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanIncomePostingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanjournalentryposter.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanJournalEntryPoster.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanjournalentryposterimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanJournalEntryPosterImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanmaximumamountcalculator.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanMaximumAmountCalculator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanmeetingcalendarservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanMeetingCalendarService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanmeetingcalendarserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanMeetingCalendarServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanofficeidproviderimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanOfficeIdProviderImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanofficerservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanOfficerService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoriginatorlinkingservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanOriginatorLinkingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoriginatorlinkingservicenoop.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanOriginatorLinkingServiceNoOp.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoverduechargewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanOverdueChargeWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanperiodicaccrualservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanPeriodicAccrualService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanperiodicaccrualserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanPeriodicAccrualServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanpointintimeservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanPointInTimeService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanpointintimeserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanPointInTimeServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductassembler.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductchargeusagecheckerimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductChargeUsageCheckerImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductfloatingratesupdateutil.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductFloatingRatesUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductguaranteedetailsassembler.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductGuaranteeDetailsAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductguaranteedetailsupdateutil.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductGuaranteeDetailsUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductinterestrecalculationdetailsassembler.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductInterestRecalculationDetailsAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductinterestrecalculationdetailsupdateutil.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductInterestRecalculationDetailsUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductminmaxconstraintsupdateutil.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductMinMaxConstraintsUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductrelateddetailupdateutil.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductRelatedDetailUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproducttranchedetailsupdateutil.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductTrancheDetailsUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductupdateutil.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductvariableinstallmentconfigupdateutil.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanProductVariableInstallmentConfigUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreadplatformservicecommon.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanReadPlatformServiceCommon.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanrefundservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanRefundService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanrepaymentscheduleservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanRepaymentScheduleService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulegeneratorservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanScheduleGeneratorService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulegeneratorserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanScheduleGeneratorServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulemaintenancewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanScheduleMaintenanceWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanschedulemaintenancewriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanScheduleMaintenanceWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanscheduleservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanScheduleService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanstatuschangehistorylistener.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanStatusChangeHistoryListener.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanstatuschangeplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanStatusChangePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanstatuschangeplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanStatusChangePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loansummarydataprovider.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanSummaryDataProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loansummaryproviderdelegate.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanSummaryProviderDelegate.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantemplatereadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTemplateReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantemplatereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTemplateReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactionassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactiondatareadservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionDataReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactiondatareadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionDataReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactionprocessingservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionProcessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactionprocessingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionProcessingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactionreadservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactionrelationreadservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionRelationReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactionservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactionsmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionsMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loantransactionwriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransactionwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransactionWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransferwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransferWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loantransferwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanTransferWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanutilservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanUtilService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanwriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanwriteservicehelper.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/LoanWriteServiceHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `musonioverdueloanschedulemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/MusoniOverdueLoanScheduleMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `progressiveloanconfiguration.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanConfiguration.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloaninterestrefundserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanInterestRefundServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloaninterestschedulemodelparserservice.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanInterestScheduleModelParserService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloaninterestschedulemodelparserservicegsonimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanInterestScheduleModelParserServiceGsonImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloanmodelprocessingservice.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanModelProcessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloanmodelrecalculationservice.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanModelRecalculationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloanmodelservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanModelService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloanstatuschangeplatformserviceimpl.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanStatusChangePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloansummarydataprovider.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanSummaryDataProvider.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `progressiveloantransactionvalidator.go` | stub | Validator / Serialization | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanTransactionValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `progressiveloantransactionvalidatorimpl.go` | stub | Validator / Serialization | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ProgressiveLoanTransactionValidatorImpl.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `recalculateinterestposter.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/RecalculateInterestPoster.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `repaymenttransactiontemplatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/RepaymentTransactionTemplateMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `replayedtransactionbusinesseventservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ReplayedTransactionBusinessEventService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `replayedtransactionbusinesseventserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ReplayedTransactionBusinessEventServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reprocessloantransactionsservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ReprocessLoanTransactionsService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `reprocessloantransactionsserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/ReprocessLoanTransactionsServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/service/adjustment/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanadjustmentparameter.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/adjustment/LoanAdjustmentParameter.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanadjustmentservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/adjustment/LoanAdjustmentService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanadjustmentserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/adjustment/LoanAdjustmentServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/service/earlytermination/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanearlyterminationserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/earlytermination/LoanEarlyTerminationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/service/listener/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loantransactiondelinquencyrecalculationlistener.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/listener/LoanTransactionDelinquencyRecalculationListener.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/service/reaging/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreagingservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/reaging/LoanReAgingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreagingvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/reaging/LoanReAgingValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/loanaccount/service/reamortization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreamortizationservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/reamortization/LoanReAmortizationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanreamortizationvalidator.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/reamortization/LoanReAmortizationValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/loanaccount/service/recalculation/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanrecalculationservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/service/recalculation/LoanRecalculationService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/service/schedule/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanschedulecomponent.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/service/schedule/LoanScheduleComponent.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanaccount/starter/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `advancedpaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/AdvancedPaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `creocoreloanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/CreocoreLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `duepenfeeintpriinadvancepripenfeeintloanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/DuePenFeeIntPriInAdvancePriPenFeeIntLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `duepenintprifeeinadvancepenintprifeeloanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/DuePenIntPriFeeInAdvancePenIntPriFeeLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `earlyrepaymentloanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/EarlyRepaymentLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `heavensfamilyloanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/HeavensFamilyLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `interestprincipalpenaltiesfeesloanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/InterestPrincipalPenaltiesFeesLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `loanaccountautostarter.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/LoanAccountAutoStarter.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `loanaccountconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/LoanAccountConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `mifosstandardloanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/MifosStandardLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `principalinterestpenaltiesfeesloanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/PrincipalInterestPenaltiesFeesLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `progressiveloanaccountconfiguration.go` | stub | Wiring / DI | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/ProgressiveLoanAccountConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |
| `rbiindialoanrepaymentscheduletransactionprocessorcondition.go` | stub | Wiring / DI | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanaccount/starter/RBIIndiaLoanRepaymentScheduleTransactionProcessorCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/loanaccount/util/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `buydownfeeamortizationutil.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/util/BuyDownFeeAmortizationUtil.java` | Translate Java class logic to idiomatic Go |
| `capitalizedincomeamortizationutil.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/util/CapitalizedIncomeAmortizationUtil.java` | Translate Java class logic to idiomatic Go |
| `equalamortizationutil.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanaccount/util/EqualAmortizationUtil.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/loanorigination/api/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanoriginatorapiconstants.go` | stub | API Resource | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/api/LoanOriginatorApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanoriginatorapiresource.go` | stub | API Resource | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/api/LoanOriginatorApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanoriginatorapiresourceswagger.go` | stub | API Resource | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/api/LoanOriginatorApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanoriginatorsapiresource.go` | stub | API Resource | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/api/LoanOriginatorsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanoriginatorsapiresource.go` | stub | API Resource | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/api/WorkingCapitalLoanOriginatorsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanorigination/config/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanoriginationmoduleisenabledcondition.go` | stub | Wiring / DI | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/config/LoanOriginationModuleIsEnabledCondition.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/loanorigination/data/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanapplicationoriginatordata.go` | stub | Data DTO | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/data/LoanApplicationOriginatorData.java` | Port response/template struct with `encoding/json` tags |
| `loanoriginatordata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/loanorigination/data/LoanOriginatorData.java` | Port response/template struct with `encoding/json` tags |
| `loanoriginatormappingresponse.go` | stub | Data DTO | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/data/LoanOriginatorMappingResponse.java` | Port response/template struct with `encoding/json` tags |
| `loanoriginatorrequestdata.go` | stub | Data DTO | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/data/LoanOriginatorRequestData.java` | Port response/template struct with `encoding/json` tags |
| `loanoriginatorsresponse.go` | stub | Data DTO | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/data/LoanOriginatorsResponse.java` | Port response/template struct with `encoding/json` tags |
| `loanoriginatortemplatedata.go` | stub | Data DTO | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/data/LoanOriginatorTemplateData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/loanorigination/domain/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanoriginator.go` | stub | Domain / Repo | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/domain/LoanOriginator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanoriginatormapping.go` | stub | Domain / Repo | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/domain/LoanOriginatorMapping.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanoriginatormappingrepository.go` | stub | Domain / Repo | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/domain/LoanOriginatorMappingRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanoriginatorrepository.go` | stub | Domain / Repo | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/domain/LoanOriginatorRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanoriginatorstatus.go` | stub | Domain / Repo | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/domain/LoanOriginatorStatus.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanoriginatormapping.go` | stub | Domain / Repo | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/domain/WorkingCapitalLoanOriginatorMapping.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanoriginatormappingrepository.go` | stub | Domain / Repo | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/domain/WorkingCapitalLoanOriginatorMappingRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanorigination/enricher/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanaccountdatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/LoanAccountDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |
| `loanaccountdelinquencyrangedatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/LoanAccountDelinquencyRangeDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |
| `loanchargedatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/LoanChargeDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |
| `loanoriginatoravromapper.go` | stub | Mapper | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/LoanOriginatorAvroMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loanrepaymentduedatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/LoanRepaymentDueDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |
| `loantransactionadjustmentdatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/LoanTransactionAdjustmentDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |
| `loantransactiondatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/LoanTransactionDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |
| `workingcapitalloanchargedatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/WorkingCapitalLoanChargeDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |
| `workingcapitalloantransactionadjustmentdatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/WorkingCapitalLoanTransactionAdjustmentDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |
| `workingcapitalloantransactiondatav1originatorenricher.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/enricher/WorkingCapitalLoanTransactionDataV1OriginatorEnricher.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/loanorigination/exception/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loannotinsubmittedstatusexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanNotInSubmittedStatusException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanoriginatorcannotbedeletedexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanOriginatorCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanoriginatorcreationnotallowedexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanOriginatorCreationNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanoriginatorduplicateexternalidexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanOriginatorDuplicateExternalIdException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanoriginatorinvalidstatusexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanOriginatorInvalidStatusException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanoriginatormappingalreadyexistsexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanOriginatorMappingAlreadyExistsException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanoriginatormappingnotfoundexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanOriginatorMappingNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanoriginatornotactiveexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanOriginatorNotActiveException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanoriginatornotfoundexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/LoanOriginatorNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloannotinsubmittedstatusfororiginationexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/WorkingCapitalLoanNotInSubmittedStatusForOriginationException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanoriginatormappingnotfoundexception.go` | stub | Exception / Error | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/exception/WorkingCapitalLoanOriginatorMappingNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/loanorigination/handler/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `attachloanoriginatorcommandhandler.go` | stub | Command Handler | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/handler/AttachLoanOriginatorCommandHandler.java` | Implement permission check & dispatch to write service |
| `attachworkingcapitalloanoriginatorcommandhandler.go` | stub | Command Handler | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/handler/AttachWorkingCapitalLoanOriginatorCommandHandler.java` | Implement permission check & dispatch to write service |
| `createloanoriginatorcommandhandler.go` | stub | Command Handler | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/handler/CreateLoanOriginatorCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteloanoriginatorcommandhandler.go` | stub | Command Handler | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/handler/DeleteLoanOriginatorCommandHandler.java` | Implement permission check & dispatch to write service |
| `detachloanoriginatorcommandhandler.go` | stub | Command Handler | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/handler/DetachLoanOriginatorCommandHandler.java` | Implement permission check & dispatch to write service |
| `detachworkingcapitalloanoriginatorcommandhandler.go` | stub | Command Handler | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/handler/DetachWorkingCapitalLoanOriginatorCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateloanoriginatorcommandhandler.go` | stub | Command Handler | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/handler/UpdateLoanOriginatorCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanorigination/helper/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanoriginatordetailsresolver.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/helper/LoanOriginatorDetailsResolver.java` | Translate Java class logic to idiomatic Go |
| `workingcapitalloanoriginatordetailsresolver.go` | stub | Module / Utility | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/helper/WorkingCapitalLoanOriginatorDetailsResolver.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/loanorigination/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanoriginatormapper.go` | stub | Mapper | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/mapper/LoanOriginatorMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/loanorigination/serialization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanapplicationoriginatordatavalidator.go` | stub | Validator / Serialization | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/serialization/LoanApplicationOriginatorDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `loanoriginatordatavalidator.go` | stub | Validator / Serialization | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/serialization/LoanOriginatorDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/loanorigination/service/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractloanoriginatorlinkingserviceimpl.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/AbstractLoanOriginatorLinkingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoriginatorhelper.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/LoanOriginatorHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoriginatorlinkingserviceimpl.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/LoanOriginatorLinkingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoriginatorreadplatformservice.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/LoanOriginatorReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoriginatorreadplatformserviceimpl.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/LoanOriginatorReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoriginatorwriteplatformservice.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/LoanOriginatorWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanoriginatorwriteplatformserviceimpl.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/LoanOriginatorWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanoriginatorlinkingserviceimpl.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/WorkingCapitalLoanOriginatorLinkingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanoriginatorreadplatformserviceimpl.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/WorkingCapitalLoanOriginatorReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanoriginatorwriteplatformservice.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/WorkingCapitalLoanOriginatorWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanoriginatorwriteplatformserviceimpl.go` | stub | Service | `fineract-loan-origination/src/main/java/org/apache/fineract/portfolio/loanorigination/service/WorkingCapitalLoanOriginatorWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/loanproduct/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproductconstants.go` | stub | Constants | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/LoanProductConstants.java` | Port exported Go constants & typed enums |

### `internal/portfolio/loanproduct/api/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproductsapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/api/LoanProductsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanproductsapiresourceswagger.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/api/LoanProductsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `loanproductsdetailsapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/api/LoanProductsDetailsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanproduct/calc/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emicalculator.go` | stub | Module / Utility | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/EMICalculator.java` | Translate Java class logic to idiomatic Go |
| `emicalculatordatamapper.go` | stub | Mapper | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/EMICalculatorDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `progressiveemicalculator.go` | stub | Module / Utility | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/ProgressiveEMICalculator.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/loanproduct/calc/converter/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanreageparameterconverter.go` | stub | Module / Utility | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/converter/LoanReAgeParameterConverter.java` | Translate Java class logic to idiomatic Go |
| `loantransactionconverter.go` | stub | Module / Utility | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/converter/LoanTransactionConverter.java` | Translate Java class logic to idiomatic Go |
| `repaymentscheduleinstallmentconverter.go` | stub | Module / Utility | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/converter/RepaymentScheduleInstallmentConverter.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/loanproduct/calc/data/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `emiadjustment.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/EmiAdjustment.java` | Port response/template struct with `encoding/json` tags |
| `emichangeoperation.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/EmiChangeOperation.java` | Port response/template struct with `encoding/json` tags |
| `equalamortizationvalues.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/EqualAmortizationValues.java` | Port response/template struct with `encoding/json` tags |
| `interestperiod.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/InterestPeriod.java` | Port response/template struct with `encoding/json` tags |
| `interestrate.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/InterestRate.java` | Port response/template struct with `encoding/json` tags |
| `loaninterestschedulemodelmodifiers.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/LoanInterestScheduleModelModifiers.java` | Port response/template struct with `encoding/json` tags |
| `loanreageparameterdata.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/LoanReAgeParameterData.java` | Port response/template struct with `encoding/json` tags |
| `outstandingdetails.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/OutstandingDetails.java` | Port response/template struct with `encoding/json` tags |
| `overduebalancecorrection.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/OverdueBalanceCorrection.java` | Port response/template struct with `encoding/json` tags |
| `periodduedetails.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/PeriodDueDetails.java` | Port response/template struct with `encoding/json` tags |
| `processedtransactiondata.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/ProcessedTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `progressiveloaninterestschedulemodel.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/ProgressiveLoanInterestScheduleModel.java` | Port response/template struct with `encoding/json` tags |
| `repaymentperiod.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/RepaymentPeriod.java` | Port response/template struct with `encoding/json` tags |
| `repaymentscheduleinstallmentdata.go` | stub | Data DTO | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/calc/data/RepaymentScheduleInstallmentData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/loanproduct/data/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `advancedpaymentdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/AdvancedPaymentData.java` | Port response/template struct with `encoding/json` tags |
| `creditallocationdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/CreditAllocationData.java` | Port response/template struct with `encoding/json` tags |
| `loanconfigurationdetails.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/LoanConfigurationDetails.java` | Port response/template struct with `encoding/json` tags |
| `loanoverduedto.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/LoanOverdueDTO.java` | Port response/template struct with `encoding/json` tags |
| `loanproductbasicdetailsdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/LoanProductBasicDetailsData.java` | Port response/template struct with `encoding/json` tags |
| `loanproductborrowercyclevariationdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/LoanProductBorrowerCycleVariationData.java` | Port response/template struct with `encoding/json` tags |
| `loanproductdata.go` | implemented | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/LoanProductData.java` | Implemented (maintain & expand to full Fineract parity) |
| `loanproductguaranteedata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/LoanProductGuaranteeData.java` | Port response/template struct with `encoding/json` tags |
| `loanproductinterestrecalculationdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/LoanProductInterestRecalculationData.java` | Port response/template struct with `encoding/json` tags |
| `transactionprocessingstrategydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/data/TransactionProcessingStrategyData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/loanproduct/domain/` (45 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `advancedpaymentallocationsjsonparser.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/AdvancedPaymentAllocationsJsonParser.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `advancedpaymentallocationsvalidator.go` | stub | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/AdvancedPaymentAllocationsValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `allocationtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/AllocationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `allocationtypelistconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/AllocationTypeListConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `amortizationmethod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/AmortizationMethod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditallocationrequest.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/CreditAllocationRequest.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditallocationsjsonparser.go` | stub | Domain / Repo | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/CreditAllocationsJsonParser.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditallocationstrategy.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/CreditAllocationStrategy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `creditallocationsvalidator.go` | stub | Validator / Serialization | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/CreditAllocationsValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `creditallocationtransactiontype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/CreditAllocationTransactionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `duetype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/DueType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `futureinstallmentallocationrule.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/FutureInstallmentAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `iloanconfigurationdetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/ILoanConfigurationDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestcalculationperiodmethod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/InterestCalculationPeriodMethod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestmethod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/InterestMethod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestrecalculationcompoundingmethod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/InterestRecalculationCompoundingMethod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `interestrecalculationperiodmethod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/InterestRecalculationPeriodMethod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `lendingstrategy.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LendingStrategy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanprecloseinterestcalculationstrategy.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanPreCloseInterestCalculationStrategy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproduct.go` | implemented | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProduct.java` | Implemented (maintain & expand to full Fineract parity) |
| `loanproductborrowercyclevariations.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductBorrowerCycleVariations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductconfigurableattributes.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductConfigurableAttributes.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductcreditallocationrule.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductCreditAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductenums.go` | implemented | Domain / Repo | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loanproductfloatingrates.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductFloatingRates.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductguaranteedetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductGuaranteeDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductinterestrecalculationdetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductInterestRecalculationDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductminmaxconstraints.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductMinMaxConstraints.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductparamtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductParamType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductpaymentallocationrule.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductPaymentAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductrelateddetail.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductRelatedDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproducttranchedetails.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductTrancheDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductvalueconditiontype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductValueConditionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanproductvariableinstallmentconfig.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanProductVariableInstallmentConfig.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loanreschedulestrategymethod.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanRescheduleStrategyMethod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loansupportedfeerefundtypes.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanSupportedFeeRefundTypes.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `loansupportedinterestrefundtypes.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/LoanSupportedInterestRefundTypes.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `paymentallocationtransactiontype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/PaymentAllocationTransactionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `paymentallocationtype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/PaymentAllocationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `paymentallocationtypelistconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/PaymentAllocationTypeListConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recalculationfrequencytype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/RecalculationFrequencyType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `repaymentstartdatetype.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/RepaymentStartDateType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `supportedfeerefundtypeslistconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/SupportedFeeRefundTypesListConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `supportedinterestrefundtypeslistconverter.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/domain/SupportedInterestRefundTypesListConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanproduct/exception/` (6 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `equalamortizationunsupportedfeatureexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/exception/EqualAmortizationUnsupportedFeatureException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `linkedaccountrequiredexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/exception/LinkedAccountRequiredException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanproductcannotbemodifiedduetononclosedloansexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/exception/LoanProductCannotBeModifiedDueToNonClosedLoansException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanproductdateexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/exception/LoanProductDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanproductgeneralruleexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/exception/LoanProductGeneralRuleException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `loanproductnotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/exception/LoanProductNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/loanproduct/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createloanproductcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/handler/CreateLoanProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateloanproductcommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/handler/UpdateLoanProductCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanproduct/mapper/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `advancedpaymentdatamapper.go` | stub | Mapper | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/mapper/AdvancedPaymentDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `loanproductbasicdetailsmapper.go` | stub | Mapper | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/mapper/LoanProductBasicDetailsMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/loanproduct/productmix/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productmixapiresource.go` | stub | API Resource | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/api/ProductMixApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/loanproduct/productmix/command/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productmixcreatecommand.go` | stub | Command | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/command/ProductMixCreateCommand.java` | Define Go command struct & JSON parsing |
| `productmixdeletecommand.go` | stub | Command | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/command/ProductMixDeleteCommand.java` | Define Go command struct & JSON parsing |
| `productmixupdatecommand.go` | stub | Command | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/command/ProductMixUpdateCommand.java` | Define Go command struct & JSON parsing |

### `internal/portfolio/loanproduct/productmix/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productmixcreaterequest.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/data/ProductMixCreateRequest.java` | Port response/template struct with `encoding/json` tags |
| `productmixcreateresponse.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/data/ProductMixCreateResponse.java` | Port response/template struct with `encoding/json` tags |
| `productmixdata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/data/ProductMixData.java` | Port response/template struct with `encoding/json` tags |
| `productmixdeleterequest.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/data/ProductMixDeleteRequest.java` | Port response/template struct with `encoding/json` tags |
| `productmixdeleteresponse.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/data/ProductMixDeleteResponse.java` | Port response/template struct with `encoding/json` tags |
| `productmixupdaterequest.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/data/ProductMixUpdateRequest.java` | Port response/template struct with `encoding/json` tags |
| `productmixupdateresponse.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/data/ProductMixUpdateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/loanproduct/productmix/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productmix.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/domain/ProductMix.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `productmixrepository.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/domain/ProductMixRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanproduct/productmix/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productmixnotfoundexception.go` | stub | Exception / Error | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/exception/ProductMixNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/loanproduct/productmix/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productmixcreatecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/handler/ProductMixCreateCommandHandler.java` | Implement permission check & dispatch to write service |
| `productmixdeletecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/handler/ProductMixDeleteCommandHandler.java` | Implement permission check & dispatch to write service |
| `productmixupdatecommandhandler.go` | stub | Command Handler | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/handler/ProductMixUpdateCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/loanproduct/productmix/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productmixreadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/service/ProductMixReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `productmixreadplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/service/ProductMixReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `productmixwriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/service/ProductMixWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `productmixwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/productmix/service/ProductMixWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanproduct/serialization/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproductcommand.go` | implemented | Validator / Serialization | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loanproductdatavalidator.go` | implemented | Validator / Serialization | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/serialization/LoanProductDataValidator.java` | Implemented (maintain & expand to full Fineract parity) |

### `internal/portfolio/loanproduct/service/` (13 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `lendingstrategyenumerations.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LendingStrategyEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandropdownreadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanDropdownReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loandropdownreadplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanDropdownReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanenumerations.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductcreditallocationrulemerger.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanProductCreditAllocationRuleMerger.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductpaymentallocationrulemerger.go` | stub | Service | `fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanProductPaymentAllocationRuleMerger.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductreadbasicdetailsservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanProductReadBasicDetailsService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductreadbasicdetailsserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanProductReadBasicDetailsServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductreadplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanProductReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductreadplatformserviceimpl.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanProductReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductservice.go` | implemented | Service | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loanproductwriteplatformservice.go` | stub | Service | `fineract-loan/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanProductWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `loanproductwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanproduct/service/LoanProductWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/loanproduct/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `loanproductconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/loanproduct/starter/LoanProductConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/products/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/products/api/ProductsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `productsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/products/api/ProductsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/products/constants/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productsapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/products/constants/ProductsApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/products/data/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/products/data/ProductData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/products/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productnotfoundexception.go` | stub | Exception / Error | `fineract-core/src/main/java/org/apache/fineract/portfolio/products/exception/ProductNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/products/service/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `productcommandsservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/products/service/ProductCommandsService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/products/service/ShareProductReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/repaymentwithpostdatedchecks/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `postdatedchecksapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/api/PostDatedChecksApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `repaymentwithpostdatedchecksapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/api/RepaymentWithPostDatedChecksApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/repaymentwithpostdatedchecks/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `postdatedchecksdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/data/PostDatedChecksData.java` | Port response/template struct with `encoding/json` tags |
| `postdatedchecksstatus.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/data/PostDatedChecksStatus.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/repaymentwithpostdatedchecks/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `postdatedchecks.go` | stub | Domain / Repo | `fineract-loan/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/domain/PostDatedChecks.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `postdatedchecksrepository.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/domain/PostDatedChecksRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/repaymentwithpostdatedchecks/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `postdatedchecknotfoundexception.go` | stub | Exception / Error | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/exception/PostDatedCheckNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/repaymentwithpostdatedchecks/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `bouncepostdatedcheckhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/handler/BouncePostDatedCheckHandler.java` | Implement permission check & dispatch to write service |
| `deletepostdatedcheckshandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/handler/DeletePostDatedChecksHandler.java` | Implement permission check & dispatch to write service |
| `editpostdatedcheckshandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/handler/EditPostDatedChecksHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/repaymentwithpostdatedchecks/service/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `repaymentwithpostdatedchecksassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/service/RepaymentWithPostDatedChecksAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `repaymentwithpostdatedchecksreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/service/RepaymentWithPostDatedChecksReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `repaymentwithpostdatedchecksreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/service/RepaymentWithPostDatedChecksReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `repaymentwithpostdatedcheckswriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/service/RepaymentWithPostDatedChecksWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `repaymentwithpostdatedcheckswriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/service/RepaymentWithPostDatedChecksWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/repaymentwithpostdatedchecks/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `repaymentwithpostdatedchecksconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/repaymentwithpostdatedchecks/starter/RepaymentWithPostDatedChecksConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/workingcapitalloan/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloancommandparameterutil.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/WorkingCapitalLoanCommandParameterUtil.java` | Translate Java class logic to idiomatic Go |
| `workingcapitalloanconstants.go` | stub | Constants | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/WorkingCapitalLoanConstants.java` | Port exported Go constants & typed enums |

### `internal/portfolio/workingcapitalloan/accounting/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanaccountingprocessor.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/accounting/WorkingCapitalLoanAccountingProcessor.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/workingcapitalloan/api/` (16 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `internalworkingcapitalloanapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/InternalWorkingCapitalLoanApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanamortizationscheduleapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanAmortizationScheduleApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanapiresourceswagger.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanbreachactionapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanBreachActionApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanbreachactionapiresourceswagger.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanBreachActionApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanbreachscheduleapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanBreachScheduleApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanchargesapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanChargesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanchargesapiresourceswagger.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanChargesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloandelinquencyactionapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanDelinquencyActionApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloandelinquencyactionapiresourceswagger.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanDelinquencyActionApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloandelinquencyrangescheduleapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanDelinquencyRangeScheduleApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloannearbreachactionapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanNearBreachActionApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloannearbreachactionapiresourceswagger.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanNearBreachActionApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloantransactionsapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanTransactionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloantransactionsapiresourceswagger.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/api/WorkingCapitalLoanTransactionsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/workingcapitalloan/calc/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `amortizationday.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/AmortizationDay.java` | Translate Java class logic to idiomatic Go |
| `amortizationparams.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/AmortizationParams.java` | Translate Java class logic to idiomatic Go |
| `amortizationstep.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/AmortizationStep.java` | Translate Java class logic to idiomatic Go |
| `amortizationwalk.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/AmortizationWalk.java` | Translate Java class logic to idiomatic Go |
| `plancursor.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/PlanCursor.java` | Translate Java class logic to idiomatic Go |
| `projectedamortizationschedulemodel.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/ProjectedAmortizationScheduleModel.java` | Translate Java class logic to idiomatic Go |
| `projectedpayment.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/ProjectedPayment.java` | Translate Java class logic to idiomatic Go |
| `repaymentfrequency.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/RepaymentFrequency.java` | Translate Java class logic to idiomatic Go |
| `tvmfunctions.go` | stub | Module / Utility | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/calc/TvmFunctions.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/workingcapitalloan/data/` (30 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `chargeidandamountholder.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/ChargeIdAndAmountHolder.java` | Port response/template struct with `encoding/json` tags |
| `internalworkingcapitalloanpaymentrequest.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/InternalWorkingCapitalLoanPaymentRequest.java` | Port response/template struct with `encoding/json` tags |
| `markworkingcapitalloanasfraudrequest.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/MarkWorkingCapitalLoanAsFraudRequest.java` | Port response/template struct with `encoding/json` tags |
| `projectedamortizationscheduledata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/ProjectedAmortizationScheduleData.java` | Port response/template struct with `encoding/json` tags |
| `projectedamortizationschedulegeneraterequest.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/ProjectedAmortizationScheduleGenerateRequest.java` | Port response/template struct with `encoding/json` tags |
| `projectedamortizationschedulepaymentdata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/ProjectedAmortizationSchedulePaymentData.java` | Port response/template struct with `encoding/json` tags |
| `transactiondateandamountholder.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/TransactionDateAndAmountHolder.java` | Port response/template struct with `encoding/json` tags |
| `transactiontypetotalholder.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/TransactionTypeTotalHolder.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanallocationplan.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanAllocationPlan.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanallocationrequest.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanAllocationRequest.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanasofbalancedata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanAsOfBalanceData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanbalancedata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanBalanceData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanbreachactiondata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanBreachActionData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanbreachscheduledata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanBreachScheduleData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanchargedata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanChargeData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanchargepaidbydata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanChargePaidByData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloancollectiondata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanCollectionData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloancommandtemplatedata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanCommandTemplateData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloandata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloandelinquencyactiondata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanDelinquencyActionData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloandelinquencyrangescheduledata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanDelinquencyRangeScheduleData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloandelinquencytaghistorydata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanDelinquencyTagHistoryData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloandisbursementdetaildata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanDisbursementDetailData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloannearbreachactiondata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanNearBreachActionData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanperiodpaymentratechangedata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanPeriodPaymentRateChangeData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanrangescheduledelinquencydata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanRangeScheduleDelinquencyData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloansummarydata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloantemplatedata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanTemplateData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloantransactiondata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloantransactiontemplatedata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/data/WorkingCapitalLoanTransactionTemplateData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/workingcapitalloan/domain/` (39 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `nearbreachactiontype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/NearBreachActionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `projectedamortizationloanmodel.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/ProjectedAmortizationLoanModel.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloan.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoan.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbalance.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanBalance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachaction.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanBreachAction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachactiontype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanBreachActionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachpauseutils.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanBreachPauseUtils.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachschedule.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanBreachSchedule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachscheduleevaluationutils.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanBreachScheduleEvaluationUtils.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloancharge.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargepaidby.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanChargePaidBy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargewaiverdomainservice.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanChargeWaiverDomainService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloancreditallocationrule.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanCreditAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyaction.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanDelinquencyAction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencypauseutils.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanDelinquencyPauseUtils.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyrangeschedule.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanDelinquencyRangeSchedule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyrangescheduleevaluationutils.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanDelinquencyRangeScheduleEvaluationUtils.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyrangescheduletaghistory.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanDelinquencyRangeScheduleTagHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandisbursementdetails.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanDisbursementDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandisbursementdetailscomparator.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanDisbursementDetailsComparator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanevent.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanlifecyclestatemachine.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanLifecycleStateMachine.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloannearbreachaction.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanNearBreachAction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloannote.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanNote.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanoutstandingmath.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanOutstandingMath.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanpauseperiod.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanPausePeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanpauseperiodutils.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanPausePeriodUtils.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanpaymentallocationrule.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanPaymentAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanperiodbounds.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanPeriodBounds.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanperiodfrequencytype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanPeriodFrequencyType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanperiodpaymentratechange.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanPeriodPaymentRateChange.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanperiodpaymentratehistoryhelper.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanPeriodPaymentRateHistoryHelper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransaction.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactionallocation.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanTransactionAllocation.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactioncomparator.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanTransactionComparator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactionfinder.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanTransactionFinder.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactionrelation.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanTransactionRelation.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactionrelationrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanTransactionRelationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanwriteoffdomainservice.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/domain/WorkingCapitalLoanWriteOffDomainService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/workingcapitalloan/exception/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `projectedamortizationschedulenotfoundexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/ProjectedAmortizationScheduleNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanapplicationdateexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanApplicationDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanapplicationnotinsubmittedstatecannotbedeletedexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanApplicationNotInSubmittedStateCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanapplicationnotinsubmittedstatecannotbemodifiedexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanApplicationNotInSubmittedStateCannotBeModifiedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanchargeadjustmentexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanChargeAdjustmentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanchargeallocationmismatchexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanChargeAllocationMismatchException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanchargenotfoundexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanChargeNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanchargewaiverexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanChargeWaiverException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloaneirnotcalculableexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanEirNotCalculableException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloannotfoundexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanpaymentamountnotcalculableexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanPaymentAmountNotCalculableException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloantransactionalreadyundonebyexternalidexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanTransactionAlreadyUndoneByExternalIdException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloantransactionalreadyundoneexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanTransactionAlreadyUndoneException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloantransactionnotfoundexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/exception/WorkingCapitalLoanTransactionNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/workingcapitalloan/handler/` (31 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `adjustbydeltaworkingcapitalloantransactioncommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/AdjustByDeltaWorkingCapitalLoanTransactionCommandHandler.java` | Implement permission check & dispatch to write service |
| `adjustworkingcapitalloantransactioncommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/AdjustWorkingCapitalLoanTransactionCommandHandler.java` | Implement permission check & dispatch to write service |
| `approveworkingcapitalloancommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/ApproveWorkingCapitalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `chargebackworkingcapitalloantransactioncommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/ChargebackWorkingCapitalLoanTransactionCommandHandler.java` | Implement permission check & dispatch to write service |
| `createnearbreachactioncommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/CreateNearBreachActionCommandHandler.java` | Implement permission check & dispatch to write service |
| `createworkingcapitalloanbreachactioncommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/CreateWorkingCapitalLoanBreachActionCommandHandler.java` | Implement permission check & dispatch to write service |
| `createworkingcapitalloandelinquencyactioncommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/CreateWorkingCapitalLoanDelinquencyActionCommandHandler.java` | Implement permission check & dispatch to write service |
| `creditbalancerefundworkingcapitalloancommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/CreditBalanceRefundWorkingCapitalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `disburseworkingcapitalloancommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/DisburseWorkingCapitalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `markworkingcapitalloanasfraudcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/MarkWorkingCapitalLoanAsFraudCommandHandler.java` | Implement permission check & dispatch to write service |
| `rejectworkingcapitalloancommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/RejectWorkingCapitalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `repaymentworkingcapitalloancommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/RepaymentWorkingCapitalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `undoapproveworkingcapitalloancommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/UndoApproveWorkingCapitalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `undodisburseworkingcapitalloancommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/UndoDisburseWorkingCapitalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `undoworkingcapitalloantransactioncommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/UndoWorkingCapitalLoanTransactionCommandHandler.java` | Implement permission check & dispatch to write service |
| `updaterateworkingcapitalloancommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/UpdateRateWorkingCapitalLoanCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanapplicationdeletioncommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanApplicationDeletionCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanapplicationmodificationcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanApplicationModificationCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanapplicationsubmittalcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanApplicationSubmittalCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanchargeadjustmentcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanChargeAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanchargeoffcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanChargeOffCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanchargewaivercommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanChargeWaiverCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloancreatechargecommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanCreateChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloandiscountfeeadjustmentcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanDiscountFeeAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloandiscountfeecommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanDiscountFeeCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloangoodwillcreditcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanGoodwillCreditCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanpayoutrefundcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanPayoutRefundCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanrecoverypaymentcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanRecoveryPaymentCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanundochargeoffcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanUndoChargeOffCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanundowriteoffcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanUndoWriteOffCommandHandler.java` | Implement permission check & dispatch to write service |
| `workingcapitalloanwriteoffcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/handler/WorkingCapitalLoanWriteOffCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/workingcapitalloan/mapper/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `projectedamortizationschedulemapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/ProjectedAmortizationScheduleMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloanbalancemapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanBalanceMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloanbreachschedulemapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanBreachScheduleMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloanchargepaidbymapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanChargePaidByMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloancreditallocationmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanCreditAllocationMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloandelinquencyrangeschedulemapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanDelinquencyRangeScheduleMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloandelinquencyrangescheduletaghistorymapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanDelinquencyRangeScheduleTagHistoryMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloandisbursementdetailmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanDisbursementDetailMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloanmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloannearbreachactionmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanNearBreachActionMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloanpaymentallocationmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanPaymentAllocationMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloansummarydatamapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanSummaryDataMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloansummarymapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanSummaryMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloantransactionmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/mapper/WorkingCapitalLoanTransactionMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/workingcapitalloan/repository/` (15 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `projectedamortizationloanmodelrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/ProjectedAmortizationLoanModelRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbalancerepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanBalanceRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachactionrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanBreachActionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanbreachschedulerepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanBreachScheduleRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargepaidbyrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanChargePaidByRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanchargerepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanChargeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyactionrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanDelinquencyActionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyrangeschedulerepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanDelinquencyRangeScheduleRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencyrangescheduletaghistoryrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanDelinquencyRangeScheduleTagHistoryRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloannearbreachactionrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanNearBreachActionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloannoterepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanNoteRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanperiodpaymentratechangerepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanPeriodPaymentRateChangeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactionallocationrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanTransactionAllocationRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloantransactionrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/repository/WorkingCapitalLoanTransactionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/workingcapitalloan/serialization/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanapplicationdatavalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/WorkingCapitalLoanApplicationDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanchargeconstants.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/WorkingCapitalLoanChargeConstants.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanchargedatavalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/WorkingCapitalLoanChargeDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloandatavalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/WorkingCapitalLoanDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloandiscountvalidation.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/WorkingCapitalLoanDiscountValidation.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/workingcapitalloan/serialization/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanaccountdatamapper.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/mapper/WorkingCapitalLoanAccountDataMapper.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/workingcapitalloan/serialization/serializer/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanbusinesseventserializer.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/serializer/WorkingCapitalLoanBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanchargebusinesseventserializer.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/serializer/WorkingCapitalLoanChargeBusinessEventSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanchargeenricher.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/serializer/WorkingCapitalLoanChargeEnricher.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanchargeexternaleventcustomdataserializer.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/serialization/serializer/WorkingCapitalLoanChargeExternalEventCustomDataSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/workingcapitalloan/service/` (87 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `effectivebreachrescheduleparams.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/EffectiveBreachRescheduleParams.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `effectivedelinquencyrescheduleparams.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/EffectiveDelinquencyRescheduleParams.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `effectivenearbreachrescheduleparams.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/EffectiveNearBreachRescheduleParams.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `overpaymentfunder.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/OverpaymentFunder.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `projectedamortizationschedulemodelparserservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/ProjectedAmortizationScheduleModelParserService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `projectedamortizationschedulemodelparserservicegsonimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/ProjectedAmortizationScheduleModelParserServiceGsonImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `projectedamortizationschedulerepositorywrapper.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/ProjectedAmortizationScheduleRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `projectedamortizationschedulerepositorywrapperimpl.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/ProjectedAmortizationScheduleRepositoryWrapperImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `transactionreference.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/TransactionReference.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitaldelinquencybucketresolver.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalDelinquencyBucketResolver.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanactivebreachresetresolver.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanActiveBreachResetResolver.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanadjusttransactioneventpublisher.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAdjustTransactionEventPublisher.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanallocationapplier.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAllocationApplier.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanallocationrequestfactory.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAllocationRequestFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanamortizationschedulereadservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAmortizationScheduleReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanamortizationschedulereadserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAmortizationScheduleReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanamortizationschedulewriteservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAmortizationScheduleWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanamortizationschedulewriteserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAmortizationScheduleWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanapplicationreadplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanApplicationReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanapplicationreadplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanApplicationReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanapplicationwriteplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanApplicationWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanapplicationwriteplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanApplicationWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanasofbalancereadservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAsOfBalanceReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanasofbalancereadserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAsOfBalanceReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanassembler.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanassemblerimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanAssemblerImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbalanceupdater.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBalanceUpdater.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbreachactionreadservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBreachActionReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbreachactionreadserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBreachActionReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbreachactionwriteservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBreachActionWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbreachactionwriteserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBreachActionWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbreachresetservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBreachResetService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbreachresetserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBreachResetServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbreachscheduleservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBreachScheduleService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanbreachscheduleserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanBreachScheduleServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargeaccrualservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargeAccrualService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargeoffwriteservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargeOffWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargeoffwriteserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargeOffWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargepaidbyreadservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargePaidByReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargepaymenthandler.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargePaymentHandler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargereadplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargeReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargereadplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargeReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargewriteplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargeWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanchargewriteplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanChargeWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloancurrencyresolver.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanCurrencyResolver.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyactionreadservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyActionReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyactionreadserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyActionReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyactionwriteservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyActionWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyactionwriteserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyActionWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencybucketusagechecker.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyBucketUsageChecker.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyclassificationmode.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyClassificationMode.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyclassificationservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyClassificationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyclassificationserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyClassificationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyrangescheduleservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyRangeScheduleService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyrangescheduleserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyRangeScheduleServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyreadplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandelinquencyreadplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDelinquencyReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandiscountfeeamortizationservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDiscountFeeAmortizationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloandiscountfeeamortizationserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanDiscountFeeAmortizationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanfraudwriteservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanFraudWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanfraudwriteserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanFraudWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanmodelprocessingservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanModelProcessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloannearbreachactionreadservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanNearBreachActionReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloannearbreachactionreadserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanNearBreachActionReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloannearbreachactionwriteservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanNearBreachActionWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloannearbreachactionwriteserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanNearBreachActionWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloannearbreachbaseline.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanNearBreachBaseline.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloannearbreachevaluationservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanNearBreachEvaluationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloannearbreachevaluationserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanNearBreachEvaluationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloannearbreachrederivation.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanNearBreachRederivation.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanoriginatorreadplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanOriginatorReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanpaymentallocationprocessor.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanPaymentAllocationProcessor.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanperiodpaymentratechangereadservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanPeriodPaymentRateChangeReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanperiodpaymentratechangereadserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanPeriodPaymentRateChangeReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanrecoverypaymentwriteservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanRecoveryPaymentWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanrecoverypaymentwriteserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanRecoveryPaymentWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloantransactionallocator.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanTransactionAllocator.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloantransactiondatafactory.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanTransactionDataFactory.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloantransactionprocessor.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanTransactionProcessor.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloantransactionreadplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanTransactionReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloantransactionreadplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanTransactionReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloantransactionreprocessingservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanTransactionReprocessingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloantransactionreprocessingserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanTransactionReprocessingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanwriteoffwriteservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanWriteOffWriteService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanwriteoffwriteserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanWriteOffWriteServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanwriteplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanwriteplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/service/WorkingCapitalLoanWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/workingcapitalloan/validator/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanbreachactionparameters.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/validator/WorkingCapitalLoanBreachActionParameters.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanbreachactionparseandvalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/validator/WorkingCapitalLoanBreachActionParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloandelinquencyactionparseandvalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloan/validator/WorkingCapitalLoanDelinquencyActionParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/workingcapitalloanbreach/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalbreachapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/api/WorkingCapitalBreachApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/workingcapitalloanbreach/data/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalbreachdata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/data/WorkingCapitalBreachData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalbreachrequest.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/data/WorkingCapitalBreachRequest.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalbreachtemplateresponse.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/data/WorkingCapitalBreachTemplateResponse.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/workingcapitalloanbreach/domain/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalbreach.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/domain/WorkingCapitalBreach.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/workingcapitalloanbreach/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalbreachnotfoundexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/exception/WorkingCapitalBreachNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/workingcapitalloanbreach/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createworkingcapitalbreachcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/handler/CreateWorkingCapitalBreachCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteworkingcapitalbreachcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/handler/DeleteWorkingCapitalBreachCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateworkingcapitalbreachcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/handler/UpdateWorkingCapitalBreachCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/workingcapitalloanbreach/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalbreachmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/mapper/WorkingCapitalBreachMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/workingcapitalloanbreach/repository/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalbreachrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/repository/WorkingCapitalBreachRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/workingcapitalloanbreach/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalbreachreadplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/service/WorkingCapitalBreachReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalbreachreadplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/service/WorkingCapitalBreachReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalbreachwriteplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/service/WorkingCapitalBreachWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalbreachwriteplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/service/WorkingCapitalBreachWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/workingcapitalloanbreach/validator/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalbreachparseandvalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanbreach/validator/WorkingCapitalBreachParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/workingcapitalloannearbreach/api/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalnearbreachapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/api/WorkingCapitalNearBreachApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/workingcapitalloannearbreach/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalnearbreachdata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/data/WorkingCapitalNearBreachData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalnearbreachrequest.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/data/WorkingCapitalNearBreachRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/workingcapitalloannearbreach/domain/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalnearbreach.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/domain/WorkingCapitalNearBreach.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/workingcapitalloannearbreach/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalnearbreachnotfoundexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/exception/WorkingCapitalNearBreachNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/workingcapitalloannearbreach/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createworkingcapitalnearbreachcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/handler/CreateWorkingCapitalNearBreachCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteworkingcapitalnearbreachcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/handler/DeleteWorkingCapitalNearBreachCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateworkingcapitalnearbreachcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/handler/UpdateWorkingCapitalNearBreachCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/workingcapitalloannearbreach/mapper/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalnearbreachmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/mapper/WorkingCapitalNearBreachMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/workingcapitalloannearbreach/repository/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalnearbreachrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/repository/WorkingCapitalNearBreachRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/workingcapitalloannearbreach/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalnearbreachreadplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/service/WorkingCapitalNearBreachReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalnearbreachreadplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/service/WorkingCapitalNearBreachReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalnearbreachwriteplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/service/WorkingCapitalNearBreachWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalnearbreachwriteplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/service/WorkingCapitalNearBreachWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/workingcapitalloannearbreach/validator/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalnearbreachparseandvalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloannearbreach/validator/WorkingCapitalNearBreachParseAndValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/workingcapitalloanproduct/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanproductconstants.go` | stub | Constants | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/WorkingCapitalLoanProductConstants.java` | Port exported Go constants & typed enums |

### `internal/portfolio/workingcapitalloanproduct/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanproductapiresource.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/api/WorkingCapitalLoanProductApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `workingcapitalloanproductapiresourceswagger.go` | stub | API Resource | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/api/WorkingCapitalLoanProductApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/workingcapitalloanproduct/data/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanproductconfigurableattributesdata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/data/WorkingCapitalLoanProductConfigurableAttributesData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanproductdata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/data/WorkingCapitalLoanProductData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalpaymentallocationdata.go` | stub | Data DTO | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/data/WorkingCapitalPaymentAllocationData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/workingcapitalloanproduct/domain/` (22 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalaccountingruletype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalAccountingRuleType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitaladvancedpaymentallocationsjsonparser.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalAdvancedPaymentAllocationsJsonParser.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitaladvancedpaymentallocationsvalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalAdvancedPaymentAllocationsValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalamortizationtype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalAmortizationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalbreachamountcalculationtype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalBreachAmountCalculationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalcreditallocationrequest.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalCreditAllocationRequest.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalcreditallocations.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalCreditAllocations.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalcreditallocationsjsonparser.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalCreditAllocationsJsonParser.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalcreditallocationsvalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalCreditAllocationsValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanbreachstarttype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanBreachStartType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloandelinquencystarttype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanDelinquencyStartType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanproduct.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanProduct.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanproductconfigurableattributes.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanProductConfigurableAttributes.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanproductcreditallocationrule.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanProductCreditAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanproductminmaxconstraints.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanProductMinMaxConstraints.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanproductpaymentallocationrule.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanProductPaymentAllocationRule.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanproductrelateddetail.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanProductRelatedDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanproductrelateddetails.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalLoanProductRelatedDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalpaymentallocationtransactiontype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalPaymentAllocationTransactionType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalpaymentallocationtype.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalPaymentAllocationType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalpaymentallocationtypelistconverter.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalPaymentAllocationTypeListConverter.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalpaymentamountcalculationstrategy.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/domain/WorkingCapitalPaymentAmountCalculationStrategy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/workingcapitalloanproduct/exception/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanproductcannotbedeletedexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/exception/WorkingCapitalLoanProductCannotBeDeletedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanproductduplicateexternalidexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/exception/WorkingCapitalLoanProductDuplicateExternalIdException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanproductduplicatenameexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/exception/WorkingCapitalLoanProductDuplicateNameException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanproductduplicateshortnameexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/exception/WorkingCapitalLoanProductDuplicateShortNameException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `workingcapitalloanproductnotfoundexception.go` | stub | Exception / Error | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/exception/WorkingCapitalLoanProductNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/workingcapitalloanproduct/handler/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createworkingcapitalloanproductcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/handler/CreateWorkingCapitalLoanProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteworkingcapitalloanproductcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/handler/DeleteWorkingCapitalLoanProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateworkingcapitalloanproductcommandhandler.go` | stub | Command Handler | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/handler/UpdateWorkingCapitalLoanProductCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/workingcapitalloanproduct/mapper/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanproductbasicdetailsmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/mapper/WorkingCapitalLoanProductBasicDetailsMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `workingcapitalloanproductmapper.go` | stub | Mapper | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/mapper/WorkingCapitalLoanProductMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/workingcapitalloanproduct/repository/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanproductpaymentallocationrulerepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/repository/WorkingCapitalLoanProductPaymentAllocationRuleRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `workingcapitalloanproductrepository.go` | stub | Domain / Repo | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/repository/WorkingCapitalLoanProductRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/workingcapitalloanproduct/serialization/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalamountscalevalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/serialization/WorkingCapitalAmountScaleValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalcreditallocationdatavalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/serialization/WorkingCapitalCreditAllocationDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitaldependentsettingsvalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/serialization/WorkingCapitalDependentSettingsValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalloanproductdatavalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/serialization/WorkingCapitalLoanProductDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `workingcapitalpaymentallocationdatavalidator.go` | stub | Validator / Serialization | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/serialization/WorkingCapitalPaymentAllocationDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/workingcapitalloanproduct/service/` (10 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `workingcapitalloanproductdelinquencybucketusagechecker.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalLoanProductDelinquencyBucketUsageChecker.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanproductreadbasicdetailsserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalLoanProductReadBasicDetailsServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanproductreadplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalLoanProductReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanproductreadplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalLoanProductReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanproducttoglaccountmappinghelper.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalLoanProductToGLAccountMappingHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanproductupdateutil.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalLoanProductUpdateUtil.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanproductwriteplatformservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalLoanProductWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalloanproductwriteplatformserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalLoanProductWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalproductaccountingmappingservice.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalProductAccountingMappingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `workingcapitalproductaccountingmappingserviceimpl.go` | stub | Service | `fineract-working-capital-loan/src/main/java/org/apache/fineract/portfolio/workingcapitalloanproduct/service/WorkingCapitalProductAccountingMappingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/store/postgres/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `db.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loanaccounts.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `loanproducts.sql.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `models.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |
| `store.go` | implemented | Store / sqlc | — (Go-native) | Implemented (maintain & expand to full Fineract parity) |

