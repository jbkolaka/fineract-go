-- name: GetClientByID :one
SELECT id, account_no, external_id, status_enum, sub_status, activation_date, office_joining_date,
       office_id, transfer_to_office_id, staff_id, firstname, middlename, lastname, fullname,
       display_name, mobile_no, email_address, is_staff, gender_cv_id, date_of_birth, image_id,
       closure_reason_cv_id, closedon_date, updated_by, updated_on, submittedon_date,
       submittedon_userid, activatedon_userid, closedon_userid, default_savings_product,
       default_savings_account, client_type_cv_id, client_classification_cv_id, reject_reason_cv_id,
       rejectedon_date, rejectedon_userid, withdraw_reason_cv_id, withdrawn_on_date,
       withdraw_on_userid, reactivated_on_date, reactivated_on_userid, legal_form_enum,
       reopened_on_date, reopened_by_userid
FROM m_client
WHERE id = $1;

-- name: GetClientByExternalID :one
SELECT id, account_no, external_id, status_enum, sub_status, activation_date, office_joining_date,
       office_id, transfer_to_office_id, staff_id, firstname, middlename, lastname, fullname,
       display_name, mobile_no, email_address, is_staff, gender_cv_id, date_of_birth, image_id,
       closure_reason_cv_id, closedon_date, updated_by, updated_on, submittedon_date,
       submittedon_userid, activatedon_userid, closedon_userid, default_savings_product,
       default_savings_account, client_type_cv_id, client_classification_cv_id, reject_reason_cv_id,
       rejectedon_date, rejectedon_userid, withdraw_reason_cv_id, withdrawn_on_date,
       withdraw_on_userid, reactivated_on_date, reactivated_on_userid, legal_form_enum,
       reopened_on_date, reopened_by_userid
FROM m_client
WHERE external_id = $1;

-- name: ListClients :many
SELECT id, account_no, external_id, status_enum, sub_status, activation_date, office_joining_date,
       office_id, transfer_to_office_id, staff_id, firstname, middlename, lastname, fullname,
       display_name, mobile_no, email_address, is_staff, gender_cv_id, date_of_birth, image_id,
       closure_reason_cv_id, closedon_date, updated_by, updated_on, submittedon_date,
       submittedon_userid, activatedon_userid, closedon_userid, default_savings_product,
       default_savings_account, client_type_cv_id, client_classification_cv_id, reject_reason_cv_id,
       rejectedon_date, rejectedon_userid, withdraw_reason_cv_id, withdrawn_on_date,
       withdraw_on_userid, reactivated_on_date, reactivated_on_userid, legal_form_enum,
       reopened_on_date, reopened_by_userid
FROM m_client
ORDER BY id;

-- name: ListClientDetailsByHierarchy :many
SELECT c.id, c.account_no, c.external_id, c.status_enum, c.sub_status, c.activation_date,
       c.office_joining_date, c.office_id, c.transfer_to_office_id, c.staff_id,
       c.firstname, c.middlename, c.lastname, c.fullname, c.display_name,
       c.mobile_no, c.email_address, c.is_staff, c.gender_cv_id, c.date_of_birth, c.image_id,
       c.closure_reason_cv_id, c.closedon_date, c.updated_by, c.updated_on, c.submittedon_date,
       c.submittedon_userid, c.activatedon_userid, c.closedon_userid, c.default_savings_product,
       c.default_savings_account, c.client_type_cv_id, c.client_classification_cv_id,
       c.reject_reason_cv_id, c.rejectedon_date, c.rejectedon_userid, c.withdraw_reason_cv_id,
       c.withdrawn_on_date, c.withdraw_on_userid, c.reactivated_on_date, c.reactivated_on_userid,
       c.legal_form_enum, c.reopened_on_date, c.reopened_by_userid,
       o.name AS office_name, o.hierarchy AS office_hierarchy,
       transfer_to_office.name AS transfer_to_office_name,
       s.display_name AS staff_name,
       gcv.code_value AS gender_value,
       ctcv.code_value AS client_type_value,
       ccv.code_value AS classification_value
FROM m_client c
JOIN m_office o ON o.id = c.office_id
LEFT JOIN m_office transfer_to_office ON transfer_to_office.id = c.transfer_to_office_id
LEFT JOIN m_staff s ON s.id = c.staff_id
LEFT JOIN m_code_value gcv ON gcv.id = c.gender_cv_id
LEFT JOIN m_code_value ctcv ON ctcv.id = c.client_type_cv_id
LEFT JOIN m_code_value ccv ON ccv.id = c.client_classification_cv_id
WHERE (o.hierarchy LIKE $1 OR transfer_to_office.hierarchy LIKE $1)
ORDER BY c.id;

