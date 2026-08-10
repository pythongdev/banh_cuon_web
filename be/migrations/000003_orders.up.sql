CREATE TABLE orders (
  id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  code              VARCHAR(24) NOT NULL UNIQUE,
  channel           ENUM('web','qr_table','staff_pos') NOT NULL,
  fulfillment       ENUM('delivery','pickup','dine_in') NOT NULL,
  table_session_id  BIGINT UNSIGNED NULL,
  created_by_staff  BIGINT UNSIGNED NULL,
  customer_name     VARCHAR(150),
  customer_phone    VARCHAR(20),
  address_line      VARCHAR(500),
  pickup_at         DATETIME NULL,
  note              TEXT,
  status            ENUM('pending','confirmed','preparing','ready','served',
                         'delivering','completed','cancelled') NOT NULL DEFAULT 'pending',
  subtotal          INT UNSIGNED NOT NULL,
  shipping_fee      INT UNSIGNED NOT NULL DEFAULT 0,
  discount          INT UNSIGNED NOT NULL DEFAULT 0,
  total             INT UNSIGNED NOT NULL,
  cancel_reason     VARCHAR(300),
  created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_order_session FOREIGN KEY (table_session_id) REFERENCES table_sessions(id),
  CONSTRAINT fk_order_staff   FOREIGN KEY (created_by_staff) REFERENCES staff(id),
  CONSTRAINT chk_order_dinein CHECK (
    (fulfillment = 'dine_in' AND table_session_id IS NOT NULL)
    OR (fulfillment <> 'dine_in' AND customer_phone IS NOT NULL)
  ),
  INDEX idx_orders_status_created (status, created_at),
  INDEX idx_orders_session (table_session_id),
  INDEX idx_orders_phone (customer_phone)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_items (
  id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_id        BIGINT UNSIGNED NOT NULL,
  product_id      BIGINT UNSIGNED,
  product_name    VARCHAR(200)  NOT NULL,
  is_combo        BOOLEAN NOT NULL DEFAULT FALSE,
  base_price      INT UNSIGNED  NOT NULL,
  options_price   INT UNSIGNED  NOT NULL DEFAULT 0,
  unit_price      INT UNSIGNED  NOT NULL,
  quantity        SMALLINT UNSIGNED NOT NULL,
  line_total      INT UNSIGNED  NOT NULL,
  note            VARCHAR(300),
  CONSTRAINT fk_items_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
  INDEX idx_items_order (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_item_options (
  id             BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_item_id  BIGINT UNSIGNED NOT NULL,
  group_name     VARCHAR(120) NOT NULL,
  option_name    VARCHAR(120) NOT NULL,
  price_delta    INT NOT NULL DEFAULT 0,
  CONSTRAINT fk_itemopt_item FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE CASCADE,
  INDEX idx_itemopt_item (order_item_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_tasks (
  id             BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_id       BIGINT UNSIGNED NOT NULL,
  order_item_id  BIGINT UNSIGNED NULL,
  station        ENUM('quay','trang_banh','gap_banh','canh','don_ban') NOT NULL,
  step_order     TINYINT UNSIGNED NOT NULL DEFAULT 1,
  label          VARCHAR(300) NOT NULL,
  quantity       SMALLINT UNSIGNED NOT NULL DEFAULT 1,
  status         ENUM('waiting','todo','doing','done','cancelled') NOT NULL DEFAULT 'todo',
  assigned_to    BIGINT UNSIGNED NULL,
  started_at     TIMESTAMP NULL,
  done_at        TIMESTAMP NULL,
  created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_task_order    FOREIGN KEY (order_id)      REFERENCES orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_task_item     FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE CASCADE,
  CONSTRAINT fk_task_assignee FOREIGN KEY (assigned_to)   REFERENCES staff(id),
  INDEX idx_task_station_status (station, status, created_at),
  INDEX idx_task_order (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payments (
  id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_id          BIGINT UNSIGNED NULL,
  table_session_id  BIGINT UNSIGNED NULL,
  method            ENUM('cash','bank_transfer') NOT NULL,
  amount            INT UNSIGNED NOT NULL,
  status            ENUM('pending','paid','failed','refunded') NOT NULL DEFAULT 'pending',
  reference         VARCHAR(120),
  received_by       BIGINT UNSIGNED NULL,
  paid_at           TIMESTAMP NULL,
  created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_pay_order   FOREIGN KEY (order_id)         REFERENCES orders(id),
  CONSTRAINT fk_pay_session FOREIGN KEY (table_session_id) REFERENCES table_sessions(id),
  CONSTRAINT fk_pay_staff   FOREIGN KEY (received_by)      REFERENCES staff(id),
  CONSTRAINT chk_pay_target CHECK (
    (order_id IS NOT NULL) + (table_session_id IS NOT NULL) = 1
  ),
  INDEX idx_pay_session (table_session_id),
  INDEX idx_pay_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_status_history (
  id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_id    BIGINT UNSIGNED NOT NULL,
  from_status VARCHAR(20),
  to_status   VARCHAR(20) NOT NULL,
  changed_by  BIGINT UNSIGNED NULL,
  created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_history_order FOREIGN KEY (order_id)   REFERENCES orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_history_staff FOREIGN KEY (changed_by) REFERENCES staff(id),
  INDEX idx_history_order (order_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE store_settings (
  id                  TINYINT UNSIGNED PRIMARY KEY DEFAULT 1,
  store_name          VARCHAR(200) NOT NULL DEFAULT 'Bánh cuốn Bà Thanh Cao Bằng',
  hotline             VARCHAR(20),
  address             VARCHAR(500),
  logo_url            VARCHAR(500),
  is_accepting_orders BOOLEAN NOT NULL DEFAULT TRUE,
  open_time           TIME NOT NULL DEFAULT '06:00:00',
  close_time          TIME NOT NULL DEFAULT '11:00:00',
  min_order_amount    INT UNSIGNED NOT NULL DEFAULT 0,
  default_ship_fee    INT UNSIGNED NOT NULL DEFAULT 0,
  free_ship_threshold INT UNSIGNED NOT NULL DEFAULT 0,
  bank_name           VARCHAR(120),
  bank_account_no     VARCHAR(40),
  bank_account_name   VARCHAR(150),
  updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT chk_settings_singleton CHECK (id = 1)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
