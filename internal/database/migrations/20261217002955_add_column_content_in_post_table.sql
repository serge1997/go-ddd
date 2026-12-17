-- Modify "posts" table
ALTER TABLE `posts` ADD COLUMN `content` longtext NULL AFTER `title`;
