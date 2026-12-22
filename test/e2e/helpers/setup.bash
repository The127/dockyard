load 'lib/bats-support/load'
load 'lib/bats-assert/load'

# The tenant is the first label of the registry's host name, and *.localhost
# resolves to this machine.
E2E_TENANT=raccoons
E2E_REGISTRY="http://${E2E_TENANT}.localhost:18082"
E2E_API="http://localhost:18082/api/v1/tenants/${E2E_TENANT}"
E2E_KEYLINE="http://localhost:18081"
E2E_OIDC_REDIRECT="http://localhost:5173/raccoons/oidc/login"

unique_name() {
  printf '%s-%d-%d' "$1" "$(date +%s)" "$RANDOM"
}

sha256_digest_of() {
  printf 'sha256:%s' "$(printf %s "$1" | shasum -a 256 | cut -d' ' -f1)"
}

# Prints the value of the response header named $1, read from the headers on stdin.
header_value() {
  tr -d '\r' | awk -F': ' -v name="$(printf %s "$1" | tr '[:upper:]' '[:lower:]')" 'tolower($1) == name { print $2 }'
}

# Logs in as the admin user that Keyline creates, with the authorization code
# flow and PKCE, and prints the ID token that the API accepts.
login_as_admin() {
  local verifier challenge login_location login_token cookie_jar next_location final_location code
  verifier=$(openssl rand -hex 32)
  challenge=$(printf %s "$verifier" | openssl dgst -sha256 -binary | openssl base64 -A | tr '+/' '-_' | tr -d '=')

  login_location=$(curl -sS -o /dev/null -D - -G "$E2E_KEYLINE/oidc/keyline/authorize" \
    --data-urlencode response_type=code \
    --data-urlencode client_id=dockyard-app \
    --data-urlencode "redirect_uri=$E2E_OIDC_REDIRECT" \
    --data-urlencode "scope=openid email profile roles" \
    --data-urlencode state=e2e \
    --data-urlencode nonce=e2e \
    --data-urlencode "code_challenge=$challenge" \
    --data-urlencode code_challenge_method=S256 | header_value location)
  login_token=$(printf %s "$login_location" | sed -n 's/.*[?&]token=\([^&]*\).*/\1/p')

  curl -sSf -o /dev/null -X POST "$E2E_KEYLINE/logins/$login_token/verify-password" \
    -H 'Content-Type: application/json' \
    -d '{"username":"admin","password":"admin"}'

  cookie_jar=$(mktemp)
  next_location=$(curl -sS -o /dev/null -D - -c "$cookie_jar" -X POST "$E2E_KEYLINE/logins/$login_token/finish-login" | header_value location)
  final_location=$(curl -sS -o /dev/null -D - -b "$cookie_jar" "$E2E_KEYLINE$next_location" | header_value location)
  rm -f "$cookie_jar"
  code=$(printf %s "$final_location" | sed -n 's/.*[?&]code=\([^&]*\).*/\1/p')

  curl -sSf -X POST "$E2E_KEYLINE/oidc/keyline/token" \
    -d grant_type=authorization_code \
    -d "code=$code" \
    -d client_id=dockyard-app \
    --data-urlencode "redirect_uri=$E2E_OIDC_REDIRECT" \
    -d "code_verifier=$verifier" | jq -r .id_token
}

# Sets E2E_ID_TOKEN for the API and E2E_PAT for the registry. Call it in setup_file.
export_admin_credentials() {
  E2E_ID_TOKEN=$(login_as_admin)
  E2E_PAT=$(api_post pats '{"displayName":"e2e"}' | jq -r .token)
  export E2E_ID_TOKEN E2E_PAT
}

api_post() {
  curl -sSf -X POST "$E2E_API/$1" \
    -H "Authorization: Bearer $E2E_ID_TOKEN" \
    -H 'Content-Type: application/json' \
    -d "$2"
}

api_get() {
  curl -sSf "$E2E_API/$1" -H "Authorization: Bearer $E2E_ID_TOKEN"
}

# Creates a project and a private repository named app in it, and sets
# PROJECT_SLUG and REPOSITORY_NAME ("project/app") for the test.
create_project_with_repository() {
  PROJECT_SLUG=$(unique_name project)
  api_post projects "{\"slug\":\"$PROJECT_SLUG\"}" > /dev/null
  api_post "projects/$PROJECT_SLUG/repositories" '{"slug":"app","isPublic":false}' > /dev/null
  REPOSITORY_NAME="$PROJECT_SLUG/app"
}
