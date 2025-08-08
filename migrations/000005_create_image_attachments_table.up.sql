CREATE TABLE `image_attachment` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `yweet_id` bigint(20) NOT NULL,
  `image_id` bigint(20) NOT NULL,
  `type` varchar(50) NOT NULL DEFAULT 'image',
  `url` varchar(255) NOT NULL,
  `description` text,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_yweet_id` (`yweet_id`),
  KEY `idx_image_id` (`image_id`),
  CONSTRAINT `fk_image_attachment_yweet_id` FOREIGN KEY (`yweet_id`) REFERENCES `yweet` (`id`) ON DELETE CASCADE
);
