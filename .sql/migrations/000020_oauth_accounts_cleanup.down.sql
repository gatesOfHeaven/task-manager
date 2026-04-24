drop index if exists oauth_accounts_user_provider_active;

update oauth_accounts set refresh_token = '' where refresh_token is null;
alter table oauth_accounts alter column refresh_token set not null;

alter table oauth_accounts add column provider_user_id text not null default '';
alter table oauth_accounts alter column provider_user_id drop default;
