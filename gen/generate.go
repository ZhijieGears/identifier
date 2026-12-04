// Package gen holds the server and client generated from contract/openapi.yaml.
package gen

//go:generate go tool ogen --target . --package gen --clean ../contract/openapi.yaml
