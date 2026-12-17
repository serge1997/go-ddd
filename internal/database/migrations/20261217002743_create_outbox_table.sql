-- Create "outbox" table
CREATE TABLE `outbox` (
  `id` varchar(36) NOT NULL,
  `status` varchar(20) NULL,
  `model` varchar(100) NULL,
  `payload` json NULL,
  `completed_at` datetime(3) NULL,
  `created_at` datetime(3) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_outbox_status` (`status`)
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
