# savings-shares

> **Deployable Microservice (skeleton)** · **Wave 3 — Deposits, Shares & Funds** · Default port: `:8080 (configurable via `ADDR`)`

Owns savings products & accounts (including overdraft, holds, dormancy, standing fees), fixed deposits, recurring deposits, interest rate charts, share products & accounts (dividends, purchases, redemptions), funds (`m_fund`), and savings COB business steps.

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 549 |
| Implemented Go files | 0 |
| Scaffold Go files (entrypoint placeholder) | 1 |
| Stub Go files (awaiting port) | 548 |
| SQL files (migrations + sqlc queries) | 0 |
| API resource files (planned) | 17 |
| Job / COB step files | 59 |
| Unique permission codes discovered | 4 |

## Source Fineract Modules Mapped Here

- fineract-savings (342 files + 10 Liquibase changelogs)
- fineract-shares (64 files)
- fineract-fund (15 files)
- fineract-provider / fineract-core (`portfolio/savings`, `portfolio/shareproducts`, `portfolio/shareaccounts`, `portfolio/interestratechart`, `cob/savings`)

## Folder Structure Summary

| Top Package / Folder | Go Files |
| --- | ---: |
| `cmd/` | 1 |
| `internal/cob/abstractaccountitemreader.go/` | 1 |
| `internal/cob/cobbusinessstep.go/` | 1 |
| `internal/cob/cobbusinessstepservice.go/` | 1 |
| `internal/cob/cobbusinessstepserviceimpl.go/` | 1 |
| `internal/cob/cobconstant.go/` | 1 |
| `internal/cob/savings/` | 34 |
| `internal/config/config.go/` | 1 |
| `internal/httpapi/server.go/` | 1 |
| `internal/portfolio/accountdetails/` | 11 |
| `internal/portfolio/accounts/` | 10 |
| `internal/portfolio/fund/` | 15 |
| `internal/portfolio/portfolioproducttype.go/` | 1 |
| `internal/portfolio/savings/` | 387 |
| `internal/portfolio/shareaccounts/` | 47 |
| `internal/portfolio/shareproducts/` | 34 |
| `internal/portfolio/transactionentrytype.go/` | 1 |
| `internal/store/postgres/` | 1 |

## Breakdown by Role / Layer

| Layer / Role | Files |
| --- | ---: |
| Domain / Repo | 108 |
| Command Handler | 104 |
| Service | 101 |
| Job / COB | 59 |
| Data DTO | 53 |
| API Resource | 39 |
| Exception / Error | 31 |
| Module / Utility | 18 |
| Mapper | 15 |
| Validator / Serialization | 14 |
| Wiring / DI | 3 |
| Config | 1 |
| Entrypoint | 1 |
| HTTP API | 1 |
| Store / sqlc | 1 |

## Dependencies

**Depends on:**
- `fineract-common` (JWT verification, validation, errors, money/date helpers).

**External / Cross-service integration:**
- PostgreSQL (`savings_shares` DB). Coordinates with `client-organisation`, `charges-pricing`, `accounting` (GL postings), `account-transfer` (source/destination savings accounts), and `notifications-events` (12 `savings/v1`, 7 `share/v1`, 1 `fixeddeposit/v1`, 1 `recurringdeposit/v1` Avro events).

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string (to be wired in `internal/config`). |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification. |
| `ADDR` | no | Listen address (default `:8080`). |

## Phased Porting Plan (Complete Before Writing Code)

- [ ] **1.** Wire `cmd/server/main.go`, `internal/config/config.go`, `internal/httpapi/server.go`, `internal/store/postgres/store.go`, and `sqlc.yaml`.
- [ ] **2.** Port Liquibase schema migrations for funds, interest rate charts, savings products/accounts/transactions/charges/holds, fixed & recurring deposits, GSIM accounts, share products/accounts/transactions/dividends.
- [ ] **3.** Create `db/queries/*.sql` and run `sqlc generate`.
- [ ] **4.** Port `portfolio/fund` (smallest slice, quick win).
- [ ] **5.** Port `portfolio/interestratechart` (slabs, incentives, amount/period ranges).
- [ ] **6.** Port `portfolio/savings` core: products, accounts, lifecycle (submit/approve/activate/reject/withdraw/close/dormancy), deposits/withdrawals/undo/holds/release/liens, exact daily/average-balance interest calculation & compounding/posting, overdraft, GSIM.
- [ ] **7.** Port fixed deposit & recurring deposit products/accounts (maturity rules, pre-closure penalty interest, rollover/on-closure instructions).
- [ ] **8.** Port `portfolio/shareproducts` and `portfolio/shareaccounts` (market prices, purchase/approve/reject/redeem, dividend initiation & posting jobs).
- [ ] **9.** Port `internal/cob/savings/*` business steps & emit Avro events (`savings/v1`, `share/v1`, `fixeddeposit/v1`, `recurringdeposit/v1`).
- [ ] **10.** Add golden-file interest calculation tests matching Java Fineract output across daily balance, average daily balance, monthly/quarterly/annual compounding, and leap years.

## HTTP API Endpoints

### Fineract API Resources to Port (`@Path` extracted from Java)

