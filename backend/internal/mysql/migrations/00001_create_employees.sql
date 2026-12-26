-- +goose Up
CREATE TABLE employees (
    employee_id   VARCHAR(20) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    name          VARCHAR(100) NULL,
    gender        VARCHAR(10) NULL,
    age           TINYINT UNSIGNED NULL,
    job_title     VARCHAR(100) NOT NULL,
    hired_at      DATETIME(6) NOT NULL,
    offboarded_at DATETIME(6) NULL,
    masked_at     DATETIME(6) NULL,
    PRIMARY KEY (employee_id),
    INDEX idx_employees_maskable (masked_at, offboarded_at),
    CONSTRAINT personal_info_present_until_masked CHECK (
        (masked_at IS NULL AND name IS NOT NULL AND gender IS NOT NULL AND age IS NOT NULL)
        OR (masked_at IS NOT NULL AND name IS NULL AND gender IS NULL AND age IS NULL)
    ),
    CONSTRAINT masked_only_after_offboarded CHECK (masked_at IS NULL OR offboarded_at IS NOT NULL)
) CHARACTER SET utf8mb4;

-- +goose Down
DROP TABLE employees;
