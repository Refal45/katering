-- ============================================================
-- DapurDana - Skema database (22 tabel)
-- Database : katering   | MySQL 8 / MariaDB 10.4+ (XAMPP)
-- Cara pakai: phpMyAdmin > pilih database `katering` > tab Import/SQL
-- ============================================================
CREATE DATABASE IF NOT EXISTS katering CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE katering;
SET FOREIGN_KEY_CHECKS = 0;
SET NAMES utf8mb4;

-- ============ AKUN ============
CREATE TABLE IF NOT EXISTS users (
  id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name               VARCHAR(120) NOT NULL,
  email              VARCHAR(191) NOT NULL,
  phone              VARCHAR(30) NULL,
  password_hash      VARCHAR(255) NOT NULL,
  role               ENUM('owner','admin','kreditur') NOT NULL,
  status             ENUM('menunggu_verifikasi','aktif','nonaktif') NOT NULL DEFAULT 'menunggu_verifikasi',
  avatar_path        VARCHAR(255) NULL,
  notification_prefs JSON NULL,
  email_verified_at  DATETIME NULL,
  failed_login_count INT UNSIGNED NOT NULL DEFAULT 0,
  locked_until       DATETIME NULL,
  last_login_at      DATETIME NULL,
  created_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uq_users_email (email),
  KEY idx_users_role (role)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS password_resets (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  user_id     BIGINT UNSIGNED NOT NULL,
  token_hash  CHAR(64) NOT NULL,
  expires_at  DATETIME NOT NULL,
  used_at     DATETIME NULL,
  created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_pr_token (token_hash),
  CONSTRAINT fk_pr_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============ USAHA ============
CREATE TABLE IF NOT EXISTS businesses (
  id                    BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  owner_id              BIGINT UNSIGNED NOT NULL,
  name                  VARCHAR(150) NOT NULL,
  business_type         VARCHAR(80) NOT NULL DEFAULT 'Katering',
  address               TEXT NULL,
  city                  VARCHAR(80) NULL,
  province              VARCHAR(80) NULL,
  phone                 VARCHAR(30) NULL,
  email                 VARCHAR(191) NULL,
  established_year      SMALLINT UNSIGNED NULL,
  description           TEXT NULL,
  logo_path             VARCHAR(255) NULL,
  opening_balance       DECIMAL(15,2) NOT NULL DEFAULT 0,
  opening_balance_date  DATE NULL,
  status                ENUM('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  created_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  KEY idx_biz_owner (owner_id),
  CONSTRAINT fk_biz_owner FOREIGN KEY (owner_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS business_staff (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id  BIGINT UNSIGNED NOT NULL,
  user_id      BIGINT UNSIGNED NOT NULL,
  status       ENUM('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  assigned_by  BIGINT UNSIGNED NOT NULL,
  assigned_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_staff (business_id, user_id),
  CONSTRAINT fk_bs_biz  FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_bs_user FOREIGN KEY (user_id) REFERENCES users(id),
  CONSTRAINT fk_bs_by   FOREIGN KEY (assigned_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============ KATEGORI ============
CREATE TABLE IF NOT EXISTS categories (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id  BIGINT UNSIGNED NULL,           -- NULL = kategori bawaan sistem
  name         VARCHAR(80) NOT NULL,
  type         ENUM('pemasukan','pengeluaran') NOT NULL,
  is_default   TINYINT(1) NOT NULL DEFAULT 0,
  is_active    TINYINT(1) NOT NULL DEFAULT 1,
  UNIQUE KEY uq_cat (business_id, name, type),
  CONSTRAINT fk_cat_biz FOREIGN KEY (business_id) REFERENCES businesses(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============ PESANAN & PEMBAYARAN ============
CREATE TABLE IF NOT EXISTS orders (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id    BIGINT UNSIGNED NOT NULL,
  order_number   VARCHAR(30) NOT NULL,
  customer_name  VARCHAR(120) NOT NULL,
  customer_phone VARCHAR(30) NULL,
  order_date     DATE NOT NULL,
  event_date     DATE NULL,
  package_name   VARCHAR(120) NULL,
  quantity       INT UNSIGNED NOT NULL DEFAULT 1,
  total_value    DECIMAL(15,2) NOT NULL,
  status         ENUM('baru','diproses','selesai','dibatalkan') NOT NULL DEFAULT 'baru',
  payment_status ENUM('belum_dibayar','uang_muka','dibayar_sebagian','lunas','dikembalikan') NOT NULL DEFAULT 'belum_dibayar',
  notes          TEXT NULL,
  created_by     BIGINT UNSIGNED NOT NULL,
  created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at     DATETIME NULL,
  UNIQUE KEY uq_order_no (business_id, order_number),
  KEY idx_orders_date (business_id, order_date),
  CONSTRAINT fk_ord_biz  FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_ord_user FOREIGN KEY (created_by) REFERENCES users(id),
  CONSTRAINT ck_ord_val CHECK (total_value >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS payments (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  order_id     BIGINT UNSIGNED NOT NULL,
  payment_type ENUM('uang_muka','cicilan','pelunasan','refund') NOT NULL,
  amount       DECIMAL(15,2) NOT NULL,
  paid_at      DATETIME NOT NULL,
  method       ENUM('tunai','transfer','qris','ewallet','lainnya') NOT NULL,
  reference_no VARCHAR(80) NULL,
  notes        VARCHAR(255) NULL,
  status       ENUM('aktif','dibatalkan') NOT NULL DEFAULT 'aktif',
  received_by  BIGINT UNSIGNED NOT NULL,
  created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_pay_order (order_id),
  CONSTRAINT fk_pay_order FOREIGN KEY (order_id) REFERENCES orders(id),
  CONSTRAINT fk_pay_user  FOREIGN KEY (received_by) REFERENCES users(id),
  CONSTRAINT ck_pay_amt CHECK (amount > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============ TRANSAKSI ============
CREATE TABLE IF NOT EXISTS transactions (
  id               BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id      BIGINT UNSIGNED NOT NULL,
  type             ENUM('pemasukan','pengeluaran') NOT NULL,
  category_id      BIGINT UNSIGNED NULL,
  transaction_date DATE NOT NULL,
  amount           DECIMAL(15,2) NOT NULL,
  payment_method   ENUM('tunai','transfer','qris','ewallet','lainnya') NOT NULL DEFAULT 'tunai',
  counterparty     VARCHAR(150) NULL,           -- sumber pemasukan / pemasok
  description      VARCHAR(255) NULL,
  order_id         BIGINT UNSIGNED NULL,
  payment_id       BIGINT UNSIGNED NULL,        -- UNIQUE: satu pembayaran = satu transaksi
  status           ENUM('aktif','dibatalkan') NOT NULL DEFAULT 'aktif',
  void_reason      VARCHAR(255) NULL,
  voided_at        DATETIME NULL,
  idempotency_key  CHAR(36) NULL,
  created_by       BIGINT UNSIGNED NOT NULL,
  updated_by       BIGINT UNSIGNED NULL,
  created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uq_tx_payment (payment_id),
  UNIQUE KEY uq_tx_idem (business_id, idempotency_key),
  KEY idx_tx_period (business_id, transaction_date, type, status),
  KEY idx_tx_cat (business_id, category_id),
  CONSTRAINT fk_tx_biz   FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_tx_cat   FOREIGN KEY (category_id) REFERENCES categories(id),
  CONSTRAINT fk_tx_order FOREIGN KEY (order_id)    REFERENCES orders(id),
  CONSTRAINT fk_tx_pay   FOREIGN KEY (payment_id)  REFERENCES payments(id),
  CONSTRAINT fk_tx_cby   FOREIGN KEY (created_by)  REFERENCES users(id),
  CONSTRAINT ck_tx_amt CHECK (amount > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS transaction_proofs (
  id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id     BIGINT UNSIGNED NOT NULL,
  transaction_id  BIGINT UNSIGNED NULL,
  payment_id      BIGINT UNSIGNED NULL,
  proof_type      ENUM('nota','struk','bukti_transfer','invoice','lainnya') NOT NULL DEFAULT 'nota',
  file_name       VARCHAR(255) NOT NULL,        -- nama asli
  file_path       VARCHAR(255) NOT NULL,        -- nama acak di uploads/
  mime_type       VARCHAR(80) NOT NULL,
  file_size       INT UNSIGNED NOT NULL,
  checksum_sha256 CHAR(64) NOT NULL,
  ocr_text        MEDIUMTEXT NULL,
  uploaded_by     BIGINT UNSIGNED NOT NULL,
  created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  deleted_at      DATETIME NULL,
  KEY idx_proof_tx (transaction_id),
  KEY idx_proof_sum (business_id, checksum_sha256),
  CONSTRAINT fk_pf_biz FOREIGN KEY (business_id)   REFERENCES businesses(id),
  CONSTRAINT fk_pf_tx  FOREIGN KEY (transaction_id) REFERENCES transactions(id),
  CONSTRAINT fk_pf_pay FOREIGN KEY (payment_id)     REFERENCES payments(id),
  CONSTRAINT fk_pf_usr FOREIGN KEY (uploaded_by)    REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============ LAPORAN ============
CREATE TABLE IF NOT EXISTS financial_reports (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id    BIGINT UNSIGNED NOT NULL,
  report_type    ENUM('pemasukan','pengeluaran','laba_rugi','arus_kas','harian','bulanan') NOT NULL,
  period_start   DATE NOT NULL,
  period_end     DATE NOT NULL,
  total_income   DECIMAL(15,2) NOT NULL DEFAULT 0,
  total_expense  DECIMAL(15,2) NOT NULL DEFAULT 0,
  net_amount     DECIMAL(15,2) NOT NULL DEFAULT 0,
  data_snapshot  JSON NOT NULL,                 -- angka & rincian saat dibuat
  completeness   JSON NULL,                     -- hasil pemeriksaan kelengkapan
  file_path      VARCHAR(255) NULL,             -- PDF
  generated_by   BIGINT UNSIGNED NOT NULL,
  generated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_rep (business_id, report_type, period_start, period_end),
  CONSTRAINT fk_rep_biz FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_rep_usr FOREIGN KEY (generated_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============ PEMBIAYAAN ============
CREATE TABLE IF NOT EXISTS financing_institutions (
  id                BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name              VARCHAR(150) NOT NULL,
  institution_type  VARCHAR(60) NULL,           -- bank, koperasi, fintech, dll.
  description       TEXT NULL,
  contact_email     VARCHAR(191) NULL,
  contact_phone     VARCHAR(30) NULL,
  address           TEXT NULL,
  min_amount        DECIMAL(15,2) NULL,
  max_amount        DECIMAL(15,2) NULL,
  min_tenor_months  SMALLINT UNSIGNED NULL,
  max_tenor_months  SMALLINT UNSIGNED NULL,
  required_documents JSON NULL,
  logo_path         VARCHAR(255) NULL,
  is_active         TINYINT(1) NOT NULL DEFAULT 1,
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS institution_staff (
  id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  institution_id BIGINT UNSIGNED NOT NULL,
  user_id       BIGINT UNSIGNED NOT NULL,
  position      VARCHAR(80) NULL,
  is_manager    TINYINT(1) NOT NULL DEFAULT 0,
  status        ENUM('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_inst_staff (institution_id, user_id),
  CONSTRAINT fk_is_inst FOREIGN KEY (institution_id) REFERENCES financing_institutions(id),
  CONSTRAINT fk_is_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS financing_applications (
  id                  BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_number  VARCHAR(30) NOT NULL,
  business_id         BIGINT UNSIGNED NOT NULL,
  institution_id      BIGINT UNSIGNED NOT NULL,
  requested_by        BIGINT UNSIGNED NOT NULL,
  assigned_to         BIGINT UNSIGNED NULL,     -- petugas kreditur
  amount_requested    DECIMAL(15,2) NOT NULL,
  purpose             VARCHAR(255) NOT NULL,
  tenor_months        SMALLINT UNSIGNED NOT NULL,
  report_period_start DATE NULL,
  report_period_end   DATE NULL,
  status ENUM('draft','diajukan','menunggu_pemeriksaan','memerlukan_dokumen_tambahan',
              'sedang_dianalisis','disetujui','ditolak','dibatalkan') NOT NULL DEFAULT 'draft',
  submitted_at        DATETIME NULL,
  closed_at           DATETIME NULL,
  created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uq_app_no (application_number),
  KEY idx_app_inst (institution_id, status),
  KEY idx_app_biz (business_id, status),
  CONSTRAINT fk_app_biz  FOREIGN KEY (business_id)    REFERENCES businesses(id),
  CONSTRAINT fk_app_inst FOREIGN KEY (institution_id) REFERENCES financing_institutions(id),
  CONSTRAINT fk_app_req  FOREIGN KEY (requested_by)   REFERENCES users(id),
  CONSTRAINT fk_app_asg  FOREIGN KEY (assigned_to)    REFERENCES users(id),
  CONSTRAINT ck_app_amt CHECK (amount_requested > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS financing_consents (
  id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id     BIGINT UNSIGNED NOT NULL,
  granted_by         BIGINT UNSIGNED NOT NULL,
  share_profile      TINYINT(1) NOT NULL DEFAULT 1,
  share_reports      TINYINT(1) NOT NULL DEFAULT 1,
  share_proofs       TINYINT(1) NOT NULL DEFAULT 0,
  share_ai_analysis  TINYINT(1) NOT NULL DEFAULT 0,
  data_period_start  DATE NOT NULL,
  data_period_end    DATE NOT NULL,
  consent_version    VARCHAR(20) NOT NULL,
  ip_address         VARCHAR(45) NULL,
  granted_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  revoked_at         DATETIME NULL,
  KEY idx_cons_app (application_id),
  CONSTRAINT fk_cons_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_cons_usr FOREIGN KEY (granted_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS financing_document_requests (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id BIGINT UNSIGNED NOT NULL,
  requested_by   BIGINT UNSIGNED NOT NULL,
  document_name  VARCHAR(150) NOT NULL,
  note           VARCHAR(255) NULL,
  due_date       DATE NULL,
  status         ENUM('menunggu','dipenuhi','dibatalkan') NOT NULL DEFAULT 'menunggu',
  created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  fulfilled_at   DATETIME NULL,
  CONSTRAINT fk_dr_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_dr_usr FOREIGN KEY (requested_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS financing_documents (
  id                  BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id      BIGINT UNSIGNED NOT NULL,
  request_id          BIGINT UNSIGNED NULL,
  document_type       ENUM('ktp','npwp','nib_izin_usaha','rekening_koran','foto_usaha','surat_pernyataan','lainnya') NOT NULL,
  file_name           VARCHAR(255) NOT NULL,
  file_path           VARCHAR(255) NOT NULL,
  mime_type           VARCHAR(80) NOT NULL,
  file_size           INT UNSIGNED NOT NULL,
  verification_status ENUM('belum_diperiksa','sesuai','tidak_sesuai','perlu_ulang') NOT NULL DEFAULT 'belum_diperiksa',
  verified_by         BIGINT UNSIGNED NULL,
  verified_at         DATETIME NULL,
  uploaded_by         BIGINT UNSIGNED NOT NULL,
  created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_fd_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_fd_req FOREIGN KEY (request_id) REFERENCES financing_document_requests(id),
  CONSTRAINT fk_fd_vby FOREIGN KEY (verified_by) REFERENCES users(id),
  CONSTRAINT fk_fd_upl FOREIGN KEY (uploaded_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS credit_analyses (
  id                     BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id         BIGINT UNSIGNED NOT NULL,
  analysis_type          ENUM('ai','manual') NOT NULL,
  analyzed_by            BIGINT UNSIGNED NULL,   -- pemicu (ai) atau pemeriksa (manual)
  period_start           DATE NULL,
  period_end             DATE NULL,
  indicators             JSON NULL,
  supporting_factors     JSON NULL,
  review_points          JSON NULL,
  data_limitations       TEXT NULL,
  verification_checklist JSON NULL,
  summary                TEXT NULL,
  model_version          VARCHAR(40) NULL,
  status                 ENUM('berjalan','selesai','gagal') NOT NULL DEFAULT 'selesai',
  created_at             DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_ca_app (application_id, analysis_type),
  CONSTRAINT fk_ca_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_ca_usr FOREIGN KEY (analyzed_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS financing_decisions (
  id                    BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id        BIGINT UNSIGNED NOT NULL,
  decided_by            BIGINT UNSIGNED NOT NULL,
  decision              ENUM('disetujui','ditolak') NOT NULL,
  approved_amount       DECIMAL(15,2) NULL,
  approved_tenor_months SMALLINT UNSIGNED NULL,
  reason                TEXT NOT NULL,
  notes                 TEXT NULL,
  ai_analysis_id        BIGINT UNSIGNED NULL,   -- rujukan analisis yang ditinjau (opsional)
  decided_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_dec_app (application_id),
  CONSTRAINT fk_dec_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_dec_usr FOREIGN KEY (decided_by) REFERENCES users(id),
  CONSTRAINT fk_dec_ai  FOREIGN KEY (ai_analysis_id) REFERENCES credit_analyses(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============ AI ============
CREATE TABLE IF NOT EXISTS ai_insights (
  id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id   BIGINT UNSIGNED NOT NULL,
  user_id       BIGINT UNSIGNED NOT NULL,
  module        ENUM('business_assistant') NOT NULL DEFAULT 'business_assistant',
  insight_type  ENUM('tren','biaya','performa','pesanan','saran') NOT NULL,
  period_start  DATE NOT NULL,
  period_end    DATE NOT NULL,
  input_summary JSON NULL,
  content       TEXT NOT NULL,
  limitations   TEXT NULL,
  model_version VARCHAR(40) NULL,
  created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_ai_biz (business_id, created_at),
  CONSTRAINT fk_ai_biz FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_ai_usr FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS ai_transaction_suggestions (
  id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id     BIGINT UNSIGNED NOT NULL,
  transaction_id  BIGINT UNSIGNED NULL,
  proof_id        BIGINT UNSIGNED NULL,
  suggestion_type ENUM('kategori','duplikat','anomali','data_tidak_lengkap','ocr','ringkasan') NOT NULL,
  suggested_value JSON NULL,
  message         VARCHAR(500) NOT NULL,
  confidence      DECIMAL(4,3) NULL,
  status          ENUM('menunggu','diterima','diubah','ditolak') NOT NULL DEFAULT 'menunggu',
  reviewed_by     BIGINT UNSIGNED NULL,
  reviewed_at     DATETIME NULL,
  model_version   VARCHAR(40) NULL,
  created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_ats (business_id, status),
  CONSTRAINT fk_ats_biz FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_ats_tx  FOREIGN KEY (transaction_id) REFERENCES transactions(id),
  CONSTRAINT fk_ats_pf  FOREIGN KEY (proof_id) REFERENCES transaction_proofs(id),
  CONSTRAINT fk_ats_usr FOREIGN KEY (reviewed_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============ NOTIFIKASI & AUDIT ============
CREATE TABLE IF NOT EXISTS notifications (
  id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  user_id       BIGINT UNSIGNED NOT NULL,
  type          VARCHAR(50) NOT NULL,
  title         VARCHAR(150) NOT NULL,
  message       VARCHAR(500) NOT NULL,
  link_url      VARCHAR(255) NULL,
  related_type  VARCHAR(50) NULL,
  related_id    BIGINT UNSIGNED NULL,
  is_read       TINYINT(1) NOT NULL DEFAULT 0,
  read_at       DATETIME NULL,
  created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_notif_user (user_id, is_read, created_at),
  CONSTRAINT fk_notif_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS activity_logs (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  user_id      BIGINT UNSIGNED NULL,
  business_id  BIGINT UNSIGNED NULL,
  action       VARCHAR(60) NOT NULL,            -- mis. transaction.update
  entity_type  VARCHAR(50) NULL,
  entity_id    BIGINT UNSIGNED NULL,
  old_values   JSON NULL,
  new_values   JSON NULL,
  ip_address   VARCHAR(45) NULL,
  user_agent   VARCHAR(255) NULL,
  created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_log_entity (entity_type, entity_id),
  KEY idx_log_user (user_id, created_at),
  KEY idx_log_biz (business_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

SET FOREIGN_KEY_CHECKS = 1;

-- ============ DATA AWAL: KATEGORI BAWAAN (aman diimpor ulang) ============
INSERT INTO categories (business_id, name, type, is_default, is_active)
SELECT NULL, t.name, t.type, 1, 1 FROM (
  SELECT 'Penjualan Katering' AS name, 'pemasukan' AS type UNION ALL
  SELECT 'Uang Muka','pemasukan' UNION ALL
  SELECT 'Pelunasan','pemasukan' UNION ALL
  SELECT 'Pemasukan Lain','pemasukan' UNION ALL
  SELECT 'Bahan Baku','pengeluaran' UNION ALL
  SELECT 'Kemasan','pengeluaran' UNION ALL
  SELECT 'Transportasi','pengeluaran' UNION ALL
  SELECT 'Gas','pengeluaran' UNION ALL
  SELECT 'Listrik/Air','pengeluaran' UNION ALL
  SELECT 'Tenaga Kerja','pengeluaran' UNION ALL
  SELECT 'Peralatan','pengeluaran' UNION ALL
  SELECT 'Sewa','pengeluaran' UNION ALL
  SELECT 'Pemasaran','pengeluaran' UNION ALL
  SELECT 'Lainnya','pengeluaran'
) t
WHERE NOT EXISTS (SELECT 1 FROM categories c WHERE c.business_id IS NULL AND c.name = t.name AND c.type = t.type);
