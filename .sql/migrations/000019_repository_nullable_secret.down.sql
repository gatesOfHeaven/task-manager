update repositories set secret_key = '' where secret_key is null;
update repositories set secret_expires_at = now() + interval '100 years' where secret_expires_at is null;

alter table repositories
    alter column secret_key set not null,
    alter column secret_expires_at set not null;
