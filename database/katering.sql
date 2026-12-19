-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: 127.0.0.1
-- Waktu pembuatan: 19 Des 2026 pada 02.14
-- Versi server: 10.4.32-MariaDB
-- Versi PHP: 8.3.23

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Database: `katering`
--

-- --------------------------------------------------------

--
-- Struktur dari tabel `activity_logs`
--

CREATE TABLE `activity_logs` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED DEFAULT NULL,
  `business_id` bigint(20) UNSIGNED DEFAULT NULL,
  `action` varchar(60) NOT NULL,
  `entity_type` varchar(50) DEFAULT NULL,
  `entity_id` bigint(20) UNSIGNED DEFAULT NULL,
  `old_values` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`old_values`)),
  `new_values` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`new_values`)),
  `ip_address` varchar(45) DEFAULT NULL,
  `user_agent` varchar(255) DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `ai_insights`
--

CREATE TABLE `ai_insights` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED NOT NULL,
  `module` enum('business_assistant') NOT NULL DEFAULT 'business_assistant',
  `insight_type` enum('tren','biaya','performa','pesanan','saran') NOT NULL,
  `period_start` date NOT NULL,
  `period_end` date NOT NULL,
  `input_summary` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`input_summary`)),
  `content` text NOT NULL,
  `limitations` text DEFAULT NULL,
  `model_version` varchar(40) DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `ai_transaction_suggestions`
--

CREATE TABLE `ai_transaction_suggestions` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `transaction_id` bigint(20) UNSIGNED DEFAULT NULL,
  `proof_id` bigint(20) UNSIGNED DEFAULT NULL,
  `suggestion_type` enum('kategori','duplikat','anomali','data_tidak_lengkap','ocr','ringkasan') NOT NULL,
  `suggested_value` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`suggested_value`)),
  `message` varchar(500) NOT NULL,
  `confidence` decimal(4,3) DEFAULT NULL,
  `status` enum('menunggu','diterima','diubah','ditolak') NOT NULL DEFAULT 'menunggu',
  `reviewed_by` bigint(20) UNSIGNED DEFAULT NULL,
  `reviewed_at` datetime DEFAULT NULL,
  `model_version` varchar(40) DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `businesses`
--

CREATE TABLE `businesses` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `owner_id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(150) NOT NULL,
  `business_type` varchar(80) NOT NULL DEFAULT 'Katering',
  `address` text DEFAULT NULL,
  `city` varchar(80) DEFAULT NULL,
  `province` varchar(80) DEFAULT NULL,
  `phone` varchar(30) DEFAULT NULL,
  `email` varchar(191) DEFAULT NULL,
  `established_year` smallint(5) UNSIGNED DEFAULT NULL,
  `description` text DEFAULT NULL,
  `logo_path` varchar(255) DEFAULT NULL,
  `opening_balance` decimal(15,2) NOT NULL DEFAULT 0.00,
  `opening_balance_date` date DEFAULT NULL,
  `status` enum('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `business_staff`
--

CREATE TABLE `business_staff` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED NOT NULL,
  `status` enum('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  `assigned_by` bigint(20) UNSIGNED NOT NULL,
  `assigned_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `categories`
--

CREATE TABLE `categories` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED DEFAULT NULL,
  `name` varchar(80) NOT NULL,
  `type` enum('pemasukan','pengeluaran') NOT NULL,
  `is_default` tinyint(1) NOT NULL DEFAULT 0,
  `is_active` tinyint(1) NOT NULL DEFAULT 1
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

--
-- Dumping data untuk tabel `categories`
--

INSERT INTO `categories` (`id`, `business_id`, `name`, `type`, `is_default`, `is_active`) VALUES
(1, NULL, 'Penjualan Katering', 'pemasukan', 1, 1),
(2, NULL, 'Uang Muka', 'pemasukan', 1, 1),
(3, NULL, 'Pelunasan', 'pemasukan', 1, 1),
(4, NULL, 'Pemasukan Lain', 'pemasukan', 1, 1),
(5, NULL, 'Bahan Baku', 'pengeluaran', 1, 1),
(6, NULL, 'Kemasan', 'pengeluaran', 1, 1),
(7, NULL, 'Transportasi', 'pengeluaran', 1, 1),
(8, NULL, 'Gas', 'pengeluaran', 1, 1),
(9, NULL, 'Listrik/Air', 'pengeluaran', 1, 1),
(10, NULL, 'Tenaga Kerja', 'pengeluaran', 1, 1),
(11, NULL, 'Peralatan', 'pengeluaran', 1, 1),
(12, NULL, 'Sewa', 'pengeluaran', 1, 1),
(13, NULL, 'Pemasaran', 'pengeluaran', 1, 1),
(14, NULL, 'Lainnya', 'pengeluaran', 1, 1);

