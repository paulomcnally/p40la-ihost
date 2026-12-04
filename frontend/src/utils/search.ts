// Utilidad de búsqueda de listados (SPEC-184).
// Una sola regla de plegado de acentos/mayúsculas para todo el frontend.

export type SearchField = string | number | null | undefined

// foldText quita acentos y mayúsculas: "Marrón" -> "marron", "Núñez" -> "nunez" (SPEC-118).
export function foldText(value: string): string {
  return value.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
}

function fieldText(field: SearchField): string {
  if (field === null || field === undefined) return ''
  return foldText(String(field))
}

// matchesSearch compara por subcadena sin distinguir mayúsculas ni acentos.
// Con varias palabras, todas deben aparecer en alguno de los campos, en
// cualquier orden (REQ-018). Query vacía o solo espacios siempre coincide.
export function matchesSearch(query: string, fields: SearchField[]): boolean {
  const tokens = foldText(query).split(/\s+/).filter(Boolean)
  if (tokens.length === 0) return true
  const haystack = fields
    .map(fieldText)
    .filter((text) => text !== '')
  if (haystack.length === 0) return false
  return tokens.every((token) => haystack.some((text) => text.includes(token)))
}

// filterBySearch devuelve una lista nueva con los ítems que coinciden, sin
// mutar ni reordenar el array original. Con query vacía devuelve el mismo array.
export function filterBySearch<T>(
  items: T[],
  query: string,
  fields: (item: T) => SearchField[],
): T[] {
  if (query.trim() === '') return items
  return items.filter((item) => matchesSearch(query, fields(item)))
}
