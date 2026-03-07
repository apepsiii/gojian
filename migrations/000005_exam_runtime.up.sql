CREATE TABLE exam_attempts (
    id BIGINT NOT NULL AUTO_INCREMENT,
    exam_id BIGINT NOT NULL,
    student_id BIGINT NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'in_progress',
    started_at DATETIME NOT NULL,
    submitted_at DATETIME NULL,
    finalized_at DATETIME NULL,
    question_snapshot JSON NULL,
    sync_status VARCHAR(30) NOT NULL DEFAULT 'synced',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_exam_attempt_exam_student (exam_id, student_id),
    CONSTRAINT fk_exam_attempts_exam FOREIGN KEY (exam_id) REFERENCES exams (id),
    CONSTRAINT fk_exam_attempts_student FOREIGN KEY (student_id) REFERENCES students (id)
);

CREATE TABLE student_answers (
    id BIGINT NOT NULL AUTO_INCREMENT,
    exam_attempt_id BIGINT NOT NULL,
    question_id BIGINT NOT NULL,
    answer_text TEXT NULL,
    answer_option VARCHAR(20) NULL,
    is_doubtful TINYINT(1) NOT NULL DEFAULT 0,
    sync_status VARCHAR(30) NOT NULL DEFAULT 'synced',
    answered_at DATETIME NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_student_answers_attempt_question (exam_attempt_id, question_id),
    CONSTRAINT fk_student_answers_attempt FOREIGN KEY (exam_attempt_id) REFERENCES exam_attempts (id),
    CONSTRAINT fk_student_answers_question FOREIGN KEY (question_id) REFERENCES questions (id)
);