-- --------------------------------------------------------

--
-- Struktur dari tabel `credit_analyses`
--

CREATE TABLE `credit_analyses` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `application_id` bigint(20) UNSIGNED NOT NULL,
  `analysis_type` enum('ai','manual') NOT NULL,
  `analyzed_by` bigint(20) UNSIGNED DEFAULT NULL,
  `period_start` date DEFAULT NULL,
  `period_end` date DEFAULT NULL,
  `indicators` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`indicators`)),
  `supporting_factors` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`supporting_factors`)),
  `review_points` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`review_points`)),
  `data_limitations` text DEFAULT NULL,
  `verification_checklist` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`verification_checklist`)),
  `summary` text DEFAULT NULL,
  `model_version` varchar(40) DEFAULT NULL,
  `status` enum('berjalan','selesai','gagal') NOT NULL DEFAULT 'selesai',
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `financial_reports`
--

CREATE TABLE `financial_reports` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `report_type` enum('pemasukan','pengeluaran','laba_rugi','arus_kas','harian','bulanan') NOT NULL,
  `period_start` date NOT NULL,
  `period_end` date NOT NULL,
  `total_income` decimal(15,2) NOT NULL DEFAULT 0.00,
  `total_expense` decimal(15,2) NOT NULL DEFAULT 0.00,
  `net_amount` decimal(15,2) NOT NULL DEFAULT 0.00,
  `data_snapshot` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL CHECK (json_valid(`data_snapshot`)),
  `completeness` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`completeness`)),
  `file_path` varchar(255) DEFAULT NULL,
  `generated_by` bigint(20) UNSIGNED NOT NULL,
  `generated_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `financing_applications`
--

CREATE TABLE `financing_applications` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `application_number` varchar(30) NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `institution_id` bigint(20) UNSIGNED NOT NULL,
  `requested_by` bigint(20) UNSIGNED NOT NULL,
  `assigned_to` bigint(20) UNSIGNED DEFAULT NULL,
  `amount_requested` decimal(15,2) NOT NULL,
  `purpose` varchar(255) NOT NULL,
  `tenor_months` smallint(5) UNSIGNED NOT NULL,
  `report_period_start` date DEFAULT NULL,
  `report_period_end` date DEFAULT NULL,
  `status` enum('draft','diajukan','menunggu_pemeriksaan','memerlukan_dokumen_tambahan','sedang_dianalisis','disetujui','ditolak','dibatalkan') NOT NULL DEFAULT 'draft',
  `submitted_at` datetime DEFAULT NULL,
  `closed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp()
) ;

-- --------------------------------------------------------

--
-- Struktur dari tabel `financing_consents`
--

CREATE TABLE `financing_consents` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `application_id` bigint(20) UNSIGNED NOT NULL,
  `granted_by` bigint(20) UNSIGNED NOT NULL,
  `share_profile` tinyint(1) NOT NULL DEFAULT 1,
  `share_reports` tinyint(1) NOT NULL DEFAULT 1,
  `share_proofs` tinyint(1) NOT NULL DEFAULT 0,
  `share_ai_analysis` tinyint(1) NOT NULL DEFAULT 0,
  `data_period_start` date NOT NULL,
  `data_period_end` date NOT NULL,
  `consent_version` varchar(20) NOT NULL,
  `ip_address` varchar(45) DEFAULT NULL,
  `granted_at` datetime NOT NULL DEFAULT current_timestamp(),
  `revoked_at` datetime DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `financing_decisions`
--

