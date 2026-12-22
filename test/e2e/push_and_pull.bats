load 'helpers/setup'
load 'helpers/registry'

setup_file() {
  export_admin_credentials
}

setup() {
  create_project_with_repository
  TOKEN=$(registry_token "$REPOSITORY_NAME" push,pull)
}

@test "an image that was pushed can be pulled by its tag" {
  local pushed_digest
  pushed_digest=$(push_image "$REPOSITORY_NAME" "$TOKEN" v1 "first layer")

  run curl -sSf -D - -o /dev/null -H "Authorization: Bearer $TOKEN" \
    -H 'Accept: application/vnd.oci.image.manifest.v1+json' \
    "$E2E_REGISTRY/v2/$REPOSITORY_NAME/manifests/v1"

  assert_success
  assert_equal "$(echo "$output" | header_value docker-content-digest)" "$pushed_digest"
}

@test "a pushed layer can be downloaded again" {
  push_image "$REPOSITORY_NAME" "$TOKEN" v1 "first layer" > /dev/null

  run curl -sSfL -H "Authorization: Bearer $TOKEN" \
    "$E2E_REGISTRY/v2/$REPOSITORY_NAME/blobs/$(sha256_digest_of "first layer")"

  assert_success
  assert_output "first layer"
}

@test "the tag list shows a pushed tag with the digest of its manifest" {
  local pushed_digest
  pushed_digest=$(push_image "$REPOSITORY_NAME" "$TOKEN" v1 "first layer")

  run api_get "projects/$PROJECT_SLUG/repositories/app/tags"

  assert_success
  assert_equal "$(echo "$output" | jq -r '.items | length')" 1
  assert_equal "$(echo "$output" | jq -r '.items[0].name')" v1
  assert_equal "$(echo "$output" | jq -r '.items[0].digest')" "$pushed_digest"
}

@test "pushing a tag again moves it to the new image" {
  push_image "$REPOSITORY_NAME" "$TOKEN" v1 "first layer" > /dev/null
  local second_digest
  second_digest=$(push_image "$REPOSITORY_NAME" "$TOKEN" v1 "second layer")

  run api_get "projects/$PROJECT_SLUG/repositories/app/tags"

  assert_success
  assert_equal "$(echo "$output" | jq -r '.items | length')" 1
  assert_equal "$(echo "$output" | jq -r '.items[0].digest')" "$second_digest"
}

@test "two images can share a layer" {
  push_image "$REPOSITORY_NAME" "$TOKEN" v1 "shared layer" > /dev/null

  run push_image "$REPOSITORY_NAME" "$TOKEN" v2 "shared layer"

  assert_success
}

@test "starting an upload without credentials is refused" {
  run curl -s -o /dev/null -w '%{http_code}' -X POST "$E2E_REGISTRY/v2/$REPOSITORY_NAME/blobs/uploads/"

  assert_output 401
}
