#!/usr/bin/env bash
# Exercises every endpoint of a running API and exits non-zero on any mismatch.
# Usage: scripts/smoke_test.sh [base_url]
set -euo pipefail

base_url="${1:-http://localhost:8080}"
failures=0
body=""

# check <name> <expected status> <expected body fragment> <method> <path> [json]
check() {
  local name="$1" want_status="$2" want_body="$3" method="$4" path="$5" json="${6:-}"
  local response status
  response="$(curl -sS -w '\n%{http_code}' -X "$method" "$base_url$path" \
    -H 'Content-Type: application/json' -d "$json")"
  status="${response##*$'\n'}"
  body="${response%$'\n'*}"

  if [[ "$status" == "$want_status" && "$body" == *"$want_body"* ]]; then
    echo "ok    $name"
  else
    echo "FAIL  $name: got $status $body"
    failures=$((failures + 1))
  fi
}

lamp='{"name":"Smoke Desk Lamp","description":"100% LED","price":19.99,"quantity":5}'

check "health"             200 '"ok"'                GET    /health
check "swagger ui"         200 'swagger-ui'          GET    /swagger/
check "openapi spec"       200 'openapi: 3'          GET    /swagger/openapi.yaml
check "create"             201 '"price":19.99'       POST   /products "$lamp"
id="$(sed -n 's/.*"id":\([0-9]*\).*/\1/p' <<<"$body")"
check "get"                200 '"Smoke Desk Lamp"'   GET    "/products/$id"
check "list"               200 '"items":['          GET    /products
check "search"             200 "\"id\":$id,"         GET    "/products?keyword=smoke%20desk"
check "search literal %"   200 "\"id\":$id,"         GET    "/products?keyword=100%25"
check "search no match"    200 '"items":[],"total":0' GET    "/products?keyword=no%25such_product"
check "page"               200 '"limit":1,"offset":0' GET   "/products?limit=1"
check "page past the end"  200 '"items":[],"total"'  GET    "/products?offset=1000000"
check "invalid limit"      400 'between 1 and 100'   GET    "/products?limit=0"
check "invalid offset"     400 'offset must be'      GET    "/products?offset=-1"
check "update"             200 '"quantity":0'        PUT    "/products/$id" '{"name":"Smoke Floor Lamp","price":25,"quantity":0}'
check "delete"             200 'deleted'             DELETE "/products/$id"
check "get deleted"        404 'product not found'   GET    "/products/$id"
check "update deleted"     404 'product not found'   PUT    "/products/$id" "$lamp"
check "delete twice"       404 'product not found'   DELETE "/products/$id"
check "invalid id"         400 'invalid product id'  GET    /products/abc
check "malformed json"     400 'invalid request'     POST   /products '{"name":'
check "missing name"       400 'name is required'    POST   /products '{"price":1,"quantity":1}'
check "missing price"      400 'price is required'   POST   /products '{"name":"Lamp","quantity":1}'
check "zero price"         400 'greater than 0'      POST   /products '{"name":"Lamp","price":0,"quantity":1}'
check "missing quantity"   400 'quantity is required' POST  /products '{"name":"Lamp","price":1}'
check "negative quantity"  400 'greater than or equal' POST /products '{"name":"Lamp","price":1,"quantity":-1}'
check "NUL in name"        400 'invalid characters'  POST   /products '{"name":"La\u0000mp","price":1,"quantity":1}'
check "NUL in keyword"     400 'invalid characters'  GET    "/products?keyword=%00"
check "unknown route"      404 'route not found'     GET    /unknown

if ((failures > 0)); then
  echo "$failures check(s) failed"
  exit 1
fi
echo "all checks passed"