CREATE TABLE `financing_decisions` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `application_id` bigint(20) UNSIGNED NOT NULL,
  `decided_by` bigint(20) UNSIGNED NOT NULL,
  `decision` enum('disetujui','ditolak') NOT NULL,
  `approved_amount` decimal(15,2) DEFAULT NULL,
  `approved_tenor_months` smallint(5) UNSIGNED DEFAULT NULL,
  `reason` text NOT NULL,
  `notes` text DEFAULT NULL,
  `ai_analysis_id` bigint(20) UNSIGNED DEFAULT NULL,
  `decided_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `financing_documents`
--

CREATE TABLE `financing_documents` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `application_id` bigint(20) UNSIGNED NOT NULL,
  `request_id` bigint(20) UNSIGNED DEFAULT NULL,
  `document_type` enum('ktp','npwp','nib_izin_usaha','rekening_koran','foto_usaha','surat_pernyataan','lainnya') NOT NULL,
  `file_name` varchar(255) NOT NULL,
  `file_path` varchar(255) NOT NULL,
  `mime_type` varchar(80) NOT NULL,
  `file_size` int(10) UNSIGNED NOT NULL,
  `verification_status` enum('belum_diperiksa','sesuai','tidak_sesuai','perlu_ulang') NOT NULL DEFAULT 'belum_diperiksa',
  `verified_by` bigint(20) UNSIGNED DEFAULT NULL,
  `verified_at` datetime DEFAULT NULL,
  `uploaded_by` bigint(20) UNSIGNED NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `financing_document_requests`
--

CREATE TABLE `financing_document_requests` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `application_id` bigint(20) UNSIGNED NOT NULL,
  `requested_by` bigint(20) UNSIGNED NOT NULL,
  `document_name` varchar(150) NOT NULL,
  `note` varchar(255) DEFAULT NULL,
  `due_date` date DEFAULT NULL,
  `status` enum('menunggu','dipenuhi','dibatalkan') NOT NULL DEFAULT 'menunggu',
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `fulfilled_at` datetime DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `financing_institutions`
--

CREATE TABLE `financing_institutions` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(150) NOT NULL,
  `institution_type` varchar(60) DEFAULT NULL,
  `description` text DEFAULT NULL,
  `contact_email` varchar(191) DEFAULT NULL,
  `contact_phone` varchar(30) DEFAULT NULL,
  `address` text DEFAULT NULL,
  `min_amount` decimal(15,2) DEFAULT NULL,
  `max_amount` decimal(15,2) DEFAULT NULL,
  `min_tenor_months` smallint(5) UNSIGNED DEFAULT NULL,
  `max_tenor_months` smallint(5) UNSIGNED DEFAULT NULL,
  `required_documents` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`required_documents`)),
  `logo_path` varchar(255) DEFAULT NULL,
  `is_active` tinyint(1) NOT NULL DEFAULT 1,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `institution_staff`
--

CREATE TABLE `institution_staff` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `institution_id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED NOT NULL,
  `position` varchar(80) DEFAULT NULL,
  `is_manager` tinyint(1) NOT NULL DEFAULT 0,
  `status` enum('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `notifications`
--

CREATE TABLE `notifications` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED NOT NULL,
  `type` varchar(50) NOT NULL,
  `title` varchar(150) NOT NULL,
  `message` varchar(500) NOT NULL,
  `link_url` varchar(255) DEFAULT NULL,
  `related_type` varchar(50) DEFAULT NULL,
  `related_id` bigint(20) UNSIGNED DEFAULT NULL,
  `is_read` tinyint(1) NOT NULL DEFAULT 0,
  `read_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `orders`
--

CREATE TABLE `orders` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `order_number` varchar(30) NOT NULL,
  `customer_name` varchar(120) NOT NULL,
  `customer_phone` varchar(30) DEFAULT NULL,
  `order_date` date NOT NULL,
  `event_date` date DEFAULT NULL,
  `package_name` varchar(120) DEFAULT NULL,
  `quantity` int(10) UNSIGNED NOT NULL DEFAULT 1,
  `total_value` decimal(15,2) NOT NULL,
  `status` enum('baru','diproses','selesai','dibatalkan') NOT NULL DEFAULT 'baru',
  `payment_status` enum('belum_dibayar','uang_muka','dibayar_sebagian','lunas','dikembalikan') NOT NULL DEFAULT 'belum_dibayar',
  `notes` text DEFAULT NULL,
  `created_by` bigint(20) UNSIGNED NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  `deleted_at` datetime DEFAULT NULL
) ;

-- --------------------------------------------------------

--
-- Struktur dari tabel `password_resets`
--

CREATE TABLE `password_resets` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED NOT NULL,
  `token_hash` char(64) NOT NULL,
  `expires_at` datetime NOT NULL,
  `used_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `payments`
--

CREATE TABLE `payments` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `order_id` bigint(20) UNSIGNED NOT NULL,
  `payment_type` enum('uang_muka','cicilan','pelunasan','refund') NOT NULL,
  `amount` decimal(15,2) NOT NULL,
  `paid_at` datetime NOT NULL,
  `method` enum('tunai','transfer','qris','ewallet','lainnya') NOT NULL,
  `reference_no` varchar(80) DEFAULT NULL,
  `notes` varchar(255) DEFAULT NULL,
  `status` enum('aktif','dibatalkan') NOT NULL DEFAULT 'aktif',
  `received_by` bigint(20) UNSIGNED NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp()
) ;

