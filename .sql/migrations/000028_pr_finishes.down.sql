drop table if exists pr_finishes;

do $$
begin
    drop type if exists pr_finish_state;
exception
    when undefined_object then null;
end $$;
