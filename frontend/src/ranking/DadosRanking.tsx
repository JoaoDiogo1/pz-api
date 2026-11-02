import { useCallback, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { ErroAPI, buscarRanking, listarTemporadas } from '../api'
import type { Aparencia, RespostaRanking, Temporada } from '../api'
import { motivoIndisponivel } from '../formatar'
import { ContextoRanking } from './contexto'

// O servidor guarda o ranking por 1 min; consultar a cada 2 min basta.
const INTERVALO_RANKING = 120000

// DadosRanking busca o ranking uma vez para o painel inteiro: as telas do
// Ranking e os nomes coloridos (jogadores online, linha do tempo...).
function DadosRanking({ children }: { children: ReactNode }) {
  const [dados, setDados] = useState<RespostaRanking | null>(null)
  const [temporadas, setTemporadas] = useState<Temporada[]>([])
  const [aviso, setAviso] = useState('')

  const atualizar = useCallback(async () => {
    try {
      setDados(await buscarRanking())
      setAviso('')
    } catch (e) {
      setAviso(e instanceof ErroAPI && e.status === 503 ? motivoIndisponivel(e.message) : 'Não foi possível montar o ranking.')
    }
    try {
      setTemporadas(await listarTemporadas())
    } catch {
      // sem temporadas: o ranking ainda funciona
    }
  }, [])

  useEffect(() => {
    atualizar()
    const id = setInterval(atualizar, INTERVALO_RANKING)
    return () => clearInterval(id)
  }, [atualizar])

  const aparencias = useMemo(() => {
    const m = new Map<string, Aparencia>()
    for (const j of dados?.jogadores ?? []) {
      if (j.aparencia) m.set(j.nome.toLowerCase(), j.aparencia)
    }
    return m
  }, [dados])

  const valor = useMemo(() => ({ dados, temporadas, aviso, atualizar, aparencias }), [dados, temporadas, aviso, atualizar, aparencias])
  return <ContextoRanking.Provider value={valor}>{children}</ContextoRanking.Provider>
}

export default DadosRanking