-- name: GetClientDetailByID :one
SELECT c.id, c.account_no, c.external_id, c.status_enum, c.sub_status, c.activation_date,
       c.office_joining_date, c.office_id, c.transfer_to_office_id, c.staff_id,
       c.firstname, c.middlename, c.lastname, c.fullname, c.display_name,
       c.mobile_no, c.email_address, c.is_staff, c.gender_cv_id, c.date_of_birth, c.image_id,
       c.closure_reason_cv_id, c.closedon_date, c.updated_by, c.updated_on, c.submittedon_date,
       c.submittedon_userid, c.activatedon_userid, c.closedon_userid, c.default_savings_product,
       c.default_savings_account, c.client_type_cv_id, c.client_classification_cv_id,
       c.reject_reason_cv_id, c.rejectedon_date, c.rejectedon_userid, c.withdraw_reason_cv_id,
       c.withdrawn_on_date, c.withdraw_on_userid, c.reactivated_on_date, c.reactivated_on_userid,
       c.legal_form_enum, c.reopened_on_date, c.reopened_by_userid,
       o.name AS office_name, o.hierarchy AS office_hierarchy,
       transfer_to_office.name AS transfer_to_office_name,
       s.display_name AS staff_name,
       gcv.code_value AS gender_value,
       ctcv.code_value AS client_type_value,
       ccv.code_value AS classification_value
FROM m_client c
JOIN m_office o ON o.id = c.office_id
LEFT JOIN m_office transfer_to_office ON transfer_to_office.id = c.transfer_to_office_id
LEFT JOIN m_staff s ON s.id = c.staff_id
LEFT JOIN m_code_value gcv ON gcv.id = c.gender_cv_id
LEFT JOIN m_code_value ctcv ON ctcv.id = c.client_type_cv_id
LEFT JOIN m_code_value ccv ON ccv.id = c.client_classification_cv_id
WHERE c.id = $1;

-- name: CreateClient :one
INSERT INTO m_client (
    account_no, external_id, status_enum, activation_date, office_joining_date, office_id,
    firstname, middlename, lastname, fullname, display_name, mobile_no, email_address, is_staff,
    gender_cv_id, date_of_birth, submittedon_date, submittedon_userid, activatedon_userid,
    default_savings_product, client_type_cv_id, client_classification_cv_id, legal_form_enum
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12, $13, $14,
    $15, $16, $17, $18, $19,
    $20, $21, $22, $23
)
RETURNING id;

-- name: UpdateClientAccountNo :exec
UPDATE m_client SET account_no = $2 WHERE id = $1;

-- name: UpdateClient :exec
UPDATE m_client SET
    account_no = $2,
    external_id = $3,
    status_enum = $4,
    activation_date = $5,
    office_joining_date = $6,
    firstname = $7,
    middlename = $8,
    lastname = $9,
    fullname = $10,
    display_name = $11,
    mobile_no = $12,
    email_address = $13,
    is_staff = $14,
    gender_cv_id = $15,
    date_of_birth = $16,
    submittedon_date = $17,
    default_savings_product = $18,
    client_type_cv_id = $19,
    client_classification_cv_id = $20,
    legal_form_enum = $21,
    staff_id = $22,
    closedon_date = $23,
    closedon_userid = $24,
    closure_reason_cv_id = $25,
    rejectedon_date = $26,
    rejectedon_userid = $27,
    reject_reason_cv_id = $28,
    withdrawn_on_date = $29,
    withdraw_on_userid = $30,
    withdraw_reason_cv_id = $31,
    reactivated_on_date = $32,
    reactivated_on_userid = $33,
    reopened_on_date = $34,
    reopened_by_userid = $35,
    updated_on = $36,
    updated_by = $37
WHERE id = $1;

-- name: DeleteClient :exec
DELETE FROM m_client WHERE id = $1;

-- name: GetClientNonPersonByClientID :one
SELECT id, client_id, constitution_cv_id, incorp_no, incorp_validity_till, main_business_line_cv_id, remarks
FROM m_client_non_person
WHERE client_id = $1;

-- name: CreateClientNonPerson :exec
INSERT INTO m_client_non_person (client_id, constitution_cv_id, incorp_no, incorp_validity_till, main_business_line_cv_id, remarks)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UpdateClientNonPerson :exec
UPDATE m_client_non_person
SET constitution_cv_id = $2, incorp_no = $3, incorp_validity_till = $4, main_business_line_cv_id = $5, remarks = $6
WHERE client_id = $1;

-- name: DeleteClientNonPersonByClientID :exec
DELETE FROM m_client_non_person WHERE client_id = $1;
