//go:build tools

package tools

//go:generate npx @redocly/cli@latest bundle ../openapi/openapi.yml -o ../openapi.bundle.yml
