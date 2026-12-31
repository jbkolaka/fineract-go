-- Translation of Apache Fineract's m_client_non_person table
-- (used when legal_form_enum = 2 / ENTITY).
CREATE TABLE IF NOT EXISTS m_client_non_person (
    id BIGSERIAL PRIMARY KEY,
    client_id BIGINT NOT NULL UNIQUE REFERENCES m_client (id),
    constitution_cv_id INT REFERENCES m_code_value (id),
    incorp_no VARCHAR(50),
    incorp_validity_till DATE,
    main_business_line_cv_id INT REFERENCES m_code_value (id),
    remarks VARCHAR(150)
);
