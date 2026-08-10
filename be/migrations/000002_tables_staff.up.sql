CREATE TABLE tables (
  id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  name        VARCHAR(40) NOT NULL UNIQUE,
  qr_token    CHAR(32) NOT NULL UNIQUE,
  seats       TINYINT UNSIGNED NOT NULL DEFAULT 4,
  status      ENUM('free','occupied','needs_cleaning') NOT NULL DEFAULT 'free',
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order  INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE staff (
  id             BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  username       VARCHAR(80) NOT NULL UNIQUE,
  password_hash  VARCHAR(255) NOT NULL,
  full_name      VARCHAR(150) NOT NULL,
  role           ENUM('owner','quay','trang_banh','gap_banh','canh','don_ban') NOT NULL,
  pin_hash       CHAR(60),
  is_active      BOOLEAN NOT NULL DEFAULT TRUE,
  created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE table_sessions (
  id           BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  table_id     BIGINT UNSIGNED NOT NULL,
  code         VARCHAR(24) NOT NULL UNIQUE,
  status       ENUM('open','billing','closed','cancelled') NOT NULL DEFAULT 'open',
  guest_count  TINYINT UNSIGNED NOT NULL DEFAULT 1,
  subtotal     INT UNSIGNED NOT NULL DEFAULT 0,
  discount     INT UNSIGNED NOT NULL DEFAULT 0,
  total        INT UNSIGNED NOT NULL DEFAULT 0,
  opened_by    BIGINT UNSIGNED,
  closed_by    BIGINT UNSIGNED,
  opened_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  closed_at    TIMESTAMP NULL,
  -- Chặn ở tầng DB: mỗi bàn tối đa 1 phiên đang mở.
  -- ĐỪNG COPY DÒNG DƯỚI. Bản này có lỗi F-01: chỉ tính 'open' nên bàn chuyển sang
  -- 'billing' là ràng buộc UNIQUE nhả ra → mở được phiên thứ hai → thu thiếu tiền.
  -- Giữ nguyên vì migration này đã chạy ở các máy khác; bản đúng
  -- IF(status IN ('open','billing'), …) nằm ở 000004_fix_open_key.up.sql.
  open_key     BIGINT UNSIGNED GENERATED ALWAYS AS (IF(status = 'open', table_id, NULL)) STORED,
  CONSTRAINT fk_session_table  FOREIGN KEY (table_id)  REFERENCES tables(id),
  CONSTRAINT fk_session_opener FOREIGN KEY (opened_by) REFERENCES staff(id),
  CONSTRAINT fk_session_closer FOREIGN KEY (closed_by) REFERENCES staff(id),
  UNIQUE KEY uq_session_one_open (open_key),
  INDEX idx_session_table_status (table_id, status),
  INDEX idx_session_opened (opened_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
