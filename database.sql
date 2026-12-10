-- database.sql -- setup for db_school (same schema as Session 6 / Session 12). Safe to re-run: nothing is dropped.
-- Import in phpMyAdmin (tab SQL/Import) or: mysql -u root < database.sql, then run: go run ./cmd/seedadmin

CREATE DATABASE IF NOT EXISTS db_school;
USE db_school;

-- 1) Majors
CREATE TABLE IF NOT EXISTS majors (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

INSERT IGNORE INTO majors (name) VALUES
('Informatics'), ('Information Systems'), ('Computer Science');

-- 2) Students (sudah memakai major_id + FOREIGN KEY)
CREATE TABLE IF NOT EXISTS students (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nim VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    major_id INT NOT NULL,
    CONSTRAINT fk_students_major
        FOREIGN KEY (major_id) REFERENCES majors(id)
        ON DELETE RESTRICT
);

-- 3) Sample data (hanya diisi kalau tabel masih kosong)
INSERT INTO students (nim, name, major_id)
SELECT * FROM (
    SELECT '2301001' AS nim, 'Andi Pratama' AS name, 1 AS major_id UNION ALL
    SELECT '2301002', 'Siti Rahma', 2 UNION ALL
    SELECT '2301003', 'Budi Santoso', 1 UNION ALL
    SELECT '2301004', 'Dewi Lestari', 3
) AS seed
WHERE NOT EXISTS (SELECT 1 FROM students);

-- 4) Users untuk login (admin dibuat lewat seed_admin.php)
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role ENUM('admin', 'staff') NOT NULL DEFAULT 'staff'
);
