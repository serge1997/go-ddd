-- Modify "comments" table
ALTER TABLE `comments` ADD COLUMN `updated_at` datetime(3) NULL, ADD INDEX `fk_comments_post` (`post_id`), ADD CONSTRAINT `fk_comments_post` FOREIGN KEY (`post_id`) REFERENCES `posts` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
