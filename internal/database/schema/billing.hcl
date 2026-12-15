# The plan each organization is on in Clerk Billing, as Clerk's webhooks last told gavel: the plan's
# slug, the subscription's status (past_due refuses runs), the period its minutes count from, and the
# seats it pays for, each adding the plan's minutes (0 on a plan not priced per seat, counted as one);
# period_end is null on a free plan. An organization with no row is on the catalog's default plan.
table "org_billing" {
  schema = schema.public
  column "org_id" { type = uuid }
  column "plan" { type = text }
  column "status" { type = text }
  column "period_start" { type = timestamptz }
  column "period_end" {
    type = timestamptz
    null = true
  }
  column "seats" {
    type = integer
    default = 0
  }
  column "updated_at" {
    type = timestamptz
    default = sql("now()")
  }
  primary_key { columns = [column.org_id] }
  foreign_key "org_billing_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
  }
}
