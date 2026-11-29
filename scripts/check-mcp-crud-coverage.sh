#!/usr/bin/env bash
#
# check-mcp-crud-coverage.sh — Guardrail DELIV-MCP-CRUD.
#
# Verifica que toda entidad CRUD tocada por una spec tenga tools MCP para
# crear/leer/listar/editar/eliminar, que las tools existan en contracts.json
# con la anotación correcta y que las migraciones staged estén declaradas en
# docs/mcp/tools/crud-coverage.json.
#
# Uso:
#   ./scripts/check-mcp-crud-coverage.sh --check-map
#   ./scripts/check-mcp-crud-coverage.sh --staged
#
# Es un comando de desarrollo: no se ejecuta en el iHost.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT}"

exec go run ./scripts/mcp-crud "$@"
