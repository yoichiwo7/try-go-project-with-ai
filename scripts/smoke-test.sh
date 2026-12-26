#!/usr/bin/env bash
# Checks the running local environment end to end: login, both APIs, group checks,
# the masking job, and the routing of each log category. Needs `make dev-up`.
set -euo pipefail
cd "$(dirname "$0")/.."

web=http://localhost:5173
id="SMOKE-$(date +%s)"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}
pass() { echo "ok: $*"; }

login() {
  curl -sSf -u web: http://localhost:5556/dex/token \
    -d grant_type=password -d "username=$1@example.com" -d password=password \
    --data-urlencode 'scope=openid email groups audience:server:client_id:employee-api' |
    jq -er .access_token
}

# call TOKEN PATH JSON prints the response body. RPC errors have a JSON body too.
call() {
  curl -sS "$web/api/$2" -H "Authorization: Bearer $1" -H 'Content-Type: application/json' -d "$3"
}

expect() {
  local name=$1 filter=$2 body=$3
  jq -e "$filter" <<<"$body" >/dev/null || fail "$name: $body"
  pass "$name"
}

hr=$(login hr)
admin=$(login admin)
nobody=$(login nobody)
hr_api=hr/hr.v1.EmployeeService
admin_api=admin/admin.v1.EmployeeAdminService
info='{"name":"Smoke Test","gender":"GENDER_OTHER","age":30}'

expect "nobody cannot call the HR API" '.code == "permission_denied"' \
  "$(call "$nobody" $hr_api/ListEmployees '{}')"
expect "hr cannot call the admin API" '.code == "permission_denied"' \
  "$(call "$hr" $admin_api/ListEmployees '{}')"
expect "a call without a valid token fails" '.code == "unauthenticated"' \
  "$(call invalid $hr_api/ListEmployees '{}')"

expect "hire" '.employee.status == "EMPLOYEE_STATUS_ACTIVE"' \
  "$(call "$hr" $hr_api/HireEmployee "{\"employeeId\":\"$id\",\"personalInfo\":$info,\"jobTitle\":\"Tester\"}")"
expect "update" '.employee.jobTitle == "Lead"' \
  "$(call "$hr" $hr_api/UpdateEmployee "{\"employeeId\":\"$id\",\"personalInfo\":$info,\"jobTitle\":\"Lead\"}")"
expect "offboard" '.employee.status == "EMPLOYEE_STATUS_OFFBOARDED"' \
  "$(call "$hr" $hr_api/OffboardEmployee "{\"employeeId\":\"$id\"}")"

make --no-print-directory mask MASK_RETENTION=0s >/dev/null
expect "mask" '.employee.status == "EMPLOYEE_STATUS_MASKED" and (.employee | has("personalInfo") | not)' \
  "$(call "$hr" $hr_api/GetEmployee "{\"employeeId\":\"$id\"}")"
expect "delete" '. == {}' \
  "$(call "$admin" $admin_api/DeleteEmployee "{\"employeeId\":\"$id\",\"reason\":\"smoke test\"}")"

# loki_count SCOPE prints how many recent records of a log category Loki holds.
loki_count() {
  curl -sSf -G http://localhost:3000/api/datasources/proxy/uid/loki/loki/api/v1/query \
    --data-urlencode "query=sum(count_over_time({service_name=~\".+\"} | scope_name=\"$1\" [15m]))" |
    jq -r '.data.result[0].value[1] // 0'
}
for _ in $(seq 30); do
  [ "$(loki_count access)" -gt 0 ] && [ "$(loki_count app)" -gt 0 ] && break
  sleep 1
done
[ "$(loki_count access)" -gt 0 ] || fail "Loki has no access log"
[ "$(loki_count app)" -gt 0 ] || fail "Loki has no app log"
[ "$(loki_count audit)" -eq 0 ] || fail "Loki has audit records"
pass "access and app logs are in Loki, audit records are not"

# The backend and the collector buffer log records for about a second each.
for _ in $(seq 20); do
  audit=$(make --no-print-directory audit-log 2>/dev/null)
  grep "$id" <<<"$audit" | grep -c "employee.delete" >/dev/null && break
  sleep 1
done
for action in hire update offboard mask delete; do
  grep "$id" <<<"$audit" | grep -c "employee.$action" >/dev/null || fail "the audit log has no employee.$action for $id"
done
if grep -q 'Smoke Test' <<<"$audit"; then fail "the audit log contains personal info"; fi
pass "the audit log has every action and no personal info"

echo "All checks passed."
