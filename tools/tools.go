//go:build tools

package tools

//go:generate npx @redocly/cli@latest bundle ../openapi/openapi.yml -o ../openapi.bundle.yml
//go:generate go tool ogen -config ../.ogen.yml -target ../selfcloud_backend/server_gen -package server_gen -clean ../openapi.bundle.yml

//go:generate npx @redocly/cli@latest generate-client ../openapi.bundle.yml --output ../frontend/app/services/api.generated.ts
