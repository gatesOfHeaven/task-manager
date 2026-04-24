alter table repositories
    alter column secret_key drop not null,
    alter column secret_expires_at drop not null;
