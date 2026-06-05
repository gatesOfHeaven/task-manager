drop table if exists doc_file_snapshots;
drop table if exists doc_files;
drop table if exists doc_directories;

do $$
begin
    drop type if exists doc_editor_type;
exception
    when undefined_object then null;
end $$;
