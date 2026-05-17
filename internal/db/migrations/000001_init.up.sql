CREATE TABLE IF NOT EXISTS operation_types (
    operation_type_id INT NOT NULL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    sign_rule ENUM('negative', 'positive') NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO operation_types (operation_type_id, name, sign_rule) VALUES
    (1, 'Normal Purchase', 'negative'),
    (2, 'Purchase with installments', 'negative'),
    (3, 'Withdrawal', 'negative'),
    (4, 'Credit Voucher', 'positive')
ON DUPLICATE KEY UPDATE name = VALUES(name), sign_rule = VALUES(sign_rule);

CREATE TABLE IF NOT EXISTS accounts (
    account_id CHAR(36) NOT NULL PRIMARY KEY,
    document_number VARCHAR(32) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_accounts_document_number (document_number)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS transactions (
    transaction_id CHAR(36) NOT NULL PRIMARY KEY,
    account_id CHAR(36) NOT NULL,
    operation_type_id INT NOT NULL,
    amount DECIMAL(15, 2) NOT NULL,
    event_date DATETIME(6) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_transactions_account FOREIGN KEY (account_id) REFERENCES accounts (account_id),
    CONSTRAINT fk_transactions_operation_type FOREIGN KEY (operation_type_id) REFERENCES operation_types (operation_type_id),
    INDEX idx_transactions_account_id (account_id),
    INDEX idx_transactions_event_date (event_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
