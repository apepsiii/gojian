CREATE TABLE IF NOT EXISTS materials (
    id BIGINT NOT NULL AUTO_INCREMENT,
    subject_id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL,
    content TEXT NULL,
    attachment_id BIGINT NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_materials_subject_id (subject_id),
    KEY idx_materials_created_by (created_by),
    KEY idx_materials_attachment_id (attachment_id),
    CONSTRAINT fk_materials_subject FOREIGN KEY (subject_id) REFERENCES subjects (id),
    CONSTRAINT fk_materials_attachment FOREIGN KEY (attachment_id) REFERENCES attachments (id),
    CONSTRAINT fk_materials_created_by FOREIGN KEY (created_by) REFERENCES users (id)
);