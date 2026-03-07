CREATE TABLE IF NOT EXISTS classes (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS levels (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS departments (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(150) NOT NULL UNIQUE,
    code VARCHAR(50) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS subjects (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(150) NOT NULL,
    code VARCHAR(50) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS exam_types (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS exam_sessions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL UNIQUE,
    start_time TIME NULL,
    end_time TIME NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS students (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    student_number VARCHAR(50) NOT NULL UNIQUE,
    full_name VARCHAR(150) NOT NULL,
    class_id BIGINT NOT NULL,
    level_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    username VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_students_class FOREIGN KEY (class_id) REFERENCES classes(id),
    CONSTRAINT fk_students_level FOREIGN KEY (level_id) REFERENCES levels(id),
    CONSTRAINT fk_students_department FOREIGN KEY (department_id) REFERENCES departments(id)
);

INSERT INTO classes (name)
VALUES ('X-A'), ('XI-A'), ('XII-A')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO levels (name)
VALUES ('X'), ('XI'), ('XII')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO departments (name, code)
VALUES ('Teknik Komputer dan Jaringan', 'TKJ'), ('Rekayasa Perangkat Lunak', 'RPL')
ON DUPLICATE KEY UPDATE name = VALUES(name), code = VALUES(code);

INSERT INTO subjects (name, code)
VALUES ('Matematika', 'MAT'), ('Bahasa Indonesia', 'BIN')
ON DUPLICATE KEY UPDATE name = VALUES(name), code = VALUES(code);

INSERT INTO exam_types (name)
VALUES ('UTS'), ('UAS'), ('Tryout')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO exam_sessions (name, start_time, end_time)
VALUES ('Sesi 1', '07:00:00', '09:00:00'), ('Sesi 2', '10:00:00', '12:00:00')
ON DUPLICATE KEY UPDATE name = VALUES(name), start_time = VALUES(start_time), end_time = VALUES(end_time);

INSERT INTO students (student_number, full_name, class_id, level_id, department_id, username, password_hash, is_active)
SELECT 'S-0001', 'Siswa Contoh', c.id, l.id, d.id, 'student1', '$2a$10$4fQfJQwPkQ0J0Y8O4x/9meFeN3l8z0JrVN6a8GN28AL/fOHnqd7q2', TRUE
FROM classes c, levels l, departments d
WHERE c.name = 'X-A' AND l.name = 'X' AND d.code = 'TKJ'
ON DUPLICATE KEY UPDATE full_name = VALUES(full_name), class_id = VALUES(class_id), level_id = VALUES(level_id), department_id = VALUES(department_id), is_active = VALUES(is_active);