| Go File | Java Source | `@Path` annotations |
| --- | --- | --- |
| `internal/portfolio/accounts/api/accountsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/api/AccountsApiResource.java` | `/v1/accounts/{type}`, `template`, `{accountId}`, `downloadtemplate`, `uploadtemplate` |
| `internal/portfolio/fund/api/fundsapiresource.go` | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/api/FundsApiResource.java` | `/v1/funds`, `{fundId}` |
| `internal/portfolio/savings/api/depositaccountonholdfundtransactionsapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/DepositAccountOnHoldFundTransactionsApiResource.java` | `/v1/savingsaccounts/{savingsId}/onholdtransactions` |
| `internal/portfolio/savings/api/fixeddepositaccountsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositAccountsApiResource.java` | `/v1/fixeddepositaccounts`, `template`, `{accountId}`, `calculate-fd-interest`, `{accountId}/template`, `downloadtemplate` (+3 more) |
| `internal/portfolio/savings/api/fixeddepositaccounttransactionsapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositAccountTransactionsApiResource.java` | `/v1/fixeddepositaccounts/{fixedDepositAccountId}/transactions`, `template`, `{transactionId}` |
| `internal/portfolio/savings/api/fixeddepositproductsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositProductsApiResource.java` | `/v1/fixeddepositproducts`, `{productId}`, `template` |
| `internal/portfolio/savings/api/internalsavingsaccountinformationapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/InternalSavingsAccountInformationApiResource.java` | `/v1/internal/savingsaccounts`, `status/{statusId}`, `{accountId}/status/{statusId}` |
| `internal/portfolio/savings/api/recurringdepositaccountsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositAccountsApiResource.java` | `/v1/recurringdepositaccounts`, `template`, `{accountId}`, `{accountId}/template`, `downloadtemplate`, `uploadtemplate` (+2 more) |
| `internal/portfolio/savings/api/recurringdepositaccounttransactionsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositAccountTransactionsApiResource.java` | `/v1/recurringdepositaccounts/{recurringDepositAccountId}/transactions`, `template`, `{transactionId}` |
| `internal/portfolio/savings/api/recurringdepositproductsapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositProductsApiResource.java` | `/v1/recurringdepositproducts`, `{productId}`, `template` |
| `internal/portfolio/savings/api/savingsaccountchargesapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountChargesApiResource.java` | `/v1/savingsaccounts/{savingsAccountId}/charges`, `template`, `{savingsAccountChargeId}` |
| `internal/portfolio/savings/api/savingsaccountsapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountsApiResource.java` | `/v1/savingsaccounts`, `template`, `/gsim`, `{accountId}`, `/external-id/{externalId}`, `/gsim/{parentAccountId}` (+5 more) |
| `internal/portfolio/savings/api/savingsaccounttransactionsapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountTransactionsApiResource.java` | `/v1/savingsaccounts`, `{savingsId}/transactions/template`, `external-id/{savingsExternalId}/transactions/template`, `{savingsId}/transactions/{transactionId}`, `external-id/{savingsExternalId}/transactions/{transactionId}`, `{savingsId}/transactions/external-id/{transactionExternalId}` (+7 more) |
| `internal/portfolio/savings/api/savingsproductsapiresource.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsProductsApiResource.java` | `/v1/savingsproducts`, `{productId}`, `template` |
| `internal/portfolio/savings/api/v2/fixeddepositaccountsv2apiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/v2/FixedDepositAccountsV2ApiResource.java` | `/v2/fixeddepositaccounts` |
| `internal/portfolio/savings/api/v2/recurringdepositaccountsv2apiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/v2/RecurringDepositAccountsV2ApiResource.java` | `/v2/recurringdepositaccounts` |
| `internal/portfolio/shareproducts/api/sharedividendapiresource.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/api/ShareDividendApiResource.java` | `/v1/shareproduct/{productId}/dividend`, `{dividendId}` |

## Database Tables & Migrations

### Fineract Liquibase Tables to Review / Port (30 matched)

`m_deposit_account_on_hold_transaction`, `m_deposit_account_recurring_detail`, `m_deposit_account_term_and_preclosure`, `m_deposit_product_interest_rate_chart`, `m_deposit_product_recurring_detail`, `m_deposit_product_term_and_preclosure`, `m_fund`, `m_interest_incentives`, `m_interest_rate_chart`, `m_savings_account`, `m_savings_account_charge`, `m_savings_account_charge_paid_by`, `m_savings_account_interest_rate_chart`, `m_savings_account_interest_rate_slab`, `m_savings_account_locks`, `m_savings_account_transaction`, `m_savings_account_transaction_tax_details`, `m_savings_interest_incentives`, `m_savings_officer_assignment_history`, `m_savings_product`, `m_savings_product_charge`, `m_share_account`, `m_share_account_charge`, `m_share_account_charge_paid_by`, `m_share_account_dividend_details`, `m_share_account_transactions`, `m_share_product`, `m_share_product_charge`, `m_share_product_dividend_pay_out`, `m_share_product_market_price`

## Permissions Discovered (4)

`APPROVE_DIVIDEND`, `CREATE_DIVIDEND`, `DELETE_DIVIDEND`, `UPDATE_DEPOSIT_AMOUNT`

## Background Jobs & COB Business Steps (59)

| Go File | Java Source |
| --- | --- |
| `internal/cob/abstractaccountitemreader.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/AbstractAccountItemReader.java` |
| `internal/cob/cobbusinessstep.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStep.java` |
| `internal/cob/cobbusinessstepservice.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepService.java` |
| `internal/cob/cobbusinessstepserviceimpl.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepServiceImpl.java` |
| `internal/cob/cobconstant.go` | `fineract-cob/src/main/java/org/apache/fineract/cob/COBConstant.java` |
| `internal/cob/savings/abstractsavingsitemwriter.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/AbstractSavingsItemWriter.java` |
| `internal/cob/savings/addaccrualforsavingsbusinessstep.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/AddAccrualForSavingsBusinessStep.java` |
| `internal/cob/savings/applyannualfeeforsavingsbusinessstep.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/ApplyAnnualFeeForSavingsBusinessStep.java` |
| `internal/cob/savings/applysavingslocktasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/ApplySavingsLockTasklet.java` |
| `internal/cob/savings/inlinecobsavingsitemreader.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/InlineCOBSavingsItemReader.java` |
| `internal/cob/savings/inlinecobsavingsitemwriter.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/InlineCOBSavingsItemWriter.java` |
| `internal/cob/savings/inlinesavingscobexecutorserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/InlineSavingsCOBExecutorServiceImpl.java` |
| `internal/cob/savings/payduesavingschargesbusinessstep.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/PayDueSavingsChargesBusinessStep.java` |
| `internal/cob/savings/postinterestforsavingsbusinessstep.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/PostInterestForSavingsBusinessStep.java` |
| `internal/cob/savings/resolvesavingscobcustomjobparameterstasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/ResolveSavingsCOBCustomJobParametersTasklet.java` |
| `internal/cob/savings/retrievesavingsidservice.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/RetrieveSavingsIdService.java` |
| `internal/cob/savings/retrievesavingsidserviceimpl.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/RetrieveSavingsIdServiceImpl.java` |
| `internal/cob/savings/savingsaccountlock.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsAccountLock.java` |
| `internal/cob/savings/savingsaccountlockserviceimpl.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsAccountLockServiceImpl.java` |
| `internal/cob/savings/savingsaccountsstayedlockedbusinessevent.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsAccountsStayedLockedBusinessEvent.java` |
| `internal/cob/savings/savingsaccountsstayedlockeddata.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsAccountsStayedLockedData.java` |
| `internal/cob/savings/savingscobbusinessstep.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsCOBBusinessStep.java` |
| `internal/cob/savings/savingscobconstant.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsCOBConstant.java` |
| `internal/cob/savings/savingscobmanagerconfiguration.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsCOBManagerConfiguration.java` |
| `internal/cob/savings/savingscobpartitioner.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsCOBPartitioner.java` |
| `internal/cob/savings/savingscobworkerconfiguration.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsCOBWorkerConfiguration.java` |
| `internal/cob/savings/savingsdormancyservice.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsDormancyService.java` |
| `internal/cob/savings/savingsdormancyserviceimpl.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsDormancyServiceImpl.java` |
| `internal/cob/savings/savingsinlinecobconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsInlineCOBConfig.java` |
| `internal/cob/savings/savingsitemreader.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsItemReader.java` |
| `internal/cob/savings/savingsitemwriter.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsItemWriter.java` |
| `internal/cob/savings/savingslockcannotbeappliedexception.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsLockCannotBeAppliedException.java` |
| `internal/cob/savings/savingslockingconfiguration.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsLockingConfiguration.java` |
| `internal/cob/savings/savingslockingserviceimpl.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsLockingServiceImpl.java` |
| `internal/cob/savings/savingsreadexception.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsReadException.java` |
| `internal/cob/savings/stayedlockedsavingstasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/StayedLockedSavingsTasklet.java` |
| `internal/cob/savings/unlockprocessedsavingstasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/UnlockProcessedSavingsTasklet.java` |
| `internal/cob/savings/updatedepositmaturitydetailsbusinessstep.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/UpdateDepositMaturityDetailsBusinessStep.java` |
| `internal/cob/savings/updatesavingsdormantstatusbusinessstep.go` | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/UpdateSavingsDormantStatusBusinessStep.java` |
| `internal/portfolio/savings/jobs/addaccrualtransactionforsavings/addaccrualtransactionforsavingsconfig.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/addaccrualtransactionforsavings/AddAccrualTransactionForSavingsConfig.java` |
| `internal/portfolio/savings/jobs/addaccrualtransactionforsavings/addaccrualtransactionforsavingstasklet.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/addaccrualtransactionforsavings/AddAccrualTransactionForSavingsTasklet.java` |
| `internal/portfolio/savings/jobs/applyannualfeeforsavings/applyannualfeeforsavingsconfig.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/applyannualfeeforsavings/ApplyAnnualFeeForSavingsConfig.java` |
| `internal/portfolio/savings/jobs/applyannualfeeforsavings/applyannualfeeforsavingstasklet.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/applyannualfeeforsavings/ApplyAnnualFeeForSavingsTasklet.java` |
| `internal/portfolio/savings/jobs/generateadhocclientschhedule/generateadhocclientscheduleconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/generateadhocclientschhedule/GenerateAdhocClientScheduleConfig.java` |
| `internal/portfolio/savings/jobs/generateadhocclientschhedule/generateadhocclientscheduletasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/generateadhocclientschhedule/GenerateAdhocClientScheduleTasklet.java` |
| `internal/portfolio/savings/jobs/generaterdschedule/generaterdscheduleconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/generaterdschedule/GenerateRdScheduleConfig.java` |
| `internal/portfolio/savings/jobs/generaterdschedule/generaterdscheduletasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/generaterdschedule/GenerateRdScheduleTasklet.java` |
| `internal/portfolio/savings/jobs/payduesavingscharges/payduesavingschargesconfig.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/payduesavingscharges/PayDueSavingsChargesConfig.java` |
| `internal/portfolio/savings/jobs/payduesavingscharges/payduesavingschargestasklet.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/payduesavingscharges/PayDueSavingsChargesTasklet.java` |
| `internal/portfolio/savings/jobs/postinterestforsavings/postinterestforsavingconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/postinterestforsavings/PostInterestForSavingConfig.java` |
| `internal/portfolio/savings/jobs/postinterestforsavings/postinterestforsavingtasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/postinterestforsavings/PostInterestForSavingTasklet.java` |
| `internal/portfolio/savings/jobs/transferinteresttosavings/transferinteresttosavingsconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/transferinteresttosavings/TransferInterestToSavingsConfig.java` |
| `internal/portfolio/savings/jobs/transferinteresttosavings/transferinteresttosavingstasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/transferinteresttosavings/TransferInterestToSavingsTasklet.java` |
| `internal/portfolio/savings/jobs/updatedepositsaccountmaturitydetails/updatedepositsaccountmaturitydetailsconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/updatedepositsaccountmaturitydetails/UpdateDepositsAccountMaturityDetailsConfig.java` |
| `internal/portfolio/savings/jobs/updatedepositsaccountmaturitydetails/updatedepositsaccountmaturitydetailstasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/updatedepositsaccountmaturitydetails/UpdateDepositsAccountMaturityDetailsTasklet.java` |
| `internal/portfolio/savings/jobs/updatesavingsdormantaccounts/updatesavingsdormantaccountsconfig.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/updatesavingsdormantaccounts/UpdateSavingsDormantAccountsConfig.java` |
| `internal/portfolio/savings/jobs/updatesavingsdormantaccounts/updatesavingsdormantaccountstasklet.go` | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/updatesavingsdormantaccounts/UpdateSavingsDormantAccountsTasklet.java` |
| `internal/portfolio/shareaccounts/jobs/postdividentsforshares/postdividentsforsharesconfig.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/jobs/postdividentsforshares/PostDividentsForSharesConfig.java` |
| `internal/portfolio/shareaccounts/jobs/postdividentsforshares/postdividentsforsharestasklet.go` | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/jobs/postdividentsforshares/PostDividentsForSharesTasklet.java` |

