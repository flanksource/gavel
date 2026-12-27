# commons-db/artifact/schema owns this table and migrates it first. It leaves the
# tenant reference to its host, which is all Gavel declares.
table "artifacts" {
  schema  = schema.public
  partial = true

  column "tenant_id" {
    null = false
    type = uuid
  }
  foreign_key "artifacts_tenant_fk" {
    columns     = [column.tenant_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = RESTRICT
    on_update   = NO_ACTION
  }
}
