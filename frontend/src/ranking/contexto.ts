import { createContext, useContext } from 'react'
import type { Aparencia, RespostaRanking, Temporada } from '../api'

export type DadosDoRanking = {
  dados: RespostaRanking | null
  temporadas: Temporada[]
  aviso: string
  atualizar: () => Promise<void>
  aparencias: Map<string, Aparencia> // chave: nome em minúsculas
}

export const ContextoRanking = createContext<DadosDoRanking>({
  dados: null,
  temporadas: [],
  aviso: '',
  atualizar: async () => {},
  aparencias: new Map(),
})

// useRanking dá o ranking carregado uma vez para todas as telas.
export function useRanking(): DadosDoRanking {
  return useContext(ContextoRanking)
}
