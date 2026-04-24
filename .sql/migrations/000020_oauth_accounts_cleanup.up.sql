alter table oauth_accounts drop column provider_user_id;
alter table oauth_accounts alter column refresh_token drop not null;

create unique index oauth_accounts_user_provider_active
    on oauth_accounts (user_id, provider)
    where deleted_at is null;
