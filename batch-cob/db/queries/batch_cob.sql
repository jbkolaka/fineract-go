-- name: GetCommandByIdempotencyKey :one
SELECT id, idempotency_key, command_name, request_payload, response_payload, status, error_message, created_at, updated_at
FROM m_command
WHERE idempotency_key = $1;

-- name: CreateCommandRecord :one
INSERT INTO m_command (idempotency_key, command_name, request_payload, status)
VALUES ($1, $2, $3, 'PENDING')
RETURNING id;

-- name: CompleteCommandRecord :exec
UPDATE m_command
SET status = 'PROCESSED', response_payload = $2, updated_at = now()
WHERE id = $1;

-- name: FailCommandRecord :exec
UPDATE m_command
SET status = 'FAILED', error_message = $2, updated_at = now()
WHERE id = $1;

-- name: CreateCommandSource :one
INSERT INTO m_portfolio_command_source (
    action_name, entity_name, office_id, client_id, loan_id, savings_account_id,
    api_get_url, resource_id, command_as_json, maker_id, processing_result_enum, status
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id;

-- name: ListAudits :many
SELECT id, action_name, entity_name, resource_id, maker_id, made_on_date,
       checker_id, checked_on_date, processing_result_enum, status
FROM m_portfolio_command_source
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: GetCommandSourceByID :one
SELECT id, action_name, entity_name, resource_id, command_as_json, maker_id, made_on_date,
       checker_id, checked_on_date, processing_result_enum, status
FROM m_portfolio_command_source
WHERE id = $1;

-- name: ListMakerCheckers :many
SELECT id, action_name, entity_name, resource_id, command_as_json, maker_id, made_on_date,
       processing_result_enum, status
FROM m_portfolio_command_source
WHERE processing_result_enum = 2
ORDER BY id ASC
LIMIT $1 OFFSET $2;

-- name: UpdateMakerCheckerResult :exec
UPDATE m_portfolio_command_source
SET checker_id = $2, checked_on_date = now(), processing_result_enum = $3, status = $4
WHERE id = $1;

-- name: DeleteMakerChecker :exec
DELETE FROM m_portfolio_command_source
WHERE id = $1 AND processing_result_enum = 2;

-- name: PlaceLoanAccountLock :one
INSERT INTO m_loan_account_locks (loan_id, lock_owner, lock_placed_on_cob_business_date, error)
VALUES ($1, $2, $3, $4)
ON CONFLICT (loan_id) DO NOTHING
RETURNING loan_id;

-- name: ReleaseLoanAccountLock :exec
DELETE FROM m_loan_account_locks WHERE loan_id = $1;

-- name: ListLockedLoanAccounts :many
SELECT loan_id, version, lock_owner, lock_placed_on, error, lock_placed_on_cob_business_date
FROM m_loan_account_locks
ORDER BY lock_placed_on DESC
LIMIT $1 OFFSET $2;

-- name: ListConfiguredJobNames :many
SELECT DISTINCT job_name FROM batch_business_step ORDER BY job_name;

-- name: ListBusinessStepsByJob :many
SELECT id, job_name, step_name, step_order
FROM batch_business_step
WHERE job_name = $1
ORDER BY step_order ASC;

-- name: DeleteBusinessStepsByJob :exec
DELETE FROM batch_business_step WHERE job_name = $1;

-- name: InsertBusinessStep :exec
INSERT INTO batch_business_step (job_name, step_name, step_order)
VALUES ($1, $2, $3);

-- name: ListJobs :many
SELECT id, name, display_name, cron_expression, is_active, is_currently_running,
       last_run_time, next_run_time, initializing_errorlog
FROM job
ORDER BY id ASC;

-- name: GetJobByID :one
SELECT id, name, display_name, cron_expression, is_active, is_currently_running,
       last_run_time, next_run_time, initializing_errorlog
FROM job
WHERE id = $1;

-- name: CreateJob :one
INSERT INTO job (name, display_name, cron_expression, is_active)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: UpdateJobRunning :exec
UPDATE job
SET is_currently_running = $2, last_run_time = CASE WHEN $2 THEN now() ELSE last_run_time END
WHERE id = $1;

-- name: CreateJobRunHistory :one
INSERT INTO job_run_history (job_id, status, trigger_type, error_message)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: CompleteJobRunHistory :exec
UPDATE job_run_history
SET end_time = now(), status = $2, error_message = $3
WHERE id = $1;

-- name: ListJobRunHistory :many
SELECT id, job_id, version, start_time, end_time, status, error_message, trigger_type
FROM job_run_history
WHERE job_id = $1
ORDER BY id DESC
LIMIT $2 OFFSET $3;

-- name: CreateBatchExecution :one
INSERT INTO m_batch_execution (enclosing_transaction, total_requests, succeeded_requests, failed_requests, status, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;
