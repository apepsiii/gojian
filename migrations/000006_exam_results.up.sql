CREATE TABLE exam_results (
    id BIGINT NOT NULL AUTO_INCREMENT,
    exam_attempt_id BIGINT NOT NULL,
    objective_score DECIMAL(8,2) NULL,
    essay_score DECIMAL(8,2) NULL,
    final_score DECIMAL(8,2) NULL,
    published_at DATETIME NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_exam_results_attempt (exam_attempt_id),
    CONSTRAINT fk_exam_results_attempt FOREIGN KEY (exam_attempt_id) REFERENCES exam_attempts (id)
);
