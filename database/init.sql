-- Create database
CREATE DATABASE IF NOT EXISTS wallet_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE wallet_db;

-- Users table
CREATE TABLE IF NOT EXISTS users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Transactions table
CREATE TABLE IF NOT EXISTS transactions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  amount DOUBLE NOT NULL,
  type VARCHAR(16) NOT NULL,
  category VARCHAR(128) NOT NULL,
  description TEXT NULL,
  date DATETIME NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  INDEX idx_user_id (user_id),
  CONSTRAINT fk_transactions_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Seed data: users
INSERT INTO users (name, email, password_hash) VALUES
('Alice', 'alice@example.com', '$2a$10$O7MBFQjfWox8yCmy5WXq3eUQAO3SehbGntSOBWY2aKULp9VzrKHFO'),
('Bob', 'bob@example.com', '$2a$10$GQq.VNDvaaE213pQiJJ.meC.aB/8hJMtH9NXMDZW5g98CGAAG.qpi');

-- Seed data: transactions
INSERT INTO transactions (user_id, amount, type, category, description, date) VALUES
(1, 50.75, 'expense', 'Comida', 'Desayuno en cafetería', '2026-05-01 08:15:00'),
(1, 1200.00, 'income', 'Salario', 'Pago mensual', '2026-05-01 00:00:00'),
(1, 15.00, 'expense', 'Transporte', 'Taxi', '2026-05-02 18:30:00'),
(2, 200.00, 'income', 'Freelance', 'Proyecto X', '2026-05-03 10:00:00'),
(2, 45.50, 'expense', 'Comida', 'Almuerzo', '2026-05-04 13:00:00');
