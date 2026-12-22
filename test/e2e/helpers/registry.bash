# Prints a registry token for the repository $1 and the actions $2, like push,pull.
registry_token() {
  curl -sSf -u "e2e:$E2E_PAT" -G "$E2E_REGISTRY/v2/token" \
    --data-urlencode "service=dockyard:$E2E_TENANT" \
    --data-urlencode "scope=repository:$1:$2" | jq -r .token
}

# Uploads the content $3 as a blob of the repository $1 with the registry token $2.
upload_blob() {
  local repository=$1 token=$2 content=$3 digest location separator
  digest=$(sha256_digest_of "$content")
  location=$(curl -sSf -o /dev/null -D - -X POST -H "Authorization: Bearer $token" \
    "$E2E_REGISTRY/v2/$repository/blobs/uploads/" | header_value location)
  separator='?'
  [[ $location == *\?* ]] && separator='&'
  curl -sSf -o /dev/null -X PUT -H "Authorization: Bearer $token" \
    "$E2E_REGISTRY$location${separator}digest=$digest" --data-binary "$content"
}

# Pushes an image with one layer, with the content $4, as the tag $3 of the
# repository $1 with the registry token $2. Prints the digest of its manifest.
push_image() {
  local repository=$1 token=$2 tag=$3 layer=$4 config manifest
  config="{\"architecture\":\"amd64\",\"os\":\"linux\",\"rootfs\":{\"type\":\"layers\",\"diff_ids\":[]},\"layer\":\"$layer\"}"
  upload_blob "$repository" "$token" "$layer"
  upload_blob "$repository" "$token" "$config"
  manifest=$(jq -nc \
    --arg config_digest "$(sha256_digest_of "$config")" --argjson config_size "${#config}" \
    --arg layer_digest "$(sha256_digest_of "$layer")" --argjson layer_size "${#layer}" \
    '{schemaVersion: 2,
      mediaType: "application/vnd.oci.image.manifest.v1+json",
      config: {mediaType: "application/vnd.oci.image.config.v1+json", digest: $config_digest, size: $config_size},
      layers: [{mediaType: "application/vnd.oci.image.layer.v1.tar", digest: $layer_digest, size: $layer_size}]}')
  curl -sSf -o /dev/null -D - -X PUT -H "Authorization: Bearer $token" \
    -H 'Content-Type: application/vnd.oci.image.manifest.v1+json' \
    "$E2E_REGISTRY/v2/$repository/manifests/$tag" --data-binary "$manifest" | header_value docker-content-digest
}