## Notes & Scope Guidance

Currently a complete skeleton (0 implemented domain files). Note: `m_fund` is also referenced minimally by `loan` (`001_init.sql`); establish `savings-shares` as canonical writer and replicate/sync or query via API.

## Build & Verification Commands (once implemented)

```sh
sqlc generate && sqlc vet
go vet ./...
go build ./...
go test ./...
```

## Complete File-by-File Plan (549 Go files)

Every `.go` file in this module, its mapped Fineract Java source file(s), current status, role, and what needs to be done.

### `cmd/server/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `main.go` | scaffold | Entrypoint | — (Go-native) | Wire DB pool, config, routes, graceful shutdown |

### `internal/cob/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractaccountitemreader.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/AbstractAccountItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstep.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstepservice.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobbusinessstepserviceimpl.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBBusinessStepServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `cobconstant.go` | stub | Job / COB | `fineract-cob/src/main/java/org/apache/fineract/cob/COBConstant.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/cob/savings/` (34 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `abstractsavingsitemwriter.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/AbstractSavingsItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `addaccrualforsavingsbusinessstep.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/AddAccrualForSavingsBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `applyannualfeeforsavingsbusinessstep.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/ApplyAnnualFeeForSavingsBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `applysavingslocktasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/ApplySavingsLockTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinecobsavingsitemreader.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/InlineCOBSavingsItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinecobsavingsitemwriter.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/InlineCOBSavingsItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `inlinesavingscobexecutorserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/InlineSavingsCOBExecutorServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `payduesavingschargesbusinessstep.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/PayDueSavingsChargesBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `postinterestforsavingsbusinessstep.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/PostInterestForSavingsBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `resolvesavingscobcustomjobparameterstasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/ResolveSavingsCOBCustomJobParametersTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retrievesavingsidservice.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/RetrieveSavingsIdService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `retrievesavingsidserviceimpl.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/RetrieveSavingsIdServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsaccountlock.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsAccountLock.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsaccountlockserviceimpl.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsAccountLockServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsaccountsstayedlockedbusinessevent.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsAccountsStayedLockedBusinessEvent.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsaccountsstayedlockeddata.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsAccountsStayedLockedData.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingscobbusinessstep.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsCOBBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingscobconstant.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsCOBConstant.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingscobmanagerconfiguration.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsCOBManagerConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingscobpartitioner.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsCOBPartitioner.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingscobworkerconfiguration.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsCOBWorkerConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsdormancyservice.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsDormancyService.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsdormancyserviceimpl.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsDormancyServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsinlinecobconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsInlineCOBConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsitemreader.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsItemReader.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsitemwriter.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsItemWriter.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingslockcannotbeappliedexception.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsLockCannotBeAppliedException.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingslockingconfiguration.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsLockingConfiguration.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingslockingserviceimpl.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/SavingsLockingServiceImpl.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `savingsreadexception.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/SavingsReadException.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `stayedlockedsavingstasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/StayedLockedSavingsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `unlockprocessedsavingstasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/cob/savings/UnlockProcessedSavingsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updatedepositmaturitydetailsbusinessstep.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/UpdateDepositMaturityDetailsBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updatesavingsdormantstatusbusinessstep.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/cob/savings/UpdateSavingsDormantStatusBusinessStep.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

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

