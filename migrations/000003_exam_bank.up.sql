CREATE TABLE attachments (
    id BIGINT NOT NULL AUTO_INCREMENT,
    storage_driver VARCHAR(50) NOT NULL,
    original_name VARCHAR(255) NOT NULL,
    stored_name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(150) NOT NULL,
    size_bytes BIGINT NOT NULL,
    path VARCHAR(500) NOT NULL,
    visibility VARCHAR(30) NOT NULL DEFAULT 'private',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

CREATE TABLE exam_banks (
    id BIGINT NOT NULL AUTO_INCREMENT,
    subject_id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_exam_banks_subject FOREIGN KEY (subject_id) REFERENCES subjects (id),
    CONSTRAINT fk_exam_banks_created_by FOREIGN KEY (created_by) REFERENCES users (id)
);

CREATE TABLE questions (
    id BIGINT NOT NULL AUTO_INCREMENT,
    exam_bank_id BIGINT NOT NULL,
    question_type VARCHAR(30) NOT NULL,
    prompt TEXT NOT NULL,
    option_a TEXT NULL,
    option_b TEXT NULL,
    option_c TEXT NULL,
    option_d TEXT NULL,
    option_e TEXT NULL,
    correct_answer TEXT NULL,
    weight DECIMAL(6,2) NULL,
    attachment_id BIGINT NULL,
    randomize_options TINYINT(1) NOT NULL DEFAULT 0,
    explanation TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_questions_exam_bank FOREIGN KEY (exam_bank_id) REFERENCES exam_banks (id),
    CONSTRAINT fk_questions_attachment FOREIGN KEY (attachment_id) REFERENCES attachments (id)
);

INSERT INTO exam_banks (subject_id, title, description, created_by)
SELECT s.id, 'Bank Soal Matematika Dasar', 'Bank soal awal untuk kebutuhan pengembangan', u.id
FROM subjects s
CROSS JOIN users u
WHERE s.code = 'MAT' AND u.username = 'admin'
LIMIT 1;

INSERT INTO questions (
    exam_bank_id,
    question_type,
    prompt,
    option_a,
    option_b,
    option_c,
    option_d,
    option_e,
    correct_answer,
    weight,
    randomize_options,
    explanation
)
SELECT eb.id,
       'multiple_choice',
       'Berapakah hasil dari 2 + 2?',
       '2',
       '3',
       '4',
       '5',
       '6',
       'C',
       1.00,
       1,
       'Jawaban benar adalah 4.'
FROM exam_banks eb
WHERE eb.title = 'Bank Soal Matematika Dasar'
LIMIT 1;

INSERT INTO questions (
    exam_bank_id,
    question_type,
    prompt,
    correct_answer,
    weight,
    randomize_options,
    explanation
)
SELECT eb.id,
       'essay',
       'Jelaskan langkah dasar menyelesaikan persamaan linear sederhana.',
       'Menentukan variabel, memindahkan konstanta, lalu membagi koefisien.',
       2.00,
       0,
       'Gunakan rubrik penilaian guru.'
FROM exam_banks eb
WHERE eb.title = 'Bank Soal Matematika Dasar'
LIMIT 1;
