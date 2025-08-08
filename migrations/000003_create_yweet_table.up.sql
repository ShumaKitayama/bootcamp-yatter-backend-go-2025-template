CREATE TABLE `yweet` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `account_id` bigint(20) NOT NULL,
  `content` text NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_account_id` (`account_id`),
  CONSTRAINT `fk_yweet_account_id` FOREIGN KEY (`account_id`) REFERENCES `user` (`id`)
);
