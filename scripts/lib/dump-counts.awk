# OpenRisk: per-tenant row counts of a plain pg_dump (#1630).
#
#   awk -f scripts/lib/dump-counts.awk database.sql > row-counts.tsv
#
# Reads the COPY blocks of the dump and prints one line per table and tenant:
#   <schema.table> TAB <tenant_id or -> TAB <rows>
# Only tables with a tenant_id column are counted; "-" is a NULL tenant_id.
# backup.sh records this next to database.sql, and restore-drill.sh compares
# it with the rows the restored database really holds.
#
# The COPY text format escapes tabs, newlines and backslashes inside values, so
# one data line is one row and splitting on tabs finds the column.
BEGIN { FS = "\t"; incopy = 0; col = 0 }

incopy {
  if ($0 == "\\.") { incopy = 0; next }
  if (col > 0) {
    t = $col
    if (t == "\\N") t = "-"
    n[tbl "\t" t]++
  }
  next
}

/^COPY [^ ]+ \(.*\) FROM stdin;$/ {
  tbl = $0
  sub(/^COPY /, "", tbl)
  sub(/ .*$/, "", tbl)
  cols = $0
  sub(/^[^(]*\(/, "", cols)
  sub(/\) FROM stdin;$/, "", cols)
  k = split(cols, c, ", ")
  col = 0
  for (i = 1; i <= k; i++) if (c[i] == "tenant_id" || c[i] == "\"tenant_id\"") col = i
  incopy = 1
  next
}

END {
  for (key in n) print key "\t" n[key] | "LC_ALL=C sort"
}