### `internal/portfolio/accountdetails/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountsummarycollectiondata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accountdetails/data/AccountSummaryCollectionData.java` | Port response/template struct with `encoding/json` tags |
| `guarantoraccountsummarydata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accountdetails/data/GuarantorAccountSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `loanaccountsummarydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/accountdetails/data/LoanAccountSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountsummarydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/accountdetails/data/SavingsAccountSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `savingssummarycustom.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/accountdetails/data/SavingsSummaryCustom.java` | Port response/template struct with `encoding/json` tags |
| `shareaccountsummarydata.go` | stub | Data DTO | `fineract-shares/src/main/java/org/apache/fineract/portfolio/accountdetails/data/ShareAccountSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `workingcapitalloanaccountsummarydata.go` | stub | Data DTO | `fineract-loan/src/main/java/org/apache/fineract/portfolio/accountdetails/data/WorkingCapitalLoanAccountSummaryData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/accountdetails/domain/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accounttype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/accountdetails/domain/AccountType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/accountdetails/service/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountdetailsreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accountdetails/service/AccountDetailsReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountdetailsreadplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accountdetails/service/AccountDetailsReadPlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `accountenumerations.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/accountdetails/service/AccountEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/accounts/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/api/AccountsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `accountsapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/api/AccountsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/accounts/constants/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountsapiconstants.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/constants/AccountsApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `shareaccountapiconstants.go` | stub | API Resource | `fineract-shares/src/main/java/org/apache/fineract/portfolio/accounts/constants/ShareAccountApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/accounts/data/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/data/AccountData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/accounts/data/request/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountchargesrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/data/request/AccountChargesRequest.java` | Port response/template struct with `encoding/json` tags |
| `accountrequest.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/data/request/AccountRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/accounts/exceptions/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareaccountnotfoundexception.go` | stub | Exception / Error | `fineract-shares/src/main/java/org/apache/fineract/portfolio/accounts/exceptions/ShareAccountNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/accounts/service/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accountreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/service/AccountReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `accountscommandsservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/accounts/service/AccountsCommandsService.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/fund/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fundsapiresource.go` | stub | API Resource | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/api/FundsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fundsapiresourceswagger.go` | stub | API Resource | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/api/FundsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/fund/data/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `funddata.go` | stub | Data DTO | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/data/FundData.java` | Port response/template struct with `encoding/json` tags |
| `fundrequest.go` | stub | Data DTO | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/data/FundRequest.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/fund/domain/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fund.go` | stub | Domain / Repo | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/domain/Fund.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fundrepository.go` | stub | Domain / Repo | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/domain/FundRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/fund/exception/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fundnotfoundexception.go` | stub | Exception / Error | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/exception/FundNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/fund/handler/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `createfundcommandhandler.go` | stub | Command Handler | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/handler/CreateFundCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatefundcommandhandler.go` | stub | Command Handler | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/handler/UpdateFundCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/fund/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fundcommandfromapijsondeserializer.go` | stub | Validator / Serialization | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/serialization/FundCommandFromApiJsonDeserializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/fund/service/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fundreadplatformservice.go` | stub | Service | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/service/FundReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fundreadplatformserviceimpl.go` | stub | Service | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/service/FundReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fundwriteplatformservice.go` | stub | Service | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/service/FundWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fundwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/service/FundWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/fund/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `fundconfiguration.go` | stub | Wiring / DI | `fineract-fund/src/main/java/org/apache/fineract/portfolio/fund/starter/FundConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/savings/` (16 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `depositaccountonclosuretype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/DepositAccountOnClosureType.java` | Translate Java class logic to idiomatic Go |
| `depositaccountonholdtransactiontype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/DepositAccountOnHoldTransactionType.java` | Translate Java class logic to idiomatic Go |
| `depositaccounttype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/DepositAccountType.java` | Translate Java class logic to idiomatic Go |
| `depositaccountutils.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/DepositAccountUtils.java` | Translate Java class logic to idiomatic Go |
| `depositsapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/DepositsApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `preclosurepenalinterestontype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/PreClosurePenalInterestOnType.java` | Translate Java class logic to idiomatic Go |
| `recurringdeposittype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/RecurringDepositType.java` | Translate Java class logic to idiomatic Go |
| `savingsaccounttransactiontype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/SavingsAccountTransactionType.java` | Translate Java class logic to idiomatic Go |
| `savingsapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/SavingsApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingscompoundinginterestperiodtype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/SavingsCompoundingInterestPeriodType.java` | Translate Java class logic to idiomatic Go |
| `savingsinterestcalculationdaysinyeartype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/SavingsInterestCalculationDaysInYearType.java` | Translate Java class logic to idiomatic Go |
| `savingsinterestcalculationtype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/SavingsInterestCalculationType.java` | Translate Java class logic to idiomatic Go |
| `savingsperiodfrequencytype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/SavingsPeriodFrequencyType.java` | Translate Java class logic to idiomatic Go |
| `savingspostinginterestperiodtype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/SavingsPostingInterestPeriodType.java` | Translate Java class logic to idiomatic Go |
| `savingstransactionbooleanvalues.go` | stub | Module / Utility | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/SavingsTransactionBooleanValues.java` | Translate Java class logic to idiomatic Go |
| `savingswithdrawalfeestype.go` | stub | Module / Utility | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/SavingsWithdrawalFeesType.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/savings/api/` (24 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `depositaccountonholdfundtransactionsapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/DepositAccountOnHoldFundTransactionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `depositaccountonholdfundtransactionsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/DepositAccountOnHoldFundTransactionsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fixeddepositaccountsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositAccountsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fixeddepositaccountsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositAccountsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fixeddepositaccounttransactionsapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositAccountTransactionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fixeddepositaccounttransactionsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositAccountTransactionsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fixeddepositproductsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositProductsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fixeddepositproductsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/FixedDepositProductsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `internalsavingsaccountinformationapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/InternalSavingsAccountInformationApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `recurringdepositaccountsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositAccountsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `recurringdepositaccountsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositAccountsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `recurringdepositaccounttransactionsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositAccountTransactionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `recurringdepositaccounttransactionsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositAccountTransactionsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `recurringdepositproductsapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositProductsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `recurringdepositproductsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/RecurringDepositProductsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsaccountchargesapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountChargesApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsaccountchargesapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountChargesApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsaccountsapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsaccountsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsaccounttransactionsapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountTransactionsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsaccounttransactionsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsAccountTransactionsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsapisetconstants.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsApiSetConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsproductsapiresource.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsProductsApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `savingsproductsapiresourceswagger.go` | stub | API Resource | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/api/SavingsProductsApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/savings/api/v2/` (4 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `depositaccountsv2api.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/v2/DepositAccountsV2Api.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `depositaccountsv2apidelegate.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/v2/DepositAccountsV2ApiDelegate.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `fixeddepositaccountsv2apiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/v2/FixedDepositAccountsV2ApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `recurringdepositaccountsv2apiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/api/v2/RecurringDepositAccountsV2ApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/savings/data/` (40 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `closingofsavingsaccounts.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/ClosingOfSavingsAccounts.java` | Port response/template struct with `encoding/json` tags |
| `depositaccountdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositAccountData.java` | Port response/template struct with `encoding/json` tags |
| `depositaccountdatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositAccountDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `depositaccountinterestincentivedata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositAccountInterestIncentiveData.java` | Port response/template struct with `encoding/json` tags |
| `depositaccountinterestratechartdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositAccountInterestRateChartData.java` | Port response/template struct with `encoding/json` tags |
| `depositaccountinterestratechartslabdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositAccountInterestRateChartSlabData.java` | Port response/template struct with `encoding/json` tags |
| `depositaccountonholdtransactiondata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositAccountOnHoldTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `depositaccounttransactiondatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositAccountTransactionDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `depositproductdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositProductData.java` | Port response/template struct with `encoding/json` tags |
| `depositproductdatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/DepositProductDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `fixeddepositaccountdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/FixedDepositAccountData.java` | Port response/template struct with `encoding/json` tags |
| `fixeddepositproductdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/FixedDepositProductData.java` | Port response/template struct with `encoding/json` tags |
| `groupsavingsindividualmonitoringaccountdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/GroupSavingsIndividualMonitoringAccountData.java` | Port response/template struct with `encoding/json` tags |
| `gsimcontainer.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/GSIMContainer.java` | Port response/template struct with `encoding/json` tags |
| `recurringdepositaccountdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/RecurringDepositAccountData.java` | Port response/template struct with `encoding/json` tags |
| `recurringdepositproductdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/RecurringDepositProductData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountannualfeedata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountAnnualFeeData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountapplicationtimelinedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountApplicationTimelineData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountchargedata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountChargeData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountchargedatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountChargeDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccountconstant.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountConstant.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountdatadto.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountDataDTO.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountdatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccountstatusenumdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountStatusEnumData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountsubstatusenumdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountSubStatusEnumData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccountsummarydata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountSummaryData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccounttransactiondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccounttransactiondatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountTransactionDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccounttransactiondto.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountTransactionDTO.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccounttransactionenumdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountTransactionEnumData.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccounttransactiontoupdatesummary.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccountTransactionToUpdateSummary.java` | Port response/template struct with `encoding/json` tags |
| `savingsaccrualdata.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsAccrualData.java` | Port response/template struct with `encoding/json` tags |
| `savingsactivation.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsActivation.java` | Port response/template struct with `encoding/json` tags |
| `savingsapproval.go` | stub | Data DTO | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsApproval.java` | Port response/template struct with `encoding/json` tags |
| `savingschargetransactiondata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsChargeTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `savingsproductaccountingdatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsProductAccountingDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsproductdata.go` | stub | Data DTO | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsProductData.java` | Port response/template struct with `encoding/json` tags |
| `savingsproductdatavalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsProductDataValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsproductvalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/data/SavingsProductValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/savings/domain/` (64 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `depositaccountassembler.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountdomainservice.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountDomainService.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountdomainservicejpa.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountDomainServiceJpa.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountinterestincentive.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountInterestIncentive.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountinterestincentives.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountInterestIncentives.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountinterestratechart.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountInterestRateChart.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountinterestratechartslabs.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountInterestRateChartSlabs.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountonholdtransaction.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountOnHoldTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountonholdtransactionrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountOnHoldTransactionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccountrecurringdetail.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountRecurringDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositaccounttermandpreclosure.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositAccountTermAndPreClosure.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositpreclosuredetail.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositPreClosureDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositproductamountdetails.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositProductAmountDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositproductassembler.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositProductAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositproductrecurringdetail.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositProductRecurringDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositproducttermandpreclosure.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositProductTermAndPreClosure.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositrecurringdetail.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositRecurringDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `deposittermdetail.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/DepositTermDetail.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fixeddepositaccount.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/FixedDepositAccount.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fixeddepositaccountrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/FixedDepositAccountRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fixeddepositproduct.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/FixedDepositProduct.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `fixeddepositproductrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/FixedDepositProductRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `groupsavingsindividualmonitoring.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/GroupSavingsIndividualMonitoring.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `gsimrepositoy.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/GSIMRepositoy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `idepositaccounttype.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/IDepositAccountType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recurringdepositaccount.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/RecurringDepositAccount.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recurringdepositaccountrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/RecurringDepositAccountRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recurringdepositproduct.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/RecurringDepositProduct.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recurringdepositproductrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/RecurringDepositProductRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `recurringdepositscheduleinstallment.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/RecurringDepositScheduleInstallment.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccount.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccount.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountassembler.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountcharge.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountchargeassembler.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountChargeAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountchargepaidby.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountChargePaidBy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountchargerepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountChargeRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountchargerepositorywrapper.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountChargeRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountchargespaidbydata.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountChargesPaidByData.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountdomainservicejpa.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountDomainServiceJpa.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountinterestcalculator.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountInterestCalculator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountlockperiodcalculator.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountLockPeriodCalculator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountpivotsummarytotals.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountPivotSummaryTotals.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountrepositorywrapper.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountstatustype.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountsubstatusenum.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountSubStatusEnum.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountsummary.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountSummary.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccountsummarytotals.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountSummaryTotals.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransaction.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactioncomparator.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountTransactionComparator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactiondatacomparator.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountTransactionDataComparator.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactiondatasummarywrapper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountTransactionDataSummaryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactionreplacement.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountTransactionReplacement.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactionrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountTransactionRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactionsummarywrapper.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountTransactionSummaryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactiontaxdetails.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsAccountTransactionTaxDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsevent.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsEvent.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingshelper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsHelper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsinterestcalculationutil.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsInterestCalculationUtil.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsofficerassignmenthistory.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsOfficerAssignmentHistory.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsproduct.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsProduct.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsproductassembler.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsProductAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsproductchargeassembler.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsProductChargeAssembler.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsproductrepository.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/domain/SavingsProductRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/savings/domain/interest/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `annualcompoundingperiod.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/AnnualCompoundingPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `biannualcompoundingperiod.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/BiAnnualCompoundingPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `compoundingperiod.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/CompoundingPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `compoundinteresthelper.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/CompoundInterestHelper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `compoundinterestvalues.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/CompoundInterestValues.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `dailycompoundingperiod.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/DailyCompoundingPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `endofdaybalance.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/EndOfDayBalance.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `monthlycompoundingperiod.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/MonthlyCompoundingPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `postingperiod.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/PostingPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `quarterlycompoundingperiod.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/QuarterlyCompoundingPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccounttransactiondetailsforpostingperiod.go` | stub | Domain / Repo | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/domain/interest/SavingsAccountTransactionDetailsForPostingPeriod.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/savings/exception/` (26 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `depositaccountapplicationdateexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/DepositAccountApplicationDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `depositaccountinterestratechartnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/DepositAccountInterestRateChartNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `depositaccountnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/DepositAccountNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `depositaccounttransactionnotallowedexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/DepositAccountTransactionNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `fixeddepositproductnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/FixedDepositProductNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `gsimaccountnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/GSIMAccountNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `insufficientaccountbalanceexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/InsufficientAccountBalanceException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `postinterestasondateexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/PostInterestAsOnDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `postinterestclosingdateexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/PostInterestClosingDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `recurringdepositproductnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/RecurringDepositProductNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccountblockedexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsAccountBlockedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccountclosingnotallowedexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsAccountClosingNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccountcreditsblockedexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsAccountCreditsBlockedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccountdebitsblockedexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsAccountDebitsBlockedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccountnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsAccountNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccounttransactionalreadyreversedexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsAccountTransactionAlreadyReversedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsaccounttransactionnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsAccountTransactionNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsactivitypriortoclienttransferexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsActivityPriorToClientTransferException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsofficerassignmentdateexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsOfficerAssignmentDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsofficerassignmentexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsOfficerAssignmentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsofficerunassignmentdateexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsOfficerUnassignmentDateException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsofficerunassignmentexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsOfficerUnassignmentException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingsproductnotfoundexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsProductNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `savingstransfertransactionscannotbeundoneexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/SavingsTransferTransactionsCannotBeUndoneException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `transactionbeforepivotdatenotallowed.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/TransactionBeforePivotDateNotAllowed.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `transactionupdatenotallowedexception.go` | stub | Exception / Error | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/exception/TransactionUpdateNotAllowedException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/savings/handler/` (86 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activatefixeddepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/ActivateFixedDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `activaterecurringdepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/ActivateRecurringDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `activatesavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/ActivateSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `addsavingsaccountchargecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/AddSavingsAccountChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `applyannualfeesavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/ApplyAnnualFeeSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `blockcreditstosavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/BlockCreditsToSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `blockdebitsfromsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/BlockDebitsFromSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `blocksavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/BlockSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `calculateinterestfixeddepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/CalculateInterestFixedDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `calculateinterestrecurringdepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/CalculateInterestRecurringDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `calculateinterestsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/CalculateInterestSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `closefixeddepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/CloseFixedDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `closegsimcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/CloseGSIMCommandHandler.java` | Implement permission check & dispatch to write service |
| `closerecurringdepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/CloseRecurringDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `closesavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/CloseSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `createfixeddepositproductcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/CreateFixedDepositProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `createrecurringdepositproductcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/CreateRecurringDepositProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `createsavingsproductcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/CreateSavingsProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletefixeddepositproductcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/DeleteFixedDepositProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleterecurringdepositproductcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/DeleteRecurringDepositProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletesavingsaccountchargecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/DeleteSavingsAccountChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `deletesavingsproductcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/DeleteSavingsProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `depositsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/DepositSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddepositaccountapplicationapprovalcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositAccountApplicationApprovalCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddepositaccountapplicationapprovalundocommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositAccountApplicationApprovalUndoCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddepositaccountapplicationdeletioncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositAccountApplicationDeletionCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddepositaccountapplicationmodificationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositAccountApplicationModificationCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddepositaccountapplicationrejectedcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositAccountApplicationRejectedCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddepositaccountapplicationsubmittalcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositAccountApplicationSubmittalCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddepositaccountapplicationwithdrawnbyapplicantcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositAccountApplicationWithdrawnByApplicantCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddepositaccountdepositcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositAccountDepositCommandHandler.java` | Implement permission check & dispatch to write service |
| `fixeddeposittransactionadjustmentcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/FixedDepositTransactionAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `forcewithdrawalsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/ForceWithdrawalSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `gsimaccountactivationcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/GSIMAccountActivationCommandHandler.java` | Implement permission check & dispatch to write service |
| `gsimapplicationapprovalcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/GSIMApplicationApprovalCommandHandler.java` | Implement permission check & dispatch to write service |
| `gsimapplicationmodificationcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/GSIMApplicationModificationCommandHandler.java` | Implement permission check & dispatch to write service |
| `gsimapplicationrejectionhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/GSIMApplicationRejectionHandler.java` | Implement permission check & dispatch to write service |
| `gsimapplicationsubmittalcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/GSIMApplicationSubmittalCommandHandler.java` | Implement permission check & dispatch to write service |
| `gsimdepositcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/GSIMDepositCommandHandler.java` | Implement permission check & dispatch to write service |
| `gsimundoapprovalcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/GSIMUndoApprovalCommandHandler.java` | Implement permission check & dispatch to write service |
| `holdamountsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/HoldAmountSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `inactivatesavingsaccountchargecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/InactivateSavingsAccountChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `paysavingsaccountchargecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/PaySavingsAccountChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `postinterestfixeddepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/PostInterestFixedDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `postinterestrecurringdepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/PostInterestRecurringDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `postinterestsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/PostInterestSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `postsavingsaccountinterestasondatecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/PostSavingsAccountInterestAsOnDateCommandHandler.java` | Implement permission check & dispatch to write service |
| `prematureclosefixeddepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/PrematureCloseFixedDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `prematurecloserecurringdepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/PrematureCloseRecurringDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountapplicationapprovalcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountApplicationApprovalCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountapplicationapprovalundocommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountApplicationApprovalUndoCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountapplicationdeletioncommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountApplicationDeletionCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountapplicationmodificationcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountApplicationModificationCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountapplicationrejectedcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountApplicationRejectedCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountapplicationsubmittalcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountApplicationSubmittalCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountapplicationwithdrawnbyapplicantcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountApplicationWithdrawnByApplicantCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountdepositcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountDepositCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdepositaccountupdatedepositamountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositAccountUpdateDepositAmountCommandHandler.java` | Implement permission check & dispatch to write service |
| `recurringdeposittransactionadjustmentcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/RecurringDepositTransactionAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `releaseamountsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/ReleaseAmountSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `removesavingsofficercommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/RemoveSavingsOfficerCommandHandler.java` | Implement permission check & dispatch to write service |
| `reversetransactionsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/ReverseTransactionSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `savingsaccountapplicationapprovalcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/SavingsAccountApplicationApprovalCommandHandler.java` | Implement permission check & dispatch to write service |
| `savingsaccountapplicationapprovalundocommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/SavingsAccountApplicationApprovalUndoCommandHandler.java` | Implement permission check & dispatch to write service |
| `savingsaccountapplicationdeletioncommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/SavingsAccountApplicationDeletionCommandHandler.java` | Implement permission check & dispatch to write service |
| `savingsaccountapplicationmodificationcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/SavingsAccountApplicationModificationCommandHandler.java` | Implement permission check & dispatch to write service |
| `savingsaccountapplicationrejectedcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/SavingsAccountApplicationRejectedCommandHandler.java` | Implement permission check & dispatch to write service |
| `savingsaccountapplicationsubmittalcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/SavingsAccountApplicationSubmittalCommandHandler.java` | Implement permission check & dispatch to write service |
| `savingsaccountapplicationwithdrawnbyapplicantcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/SavingsAccountApplicationWithdrawnByApplicantCommandHandler.java` | Implement permission check & dispatch to write service |
| `savingstransactionadjustmentcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/SavingsTransactionAdjustmentCommandHandler.java` | Implement permission check & dispatch to write service |
| `unblockcreditstosavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/UnblockCreditsToSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `unblockdebitsfromsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/UnblockDebitsFromSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `unblocksavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/UnblockSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `undotransactionfixeddepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/UndoTransactionFixedDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `undotransactionrecurringdepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/UndoTransactionRecurringDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `undotransactionsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/UndoTransactionSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatefixeddepositproductcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/UpdateFixedDepositProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `updaterecurringdepositproductcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/UpdateRecurringDepositProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatesavingsaccountchargecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/UpdateSavingsAccountChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatesavingsofficercommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/UpdateSavingsOfficerCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatesavingsproductcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/UpdateSavingsProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `updatewithholdtaxsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/UpdateWithHoldTaxSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `waivesavingsaccountchargecommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/WaiveSavingsAccountChargeCommandHandler.java` | Implement permission check & dispatch to write service |
| `withdrawalfixeddepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/WithdrawalFixedDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `withdrawalrecurringdepositaccountcommandhandler.go` | stub | Command Handler | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/handler/WithdrawalRecurringDepositAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `withdrawsavingsaccountcommandhandler.go` | stub | Command Handler | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/handler/WithdrawSavingsAccountCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/savings/jobs/addaccrualtransactionforsavings/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `addaccrualtransactionforsavingsconfig.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/addaccrualtransactionforsavings/AddAccrualTransactionForSavingsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `addaccrualtransactionforsavingstasklet.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/addaccrualtransactionforsavings/AddAccrualTransactionForSavingsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/jobs/applyannualfeeforsavings/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `applyannualfeeforsavingsconfig.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/applyannualfeeforsavings/ApplyAnnualFeeForSavingsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `applyannualfeeforsavingstasklet.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/applyannualfeeforsavings/ApplyAnnualFeeForSavingsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/jobs/generateadhocclientschhedule/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `generateadhocclientscheduleconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/generateadhocclientschhedule/GenerateAdhocClientScheduleConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `generateadhocclientscheduletasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/generateadhocclientschhedule/GenerateAdhocClientScheduleTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/jobs/generaterdschedule/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `generaterdscheduleconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/generaterdschedule/GenerateRdScheduleConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `generaterdscheduletasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/generaterdschedule/GenerateRdScheduleTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/jobs/payduesavingscharges/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `payduesavingschargesconfig.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/payduesavingscharges/PayDueSavingsChargesConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `payduesavingschargestasklet.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/payduesavingscharges/PayDueSavingsChargesTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/jobs/postinterestforsavings/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `postinterestforsavingconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/postinterestforsavings/PostInterestForSavingConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `postinterestforsavingtasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/postinterestforsavings/PostInterestForSavingTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/jobs/transferinteresttosavings/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `transferinteresttosavingsconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/transferinteresttosavings/TransferInterestToSavingsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `transferinteresttosavingstasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/transferinteresttosavings/TransferInterestToSavingsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/jobs/updatedepositsaccountmaturitydetails/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `updatedepositsaccountmaturitydetailsconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/updatedepositsaccountmaturitydetails/UpdateDepositsAccountMaturityDetailsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updatedepositsaccountmaturitydetailstasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/jobs/updatedepositsaccountmaturitydetails/UpdateDepositsAccountMaturityDetailsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/jobs/updatesavingsdormantaccounts/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `updatesavingsdormantaccountsconfig.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/updatesavingsdormantaccounts/UpdateSavingsDormantAccountsConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `updatesavingsdormantaccountstasklet.go` | stub | Job / COB | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/jobs/updatesavingsdormantaccounts/UpdateSavingsDormantAccountsTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/savings/mapper/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `accounttransfermapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/AccountTransferMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `depositaccountformaturitymapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/DepositAccountForMaturityMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `depositaccountlookupmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/DepositAccountLookupMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `depositaccountmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/DepositAccountMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `depositaccounttemplatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/DepositAccountTemplateMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `fixeddepositaccountmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/FixedDepositAccountMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `fixeddepositaccounttemplatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/FixedDepositAccountTemplateMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `recurringaccountdeposittransactiontemplatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/RecurringAccountDepositTransactionTemplateMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `recurringdepositaccountmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/RecurringDepositAccountMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `recurringdepositaccounttemplatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/RecurringDepositAccountTemplateMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `savingsaccounttransactionsmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/mapper/SavingsAccountTransactionsMapper.java` | Implement Go struct conversion (MapStruct replacement) |

### `internal/portfolio/savings/service/` (84 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `clientchargesavingsfundingserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/ClientChargeSavingsFundingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientsavingsaccountlookupreadserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/ClientSavingsAccountLookupReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientsavingsactivationserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/ClientSavingsActivationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientsavingsproductlookupreadserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/ClientSavingsProductLookupReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `clientsavingsreadserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/ClientSavingsReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountclosurewriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountClosureWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountinterestcalculationservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountInterestCalculationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountinterestcalculationserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountInterestCalculationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountinterestratechartreadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountInterestRateChartReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountinterestratechartreadplatformserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountInterestRateChartReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountonholdtransactionreadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountOnHoldTransactionReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountonholdtransactionreadplatformserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountOnHoldTransactionReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountprematurecalculationplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountPreMatureCalculationPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountprematurecalculationplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountPreMatureCalculationPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccounttransactionwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountTransactionWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountwritehelper.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountWriteHelper.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountwriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositaccountwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositAccountWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositapplicationprocesswriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositApplicationProcessWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositapplicationprocesswriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/DepositApplicationProcessWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `depositproductreadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositProductReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositproductreadplatformserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositProductReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositsdropdownreadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositsDropdownReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `depositsdropdownreadplatformserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/DepositsDropdownReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fixeddepositaccountinterestcalculationservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/FixedDepositAccountInterestCalculationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fixeddepositaccountinterestcalculationserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/FixedDepositAccountInterestCalculationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fixeddepositaccountwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/FixedDepositAccountWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fixeddepositproductwriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/FixedDepositProductWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `fixeddepositproductwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/FixedDepositProductWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `groupsavingsindividualmonitoringwriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/GroupSavingsIndividualMonitoringWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `groupsavingsindividualmonitoringwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/GroupSavingsIndividualMonitoringWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `gsimreadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/GSIMReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `gsimreadplatformserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/GSIMReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `recurringdepositaccountwriteplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/RecurringDepositAccountWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `recurringdepositproductwriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/RecurringDepositProductWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `recurringdepositproductwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/RecurringDepositProductWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingaccountmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingAccountMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `savingaccountmapperforinterestposting.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingAccountMapperForInterestPosting.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingaccountmapperforlookup.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingAccountMapperForLookup.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountactivationservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountActivationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountactivationserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountActivationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountapplicationtransitionapijsonvalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountApplicationTransitionApiJsonValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccountapplicationtransitionvalidator.go` | stub | Validator / Serialization | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountApplicationTransitionValidator.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |
| `savingsaccountassemblerservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountAssemblerService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountchargereadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountChargeReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountchargereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountChargeReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountdomainservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountDomainService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountinterestcalculationservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountInterestCalculationService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountinterestcalculationserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountInterestCalculationServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountinterestpostingreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountInterestPostingReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountinterestpostingreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountInterestPostingReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountinterestpostingservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountInterestPostingService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountinterestpostingserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountInterestPostingServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountofficeidproviderimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountOfficeIdProviderImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountpostinterestservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountPostInterestService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountpostinterestserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountPostInterestServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountreadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccounttemplatereadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountTemplateReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccounttemplatereadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountTemplateReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccounttransactionreadservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountTransactionReadService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccounttransactionreadserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountTransactionReadServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccounttransactionsforbatchmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountTransactionsForBatchMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `savingsaccounttransactionsmapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountTransactionsMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `savingsaccounttransactiontemplatemapper.go` | stub | Mapper | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountTransactionTemplateMapper.java` | Implement Go struct conversion (MapStruct replacement) |
| `savingsaccounttransfersservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountTransfersService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountwriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccountwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccountWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsaccrualwriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccrualWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccrualwriteplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsAccrualWritePlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsapplicationprocesswriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsApplicationProcessWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsapplicationprocesswriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsApplicationProcessWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsdropdownreadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsDropdownReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsdropdownreadplatformserviceimpl.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsDropdownReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsenumerations.go` | stub | Service | `fineract-core/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsproductreadplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsProductReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsproductreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsProductReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsproductwriteplatformservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsProductWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsproductwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsProductWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `savingsschedularinterestposter.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsSchedularInterestPoster.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsschedularinterestpostertask.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/SavingsSchedularInterestPosterTask.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `taxgroupmapperforinterestposting.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/TaxGroupMapperForInterestPosting.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/savings/service/search/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `savingsaccounttransactionsearchservice.go` | stub | Service | `fineract-savings/src/main/java/org/apache/fineract/portfolio/savings/service/search/SavingsAccountTransactionSearchService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `savingsaccounttransactionssearchserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/service/search/SavingsAccountTransactionsSearchServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/savings/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `savingsconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/savings/starter/SavingsConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/portfolio/shareaccounts/data/` (7 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareaccountapplicationtimelinedata.go` | stub | Data DTO | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/data/ShareAccountApplicationTimelineData.java` | Port response/template struct with `encoding/json` tags |
| `shareaccountchargedata.go` | stub | Data DTO | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/data/ShareAccountChargeData.java` | Port response/template struct with `encoding/json` tags |
| `shareaccountdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/data/ShareAccountData.java` | Port response/template struct with `encoding/json` tags |
| `shareaccountdividenddata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/data/ShareAccountDividendData.java` | Port response/template struct with `encoding/json` tags |
| `shareaccountstatusenumdata.go` | stub | Data DTO | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/data/ShareAccountStatusEnumData.java` | Port response/template struct with `encoding/json` tags |
| `shareaccounttransactiondata.go` | stub | Data DTO | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/data/ShareAccountTransactionData.java` | Port response/template struct with `encoding/json` tags |
| `shareaccounttransactionenumdata.go` | stub | Data DTO | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/data/ShareAccountTransactionEnumData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/shareaccounts/domain/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `purchasedsharesstatustype.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/PurchasedSharesStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccount.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccount.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountcharge.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountCharge.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountchargepaidby.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountChargePaidBy.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountdividenddetails.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountDividendDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountdividendrepository.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountDividendRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountdividendstatustype.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountDividendStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountrepository.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountrepositorywrapper.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccountstatustype.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareaccounttransaction.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/domain/ShareAccountTransaction.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/shareaccounts/handler/` (11 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `activateshareaccountcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/ActivateShareAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `applyaddtionalsharescommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/ApplyAddtionalSharesCommandHandler.java` | Implement permission check & dispatch to write service |
| `approveaddtionalsharescommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/ApproveAddtionalSharesCommandHandler.java` | Implement permission check & dispatch to write service |
| `approveshareaccountcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/ApproveShareAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `closeshareaccountcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/CloseShareAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `createshareaccountcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/CreateShareAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `redeemsharescommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/RedeemSharesCommandHandler.java` | Implement permission check & dispatch to write service |
| `rejectaddtionalsharescommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/RejectAddtionalSharesCommandHandler.java` | Implement permission check & dispatch to write service |
| `rejectshareaccountcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/RejectShareAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `undoapproveshareaccountcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/UndoApproveShareAccountCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateshareaccountcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/handler/UpdateShareAccountCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/shareaccounts/jobs/postdividentsforshares/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `postdividentsforsharesconfig.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/jobs/postdividentsforshares/PostDividentsForSharesConfig.java` | Port job/step logic to Go worker/scheduler interface with DB locking |
| `postdividentsforsharestasklet.go` | stub | Job / COB | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/jobs/postdividentsforshares/PostDividentsForSharesTasklet.java` | Port job/step logic to Go worker/scheduler interface with DB locking |

### `internal/portfolio/shareaccounts/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareaccountdataserializer.go` | stub | Validator / Serialization | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/serialization/ShareAccountDataSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/shareaccounts/service/` (14 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `purchasedsharesreadplatformservice.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/PurchasedSharesReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `purchasedsharesreadplatformserviceimpl.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/PurchasedSharesReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountchargereadplatformservice.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountChargeReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountchargereadplatformserviceimpl.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountChargeReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountcommandsserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountCommandsServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountdividendreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountDividendReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountdividendreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountDividendReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountschedularservice.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountSchedularService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountschedularserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountSchedularServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountwriteplatformservice.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareaccountwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/ShareAccountWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `sharesenumerations.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareaccounts/service/SharesEnumerations.java` | Port business logic (read/write) with explicit transactions & decimal math |

### `internal/portfolio/shareaccounts/start/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareaccountsconfiguration.go` | stub | Module / Utility | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareaccounts/start/ShareAccountsConfiguration.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/shareproducts/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareperiodfrequencytype.go` | stub | Module / Utility | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/SharePeriodFrequencyType.java` | Translate Java class logic to idiomatic Go |

### `internal/portfolio/shareproducts/api/` (2 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `sharedividendapiresource.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/api/ShareDividendApiResource.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |
| `sharedividendapiresourceswagger.go` | stub | API Resource | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/api/ShareDividendApiResourceSwagger.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/shareproducts/constants/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareproductapiconstants.go` | stub | API Resource | `fineract-core/src/main/java/org/apache/fineract/portfolio/shareproducts/constants/ShareProductApiConstants.java` | Port REST endpoint paths, query params, request/response JSON & OpenAPI docs |

### `internal/portfolio/shareproducts/data/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareproductdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/data/ShareProductData.java` | Port response/template struct with `encoding/json` tags |
| `shareproductdividendpayoutdata.go` | stub | Data DTO | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/data/ShareProductDividendPayOutData.java` | Port response/template struct with `encoding/json` tags |
| `shareproductmarketpricedata.go` | stub | Data DTO | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/data/ShareProductMarketPriceData.java` | Port response/template struct with `encoding/json` tags |

### `internal/portfolio/shareproducts/domain/` (8 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareproduct.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/domain/ShareProduct.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareproductdividendpayoutdetails.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/domain/ShareProductDividendPayOutDetails.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareproductdividendstatustype.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/domain/ShareProductDividendStatusType.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareproductdividentpayoutdetailsrepository.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/domain/ShareProductDividentPayOutDetailsRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareproductdividentpayoutdetailsrepositorywrapper.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/domain/ShareProductDividentPayOutDetailsRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareproductmarketprice.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/domain/ShareProductMarketPrice.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareproductrepository.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/domain/ShareProductRepository.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |
| `shareproductrepositorywrapper.go` | stub | Domain / Repo | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/domain/ShareProductRepositoryWrapper.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/shareproducts/exception/` (3 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `dividendnotfoundexception.go` | stub | Exception / Error | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/exception/DividendNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `dividentprocessingexception.go` | stub | Exception / Error | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/exception/DividentProcessingException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |
| `shareaccountsnotfoundexception.go` | stub | Exception / Error | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/exception/ShareAccountsNotFoundException.java` | Map to typed Go error with Fineract `ApiGlobalErrorResponse` code & HTTP status |

### `internal/portfolio/shareproducts/handler/` (5 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `approveshareproductdividendcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/handler/ApproveShareProductDividendCommandHandler.java` | Implement permission check & dispatch to write service |
| `createshareproductcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/handler/CreateShareProductCommandHandler.java` | Implement permission check & dispatch to write service |
| `createshareproductdividendcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/handler/CreateShareProductDividendCommandHandler.java` | Implement permission check & dispatch to write service |
| `deleteshareproductdividendcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/handler/DeleteShareProductDividendCommandHandler.java` | Implement permission check & dispatch to write service |
| `updateshareproductcommandhandler.go` | stub | Command Handler | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/handler/UpdateShareProductCommandHandler.java` | Implement permission check & dispatch to write service |

### `internal/portfolio/shareproducts/serialization/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareproductdataserializer.go` | stub | Validator / Serialization | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/serialization/ShareProductDataSerializer.java` | Port validation rules (`DataValidatorBuilder`) & exact decimal/date parsing |

### `internal/portfolio/shareproducts/service/` (9 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareproductcommandsserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductCommandsServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductdividendassembler.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductDividendAssembler.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductdividendreadplatformservice.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductDividendReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductdividendreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductDividendReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductdropdownreadplatformservice.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductDropdownReadPlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductdropdownreadplatformserviceimpl.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductDropdownReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductreadplatformserviceimpl.go` | stub | Service | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductReadPlatformServiceImpl.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductwriteplatformservice.go` | stub | Service | `fineract-shares/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductWritePlatformService.java` | Port business logic (read/write) with explicit transactions & decimal math |
| `shareproductwriteplatformservicejparepositoryimpl.go` | stub | Domain / Repo | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/service/ShareProductWritePlatformServiceJpaRepositoryImpl.java` | Port entity struct, invariants, enums & Go repository interface + sqlc impl |

### `internal/portfolio/shareproducts/starter/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `shareproductsconfiguration.go` | stub | Wiring / DI | `fineract-provider/src/main/java/org/apache/fineract/portfolio/shareproducts/starter/ShareProductsConfiguration.java` | Replace Spring auto-config with explicit Go constructor wiring |

### `internal/store/postgres/` (1 files)

| File | Status | Role | Java Source | What Needs To Be Done |
| --- | --- | --- | --- | --- |
| `store.go` | stub | Store / sqlc | — (Go-native) | Implement `pgx/v5` store wrapper and generate `sqlc` queries |

