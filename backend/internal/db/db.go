package db

import (
	"context"
	"database/sql"
	"log"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/aurex/projectsphere/internal/config"
	"github.com/aurex/projectsphere/internal/ent"
)

func Connect(cfg *config.Config) (*ent.Client, error) {
	drv, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := drv.Ping(); err != nil {
		drv.Close()
		return nil, err
	}
	if _, err := drv.Exec(legacyColumns); err != nil {
		drv.Close()
		return nil, err
	}
	sqlDrv := entsql.OpenDB(dialect.Postgres, drv)
	client := ent.NewClient(ent.Driver(sqlDrv))
	if err := client.Schema.Create(context.Background()); err != nil {
		client.Close()
		log.Printf("schema create failed: %v", err)
		return nil, err
	}
	return client, nil
}

// Backfill columns introduced after the first release before Ent adds constraints.
const legacyColumns = `
DO $$
DECLARE
    table_name text;
BEGIN
    FOREACH table_name IN ARRAY ARRAY['tenants', 'users', 'projects', 'tasks'] LOOP
        IF to_regclass(table_name) IS NOT NULL THEN
            EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS updated_at timestamptz', table_name);
            EXECUTE format('UPDATE %I SET updated_at = created_at WHERE updated_at IS NULL', table_name);
            EXECUTE format('ALTER TABLE %I ALTER COLUMN updated_at SET NOT NULL', table_name);
        END IF;
    END LOOP;

    IF to_regclass('project_members') IS NOT NULL THEN
        ALTER TABLE project_members ADD COLUMN IF NOT EXISTS tenant_id bigint;
        ALTER TABLE project_members ADD COLUMN IF NOT EXISTS joined_at timestamptz;
        UPDATE project_members AS m SET tenant_id = p.tenant_id
            FROM projects AS p WHERE m.project_id = p.id AND m.tenant_id IS NULL;
        UPDATE project_members SET joined_at = CURRENT_TIMESTAMP WHERE joined_at IS NULL;
        ALTER TABLE project_members ALTER COLUMN tenant_id SET NOT NULL, ALTER COLUMN joined_at SET NOT NULL;
    END IF;

    FOREACH table_name IN ARRAY ARRAY['comments', 'attachments'] LOOP
        IF to_regclass(table_name) IS NOT NULL THEN
            EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS tenant_id bigint', table_name);
            EXECUTE format('UPDATE %I AS child SET tenant_id = t.tenant_id FROM tasks AS t WHERE child.task_id = t.id AND child.tenant_id IS NULL', table_name);
            EXECUTE format('ALTER TABLE %I ALTER COLUMN tenant_id SET NOT NULL', table_name);
        END IF;
    END LOOP;
END $$;`
