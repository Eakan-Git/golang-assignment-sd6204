#!/usr/bin/env bash
# Exercises every endpoint of a running API, prints a result table and exits
# non-zero on any mismatch. It deletes the products it creates.
# Usage: scripts/smoke_test.sh [base_url]
# Must stay compatible with bash 3.2, the version shipped with macOS.
set -euo pipefail

base_url="${1:-http://localhost:8080}"
tag="smk$$x$RANDOM" # keeps searches independent of existing data
passed=0
failed=0
failures=""
created=""
body=""
last_id=""

green="" red="" bold="" reset=""
if [[ -t 1 && -z "${NO_COLOR:-}" ]]; then
  green=$'\033[32m' red=$'\033[31m' bold=$'\033[1m' reset=$'\033[0m'
fi

rule="+-----+----------------------------------+--------------------------------------+------+--------+"

section() {
  printf '| %s%-93s%s |\n%s\n' "$bold" "$1" "$reset" "$rule"
}

# check <name> <expected status> <expected body fragment> <method> <path> [json]
check() {
  local name="$1" want_status="$2" want_body="$3" method="$4" path="$5" json="${6:-}"
  local response status request result color

  # The body goes through stdin so that large payloads fit.
  response="$(printf '%s' "$json" | curl -sS -m 10 -w '\n%{http_code}' -X "$method" "$base_url$path" \
    -H 'Content-Type: application/json' --data-binary @-)" || true
  status="${response##*$'\n'}"
  body="${response%$'\n'*}"

  if [[ "$method" == POST && "$status" == 201 ]]; then
    last_id="$(sed -n 's/.*"id":\([0-9]*\).*/\1/p' <<<"$body")"
    created="$created $last_id"
  fi

  if [[ "$status" == "$want_status" && "$body" == *"$want_body"* ]]; then
    passed=$((passed + 1))
    result="PASS" color="$green"
  else
    failed=$((failed + 1))
    result="FAIL" color="$red"
    failures="$failures
  #$((passed + failed)) $name
      want: $want_status containing ${want_body:0:100}
      got:  $status ${body:0:200}"
  fi

  request="$method ${path//$tag/TAG}"
  if ((${#request} > 36)); then
    request="${request:0:33}..."
  fi
  printf '| %3d | %-32s | %-36s | %4s | %s%-6s%s |\n' \
    $((passed + failed)) "$name" "$request" "$status" "$color" "$result" "$reset"
}

cleanup() {
  local id
  for id in $created; do
    curl -s -m 10 -o /dev/null -X DELETE "$base_url/products/$id" || true
  done
}
trap cleanup EXIT

repeat() {
  printf '%*s' "$1" '' | tr ' ' a
}

# product <name> [price] [quantity]
product() {
  printf '{"name":"%s","price":%s,"quantity":%s}' "$1" "${2:-1}" "${3:-1}"
}

if ! curl -sf -m 5 -o /dev/null "$base_url/health"; then
  echo "API is not reachable at $base_url (start it with: make run)" >&2
  exit 2
fi

printf '%s\n| %3s | %-32s | %-36s | %4s | %-6s |\n%s\n' \
  "$rule" "#" "Test case" "Request" "Code" "Result" "$rule"

section "System"
check "health"                        200 '"ok"'             GET /health
check "swagger ui"                    200 'swagger-ui'       GET /swagger/
check "openapi spec"                  200 'openapi: 3'       GET /swagger/openapi.yaml
check "unknown route"                 404 'route not found'  GET /unknown

section "Create"
check "create"                        201 '"price":19.99'    POST /products \
  "{\"name\":\"Smoke Desk Lamp $tag\",\"description\":\"100% LED $tag\",\"price\":19.99,\"quantity\":5}"
first="$last_id"
check "create without description"    201 '"description":""' POST /products "$(product "Smoke Floor Fan $tag")"
second="$last_id"
check "name is trimmed"               201 "\"name\":\"Trim $tag\"" POST /products "$(product "  Trim $tag  ")"
check "name of 3 multibyte chars"     201 '"name":"Đèn"'     POST /products "$(product "Đèn")"
check "name of 255 chars"             201 '"id":'            POST /products "$(product "$(repeat 255)")"
check "largest price and quantity"    201 '"price":9999999999.99,"quantity":2147483647' \
  POST /products "$(product "Max $tag" 9999999999.99 2147483647)"

section "Validation"
check "empty body"                    400 'invalid request body' POST /products
check "malformed json"                400 'invalid request body' POST /products '{"name":'
check "price as string"               400 'invalid request body' POST /products "$(product Lamp '"1"')"
check "fractional quantity"           400 'invalid request body' POST /products "$(product Lamp 1 1.5)"
check "quantity above int32"          400 'invalid request body' POST /products "$(product Lamp 1 2147483648)"
check "body over 1 MiB"               400 'invalid request body' POST /products "$(product "$(repeat 1048576)")"
check "missing name"                  400 'name is required'     POST /products '{"price":1,"quantity":1}'
check "blank name"                    400 'name is required'     POST /products "$(product "   ")"
check "name of 2 chars"               400 'at least 3'           POST /products "$(product ab)"
check "name of 256 chars"             400 'at most 255'          POST /products "$(product "$(repeat 256)")"
check "NUL in name"                   400 'invalid characters'   POST /products "$(product 'La\u0000mp')"
check "missing price"                 400 'price is required'    POST /products '{"name":"Lamp","quantity":1}'
check "zero price"                    400 'greater than 0'       POST /products "$(product Lamp 0)"
check "negative price"                400 'greater than 0'       POST /products "$(product Lamp -1)"
check "price with 3 decimals"         400 '2 decimal places'     POST /products "$(product Lamp 1.001)"
check "price too large"               400 'price is too large'   POST /products "$(product Lamp 10000000000)"
check "missing quantity"              400 'quantity is required' POST /products '{"name":"Lamp","price":1}'
check "negative quantity"             400 'greater than or equal' POST /products "$(product Lamp 1 -1)"

section "Read, search and pagination"
check "get"                           200 "\"id\":$first,"    GET "/products/$first"
check "list"                          200 '"items":['         GET /products
check "search by name"                200 '"total":1,'        GET "/products?keyword=desk%20lamp%20$tag"
check "search ignores case"           200 '"total":1,'        GET "/products?keyword=led%20$tag"
check "search literal %"              200 '"total":1,'        GET "/products?keyword=100%25%20LED%20$tag"
check "% is not a wildcard"           200 '"total":0,'        GET "/products?keyword=$tag%25"
check "_ is not a wildcard"           200 '"total":0,'        GET "/products?keyword=desk_lamp%20$tag"
check "first page"                    200 "{\"items\":[{\"id\":$first," GET "/products?keyword=$tag&limit=1"
check "total counts every page"       200 '"total":4,"limit":1,"offset":0' GET "/products?keyword=$tag&limit=1"
check "offset skips rows"             200 "{\"items\":[{\"id\":$second," GET "/products?keyword=$tag&limit=1&offset=1"
check "page past the end"             200 '"items":[],'       GET "/products?offset=1000000"
check "largest limit"                 200 '"limit":100,'      GET "/products?limit=100"
check "limit of 0"                    400 'between 1 and 100' GET "/products?limit=0"
check "limit of 101"                  400 'between 1 and 100' GET "/products?limit=101"
check "limit not a number"            400 'between 1 and 100' GET "/products?limit=abc"
check "negative offset"               400 'offset must be'    GET "/products?offset=-1"
check "NUL in keyword"                400 'invalid characters' GET "/products?keyword=%00"
check "keyword not UTF-8"             400 'invalid characters' GET "/products?keyword=%ff"
check "id not a number"               400 'invalid product id' GET /products/abc
check "id of 0"                       400 'invalid product id' GET /products/0
check "id above int64"                400 'invalid product id' GET /products/9223372036854775808
check "id that does not exist"        404 'product not found'  GET /products/9223372036854775807

section "Update and delete"
check "update"                        200 '"quantity":0'       PUT "/products/$first" "$(product "Smoke Wall Lamp $tag" 25 0)"
check "update is saved"               200 "\"name\":\"Smoke Wall Lamp $tag\"" GET "/products/$first"
check "update with invalid input"     400 'name is required'   PUT "/products/$first" '{"price":1,"quantity":1}'
check "update with invalid id"        400 'invalid product id' PUT /products/abc "$(product Lamp)"
check "delete"                        200 'deleted'            DELETE "/products/$first"
check "get deleted"                   404 'product not found'  GET "/products/$first"
check "update deleted"                404 'product not found'  PUT "/products/$first" "$(product Lamp)"
check "delete twice"                  404 'product not found'  DELETE "/products/$first"
check "delete with invalid id"        400 'invalid product id' DELETE /products/-1

echo "$rule"
if ((failed > 0)); then
  printf '%s%d passed, %d failed%s\n%s\n' "$red" "$passed" "$failed" "$reset" "$failures"
  exit 1
fi
printf '%sAll %d checks passed%s\n' "$green" "$passed" "$reset"
