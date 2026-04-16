-- statuses: drop constraint, drop user_id, restore NOT NULL on organization
alter table statuses drop constraint if exists chk_statuses_owner;
alter table statuses drop column  if exists user_id;
alter table statuses alter column organization set not null;

-- tags: drop constraint, drop user_id, restore NOT NULL on organization_id
alter table tags drop constraint if exists chk_tags_owner;
alter table tags drop column  if exists user_id;
alter table tags alter column organization_id set not null;
