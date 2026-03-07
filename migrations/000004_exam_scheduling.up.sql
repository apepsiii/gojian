CREATE TABLE exams (
    id BIGINT NOT NULL AUTO_INCREMENT,
    exam_bank_id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL,
    exam_type_id BIGINT NOT NULL,
    session_id BIGINT NOT NULL,
    duration_minutes INT NOT NULL,
    start_at DATETIME NOT NULL,
    end_at DATETIME NOT NULL,
    token_required TINYINT(1) NOT NULL DEFAULT 0,
    show_result TINYINT(1) NOT NULL DEFAULT 0,
    status VARCHAR(30) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_exams_exam_bank FOREIGN KEY (exam_bank_id) REFERENCES exam_banks (id),
    CONSTRAINT fk_exams_exam_type FOREIGN KEY (exam_type_id) REFERENCES exam_types (id),
    CONSTRAINT fk_exams_session FOREIGN KEY (session_id) REFERENCES exam_sessions (id)
);

CREATE TABLE exam_tokens (
    id BIGINT NOT NULL AUTO_INCREMENT,
    exam_id BIGINT NOT NULL,
    token_value VARCHAR(120) NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_exam_tokens_exam_id (exam_id),
    UNIQUE KEY uk_exam_tokens_token_value (token_value),
    CONSTRAINT fk_exam_tokens_exam FOREIGN KEY (exam_id) REFERENCES exams (id)
);

INSERT INTO exams (
    exam_bank_id,
    title,
    exam_type_id,
    session_id,
    duration_minutes,
    start_at,
    end_at,
    token_required,
    show_result,
    status
)
SELECT eb.id,
       'UTS Matematika Semester Genap',
       et.id,
       es.id,
       90,
       '2026-03-10 07:00:00',
       '2026-03-10 08:30:00',
       1,
       0,
       'draft'
FROM exam_banks eb
JOIN exam_types et ON et.name = 'UTS'
JOIN exam_sessions es ON es.name = 'Sesi 1'
WHERE eb.title = 'Bank Soal Matematika Dasar'
LIMIT 1;

INSERT INTO exam_tokens (exam_id, token_value, expires_at)
SELECT e.id, 'UTS-MAT-2026', '2026-03-10 08:30:00'
FROM exams e
WHERE e.title = 'UTS Matematika Semester Genap'
LIMIT 1;
