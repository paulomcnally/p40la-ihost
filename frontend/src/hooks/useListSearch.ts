import { useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'

const MAX_LENGTH = 100

// useListSearch sincroniza el término de búsqueda con ?q= (SPEC-184).
// Escribe con replace para no llenar el historial y preserva el resto de los
// parámetros (tab, status, year, month, home, scope...).
export function useListSearch(param = 'q'): [string, (value: string) => void] {
  const [searchParams, setSearchParams] = useSearchParams()
  const value = (searchParams.get(param) ?? '').slice(0, MAX_LENGTH)

  const setValue = useCallback(
    (next: string) => {
      const input = next.slice(0, MAX_LENGTH)
      setSearchParams(
        (prev) => {
          const params = new URLSearchParams(prev)
          if (input.trim() === '') params.delete(param)
          else params.set(param, input)
          return params
        },
        { replace: true },
      )
    },
    [param, setSearchParams],
  )

  return [value, setValue]
}