-- --------------------------------------------------------

--
-- Struktur dari tabel `transactions`
--

CREATE TABLE `transactions` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `type` enum('pemasukan','pengeluaran') NOT NULL,
  `category_id` bigint(20) UNSIGNED DEFAULT NULL,
  `transaction_date` date NOT NULL,
  `amount` decimal(15,2) NOT NULL,
  `payment_method` enum('tunai','transfer','qris','ewallet','lainnya') NOT NULL DEFAULT 'tunai',
  `counterparty` varchar(150) DEFAULT NULL,
  `description` varchar(255) DEFAULT NULL,
  `order_id` bigint(20) UNSIGNED DEFAULT NULL,
  `payment_id` bigint(20) UNSIGNED DEFAULT NULL,
  `status` enum('aktif','dibatalkan') NOT NULL DEFAULT 'aktif',
  `void_reason` varchar(255) DEFAULT NULL,
  `voided_at` datetime DEFAULT NULL,
  `idempotency_key` char(36) DEFAULT NULL,
  `created_by` bigint(20) UNSIGNED NOT NULL,
  `updated_by` bigint(20) UNSIGNED DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp()
) ;

-- --------------------------------------------------------

--
-- Struktur dari tabel `transaction_proofs`
--

CREATE TABLE `transaction_proofs` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `transaction_id` bigint(20) UNSIGNED DEFAULT NULL,
  `payment_id` bigint(20) UNSIGNED DEFAULT NULL,
  `proof_type` enum('nota','struk','bukti_transfer','invoice','lainnya') NOT NULL DEFAULT 'nota',
  `file_name` varchar(255) NOT NULL,
  `file_path` varchar(255) NOT NULL,
  `mime_type` varchar(80) NOT NULL,
  `file_size` int(10) UNSIGNED NOT NULL,
  `checksum_sha256` char(64) NOT NULL,
  `ocr_text` mediumtext DEFAULT NULL,
  `uploaded_by` bigint(20) UNSIGNED NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `deleted_at` datetime DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Struktur dari tabel `users`
--

CREATE TABLE `users` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(120) NOT NULL,
  `email` varchar(191) NOT NULL,
  `phone` varchar(30) DEFAULT NULL,
  `password_hash` varchar(255) NOT NULL,
  `role` enum('owner','admin','kreditur') NOT NULL,
  `status` enum('menunggu_verifikasi','aktif','nonaktif') NOT NULL DEFAULT 'menunggu_verifikasi',
  `avatar_path` varchar(255) DEFAULT NULL,
  `notification_prefs` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`notification_prefs`)),
  `email_verified_at` datetime DEFAULT NULL,
  `failed_login_count` int(10) UNSIGNED NOT NULL DEFAULT 0,
  `locked_until` datetime DEFAULT NULL,
  `last_login_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

--
-- Indexes for dumped tables
--

--
-- Indeks untuk tabel `activity_logs`
--
ALTER TABLE `activity_logs`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_log_entity` (`entity_type`,`entity_id`),
  ADD KEY `idx_log_user` (`user_id`,`created_at`),
  ADD KEY `idx_log_biz` (`business_id`,`created_at`);

--
-- Indeks untuk tabel `ai_insights`
--
ALTER TABLE `ai_insights`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_ai_biz` (`business_id`,`created_at`),
  ADD KEY `fk_ai_usr` (`user_id`);

--
-- Indeks untuk tabel `ai_transaction_suggestions`
--
ALTER TABLE `ai_transaction_suggestions`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_ats` (`business_id`,`status`),
  ADD KEY `fk_ats_tx` (`transaction_id`),
  ADD KEY `fk_ats_pf` (`proof_id`),
  ADD KEY `fk_ats_usr` (`reviewed_by`);

