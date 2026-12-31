-- name: ListReports :many
SELECT id, report_name, report_type, report_subtype, report_category, description, core_report, use_report
FROM stretchy_report
ORDER BY report_name ASC;

-- name: GetReportByID :one
SELECT id, report_name, report_type, report_subtype, report_category, report_sql, description, core_report, use_report
FROM stretchy_report
WHERE id = $1;

-- name: GetReportByName :one
SELECT id, report_name, report_type, report_subtype, report_category, report_sql, description, core_report, use_report
FROM stretchy_report
WHERE report_name = $1;

-- name: CreateReport :one
INSERT INTO stretchy_report (
    report_name, report_type, report_subtype, report_category, report_sql, description, use_report
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: DeleteReport :exec
DELETE FROM stretchy_report WHERE id = $1 AND core_report = FALSE;

-- name: ListAdHocQueries :many
SELECT id, name, query, table_name, table_fields, email, is_active, report_run_frequency_code, report_run_every, last_run
FROM m_adhoc
ORDER BY id DESC;

-- name: GetAdHocQueryByID :one
SELECT id, name, query, table_name, table_fields, email, is_active, report_run_frequency_code, report_run_every, last_run
FROM m_adhoc
WHERE id = $1;

-- name: CreateAdHocQuery :one
INSERT INTO m_adhoc (name, query, table_name, table_fields, email, is_active)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: DeleteAdHocQuery :exec
DELETE FROM m_adhoc WHERE id = $1;

-- name: ListTemplates :many
SELECT id, name, text, entity, type
FROM m_template
ORDER BY id ASC;

-- name: GetTemplateByID :one
SELECT id, name, text, entity, type
FROM m_template
WHERE id = $1;

-- name: CreateTemplate :one
INSERT INTO m_template (name, text, entity, type)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: DeleteTemplate :exec
DELETE FROM m_template WHERE id = $1;

-- name: ListDatatables :many
SELECT registered_table_name, application_table_name, entity_subtype, category
FROM x_registered_table
ORDER BY registered_table_name ASC;

-- name: RegisterDatatable :exec
INSERT INTO x_registered_table (registered_table_name, application_table_name, entity_subtype, category)
VALUES ($1, $2, $3, $4);

-- name: DeregisterDatatable :exec
DELETE FROM x_registered_table WHERE registered_table_name = $1;

-- name: ListSurveys :many
SELECT id, key, name, country_code, description, valid_from, valid_to
FROM m_surveys
ORDER BY id ASC;

-- name: CreateSurvey :one
INSERT INTO m_surveys (key, name, country_code, description, valid_from, valid_to)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: ListScorecardsBySurvey :many
SELECT id, survey_id, client_id, user_id, total_score::text AS total_score, created_on
FROM m_survey_scorecards
WHERE survey_id = $1
ORDER BY id DESC;

-- name: CreateScorecard :one
INSERT INTO m_survey_scorecards (survey_id, client_id, user_id, total_score)
VALUES ($1, $2, $3, sqlc.arg('total_score')::text::numeric)
RETURNING id;

-- name: ListLookupTablesBySurvey :many
SELECT id, survey_id, a_key, description, value_from, value_to, score::text AS score
FROM m_survey_lookup_tables
WHERE survey_id = $1
ORDER BY value_from ASC;
