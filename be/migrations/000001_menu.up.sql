CREATE TABLE categories (
  id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  name        VARCHAR(120) NOT NULL,
  slug        VARCHAR(140) NOT NULL UNIQUE,
  sort_order  INT NOT NULL DEFAULT 0,
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE products (
  id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  category_id   BIGINT UNSIGNED NOT NULL,
  name          VARCHAR(200) NOT NULL,
  slug          VARCHAR(220) NOT NULL UNIQUE,
  description   TEXT,
  image_url     VARCHAR(500),
  base_price    INT UNSIGNED NOT NULL,
  unit          VARCHAR(30) NOT NULL DEFAULT 'suất',
  is_combo      BOOLEAN NOT NULL DEFAULT FALSE,
  is_available  BOOLEAN NOT NULL DEFAULT TRUE,
  is_featured   BOOLEAN NOT NULL DEFAULT FALSE,
  sort_order    INT NOT NULL DEFAULT 0,
  created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_products_category FOREIGN KEY (category_id) REFERENCES categories(id),
  INDEX idx_products_category (category_id, is_available, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE product_option_groups (
  id                   BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  product_id           BIGINT UNSIGNED NOT NULL,
  name                 VARCHAR(120) NOT NULL,
  code                 VARCHAR(40)  NOT NULL,
  min_select           TINYINT UNSIGNED NOT NULL DEFAULT 1,
  max_select           TINYINT UNSIGNED NOT NULL DEFAULT 1,
  depends_on_option_id BIGINT UNSIGNED NULL,
  sort_order           INT NOT NULL DEFAULT 0,
  CONSTRAINT fk_optgroup_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
  UNIQUE KEY uq_optgroup_product_code (product_id, code),
  INDEX idx_optgroup_product (product_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE product_options (
  id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  group_id      BIGINT UNSIGNED NOT NULL,
  name          VARCHAR(120) NOT NULL,
  code          VARCHAR(40)  NOT NULL,
  price_delta   INT NOT NULL DEFAULT 0,
  is_default    BOOLEAN NOT NULL DEFAULT FALSE,
  is_available  BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order    INT NOT NULL DEFAULT 0,
  CONSTRAINT fk_option_group FOREIGN KEY (group_id) REFERENCES product_option_groups(id) ON DELETE CASCADE,
  UNIQUE KEY uq_option_group_code (group_id, code),
  INDEX idx_option_group (group_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE product_option_groups
  ADD CONSTRAINT fk_optgroup_depends
  FOREIGN KEY (depends_on_option_id) REFERENCES product_options(id) ON DELETE SET NULL;

CREATE TABLE product_components (
  id                    BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  combo_product_id      BIGINT UNSIGNED NOT NULL,
  component_product_id  BIGINT UNSIGNED NOT NULL,
  quantity              SMALLINT UNSIGNED NOT NULL DEFAULT 1,
  inherits_options      BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order            INT NOT NULL DEFAULT 0,
  CONSTRAINT fk_comp_combo     FOREIGN KEY (combo_product_id)     REFERENCES products(id) ON DELETE CASCADE,
  CONSTRAINT fk_comp_component FOREIGN KEY (component_product_id) REFERENCES products(id),
  INDEX idx_comp_combo (combo_product_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE product_stations (
  id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  product_id  BIGINT UNSIGNED NOT NULL,
  station     ENUM('quay','trang_banh','gap_banh','canh','don_ban') NOT NULL,
  step_order  TINYINT UNSIGNED NOT NULL DEFAULT 1,
  CONSTRAINT fk_prodstation_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
  UNIQUE KEY uq_prodstation (product_id, station)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