--
-- Indeks untuk tabel `businesses`
--
ALTER TABLE `businesses`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_biz_owner` (`owner_id`);

--
-- Indeks untuk tabel `business_staff`
--
ALTER TABLE `business_staff`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_staff` (`business_id`,`user_id`),
  ADD KEY `fk_bs_user` (`user_id`),
  ADD KEY `fk_bs_by` (`assigned_by`);

--
-- Indeks untuk tabel `categories`
--
ALTER TABLE `categories`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_cat` (`business_id`,`name`,`type`);

--
-- Indeks untuk tabel `credit_analyses`
--
ALTER TABLE `credit_analyses`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_ca_app` (`application_id`,`analysis_type`),
  ADD KEY `fk_ca_usr` (`analyzed_by`);

--
-- Indeks untuk tabel `financial_reports`
--
ALTER TABLE `financial_reports`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_rep` (`business_id`,`report_type`,`period_start`,`period_end`),
  ADD KEY `fk_rep_usr` (`generated_by`);

--
-- Indeks untuk tabel `financing_applications`
--
ALTER TABLE `financing_applications`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_app_no` (`application_number`),
  ADD KEY `idx_app_inst` (`institution_id`,`status`),
  ADD KEY `idx_app_biz` (`business_id`,`status`),
  ADD KEY `fk_app_req` (`requested_by`),
  ADD KEY `fk_app_asg` (`assigned_to`);

--
-- Indeks untuk tabel `financing_consents`
--
ALTER TABLE `financing_consents`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_cons_app` (`application_id`),
  ADD KEY `fk_cons_usr` (`granted_by`);

--
-- Indeks untuk tabel `financing_decisions`
--
ALTER TABLE `financing_decisions`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_dec_app` (`application_id`),
  ADD KEY `fk_dec_usr` (`decided_by`),
  ADD KEY `fk_dec_ai` (`ai_analysis_id`);

--
-- Indeks untuk tabel `financing_documents`
--
ALTER TABLE `financing_documents`
  ADD PRIMARY KEY (`id`),
  ADD KEY `fk_fd_app` (`application_id`),
  ADD KEY `fk_fd_req` (`request_id`),
  ADD KEY `fk_fd_vby` (`verified_by`),
  ADD KEY `fk_fd_upl` (`uploaded_by`);

--
-- Indeks untuk tabel `financing_document_requests`
--
ALTER TABLE `financing_document_requests`
  ADD PRIMARY KEY (`id`),
  ADD KEY `fk_dr_app` (`application_id`),
  ADD KEY `fk_dr_usr` (`requested_by`);

--
-- Indeks untuk tabel `financing_institutions`
--
ALTER TABLE `financing_institutions`
  ADD PRIMARY KEY (`id`);

--
-- Indeks untuk tabel `institution_staff`
--
ALTER TABLE `institution_staff`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_inst_staff` (`institution_id`,`user_id`),
  ADD KEY `fk_is_user` (`user_id`);

--
-- Indeks untuk tabel `notifications`
--
ALTER TABLE `notifications`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_notif_user` (`user_id`,`is_read`,`created_at`);

--
-- Indeks untuk tabel `orders`
--
ALTER TABLE `orders`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_order_no` (`business_id`,`order_number`),
  ADD KEY `idx_orders_date` (`business_id`,`order_date`),
  ADD KEY `fk_ord_user` (`created_by`);

--
-- Indeks untuk tabel `password_resets`
--
ALTER TABLE `password_resets`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_pr_token` (`token_hash`),
  ADD KEY `fk_pr_user` (`user_id`);

--
-- Indeks untuk tabel `payments`
--
ALTER TABLE `payments`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_pay_order` (`order_id`),
  ADD KEY `fk_pay_user` (`received_by`);

--
-- Indeks untuk tabel `transactions`
--
ALTER TABLE `transactions`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_tx_payment` (`payment_id`),
  ADD UNIQUE KEY `uq_tx_idem` (`business_id`,`idempotency_key`),
  ADD KEY `idx_tx_period` (`business_id`,`transaction_date`,`type`,`status`),
  ADD KEY `idx_tx_cat` (`business_id`,`category_id`),
  ADD KEY `fk_tx_cat` (`category_id`),
  ADD KEY `fk_tx_order` (`order_id`),
  ADD KEY `fk_tx_cby` (`created_by`);

--
-- Indeks untuk tabel `transaction_proofs`
--
ALTER TABLE `transaction_proofs`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_proof_tx` (`transaction_id`),
  ADD KEY `idx_proof_sum` (`business_id`,`checksum_sha256`),
  ADD KEY `fk_pf_pay` (`payment_id`),
  ADD KEY `fk_pf_usr` (`uploaded_by`);

--
-- Indeks untuk tabel `users`
--
ALTER TABLE `users`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_users_email` (`email`),
  ADD KEY `idx_users_role` (`role`);

--
-- AUTO_INCREMENT untuk tabel yang dibuang
--

--
-- AUTO_INCREMENT untuk tabel `activity_logs`
--
ALTER TABLE `activity_logs`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `ai_insights`
--
ALTER TABLE `ai_insights`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `ai_transaction_suggestions`
--
ALTER TABLE `ai_transaction_suggestions`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `businesses`
--
ALTER TABLE `businesses`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `business_staff`
--
ALTER TABLE `business_staff`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `categories`
--
ALTER TABLE `categories`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=16;

--
-- AUTO_INCREMENT untuk tabel `credit_analyses`
--
ALTER TABLE `credit_analyses`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `financial_reports`
--
ALTER TABLE `financial_reports`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `financing_applications`
--
ALTER TABLE `financing_applications`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `financing_consents`
--
ALTER TABLE `financing_consents`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `financing_decisions`
--
ALTER TABLE `financing_decisions`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `financing_documents`
--
ALTER TABLE `financing_documents`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `financing_document_requests`
--
ALTER TABLE `financing_document_requests`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `financing_institutions`
--
ALTER TABLE `financing_institutions`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `institution_staff`
--
ALTER TABLE `institution_staff`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `notifications`
--
ALTER TABLE `notifications`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `orders`
--
ALTER TABLE `orders`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `password_resets`
--
ALTER TABLE `password_resets`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `payments`
--
ALTER TABLE `payments`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `transactions`
--
ALTER TABLE `transactions`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `transaction_proofs`
--
ALTER TABLE `transaction_proofs`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT untuk tabel `users`
--
ALTER TABLE `users`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

--
-- Ketidakleluasaan untuk tabel pelimpahan (Dumped Tables)
--

--
-- Ketidakleluasaan untuk tabel `ai_insights`
--
ALTER TABLE `ai_insights`
  ADD CONSTRAINT `fk_ai_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`),
  ADD CONSTRAINT `fk_ai_usr` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `ai_transaction_suggestions`
--
ALTER TABLE `ai_transaction_suggestions`
  ADD CONSTRAINT `fk_ats_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`),
  ADD CONSTRAINT `fk_ats_pf` FOREIGN KEY (`proof_id`) REFERENCES `transaction_proofs` (`id`),
  ADD CONSTRAINT `fk_ats_tx` FOREIGN KEY (`transaction_id`) REFERENCES `transactions` (`id`),
  ADD CONSTRAINT `fk_ats_usr` FOREIGN KEY (`reviewed_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `businesses`
--
ALTER TABLE `businesses`
  ADD CONSTRAINT `fk_biz_owner` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `business_staff`
--
ALTER TABLE `business_staff`
  ADD CONSTRAINT `fk_bs_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`),
  ADD CONSTRAINT `fk_bs_by` FOREIGN KEY (`assigned_by`) REFERENCES `users` (`id`),
  ADD CONSTRAINT `fk_bs_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `categories`
--
ALTER TABLE `categories`
  ADD CONSTRAINT `fk_cat_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`);

--
-- Ketidakleluasaan untuk tabel `credit_analyses`
--
ALTER TABLE `credit_analyses`
  ADD CONSTRAINT `fk_ca_app` FOREIGN KEY (`application_id`) REFERENCES `financing_applications` (`id`),
  ADD CONSTRAINT `fk_ca_usr` FOREIGN KEY (`analyzed_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `financial_reports`
--
ALTER TABLE `financial_reports`
  ADD CONSTRAINT `fk_rep_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`),
  ADD CONSTRAINT `fk_rep_usr` FOREIGN KEY (`generated_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `financing_applications`
--
ALTER TABLE `financing_applications`
  ADD CONSTRAINT `fk_app_asg` FOREIGN KEY (`assigned_to`) REFERENCES `users` (`id`),
  ADD CONSTRAINT `fk_app_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`),
  ADD CONSTRAINT `fk_app_inst` FOREIGN KEY (`institution_id`) REFERENCES `financing_institutions` (`id`),
  ADD CONSTRAINT `fk_app_req` FOREIGN KEY (`requested_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `financing_consents`
--
ALTER TABLE `financing_consents`
  ADD CONSTRAINT `fk_cons_app` FOREIGN KEY (`application_id`) REFERENCES `financing_applications` (`id`),
  ADD CONSTRAINT `fk_cons_usr` FOREIGN KEY (`granted_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `financing_decisions`
--
ALTER TABLE `financing_decisions`
  ADD CONSTRAINT `fk_dec_ai` FOREIGN KEY (`ai_analysis_id`) REFERENCES `credit_analyses` (`id`),
  ADD CONSTRAINT `fk_dec_app` FOREIGN KEY (`application_id`) REFERENCES `financing_applications` (`id`),
  ADD CONSTRAINT `fk_dec_usr` FOREIGN KEY (`decided_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `financing_documents`
--
ALTER TABLE `financing_documents`
  ADD CONSTRAINT `fk_fd_app` FOREIGN KEY (`application_id`) REFERENCES `financing_applications` (`id`),
  ADD CONSTRAINT `fk_fd_req` FOREIGN KEY (`request_id`) REFERENCES `financing_document_requests` (`id`),
  ADD CONSTRAINT `fk_fd_upl` FOREIGN KEY (`uploaded_by`) REFERENCES `users` (`id`),
  ADD CONSTRAINT `fk_fd_vby` FOREIGN KEY (`verified_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `financing_document_requests`
--
ALTER TABLE `financing_document_requests`
  ADD CONSTRAINT `fk_dr_app` FOREIGN KEY (`application_id`) REFERENCES `financing_applications` (`id`),
  ADD CONSTRAINT `fk_dr_usr` FOREIGN KEY (`requested_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `institution_staff`
--
ALTER TABLE `institution_staff`
  ADD CONSTRAINT `fk_is_inst` FOREIGN KEY (`institution_id`) REFERENCES `financing_institutions` (`id`),
  ADD CONSTRAINT `fk_is_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `notifications`
--
ALTER TABLE `notifications`
  ADD CONSTRAINT `fk_notif_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `orders`
--
ALTER TABLE `orders`
  ADD CONSTRAINT `fk_ord_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`),
  ADD CONSTRAINT `fk_ord_user` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `password_resets`
--
ALTER TABLE `password_resets`
  ADD CONSTRAINT `fk_pr_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `payments`
--
ALTER TABLE `payments`
  ADD CONSTRAINT `fk_pay_order` FOREIGN KEY (`order_id`) REFERENCES `orders` (`id`),
  ADD CONSTRAINT `fk_pay_user` FOREIGN KEY (`received_by`) REFERENCES `users` (`id`);

--
-- Ketidakleluasaan untuk tabel `transactions`
--
ALTER TABLE `transactions`
  ADD CONSTRAINT `fk_tx_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`),
  ADD CONSTRAINT `fk_tx_cat` FOREIGN KEY (`category_id`) REFERENCES `categories` (`id`),
  ADD CONSTRAINT `fk_tx_cby` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`),
  ADD CONSTRAINT `fk_tx_order` FOREIGN KEY (`order_id`) REFERENCES `orders` (`id`),
  ADD CONSTRAINT `fk_tx_pay` FOREIGN KEY (`payment_id`) REFERENCES `payments` (`id`);

--
-- Ketidakleluasaan untuk tabel `transaction_proofs`
--
ALTER TABLE `transaction_proofs`
  ADD CONSTRAINT `fk_pf_biz` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`),
  ADD CONSTRAINT `fk_pf_pay` FOREIGN KEY (`payment_id`) REFERENCES `payments` (`id`),
  ADD CONSTRAINT `fk_pf_tx` FOREIGN KEY (`transaction_id`) REFERENCES `transactions` (`id`),
  ADD CONSTRAINT `fk_pf_usr` FOREIGN KEY (`uploaded_by`) REFERENCES `users` (`id`);
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
