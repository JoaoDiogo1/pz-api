import { useEffect, useState } from 'react'
import { ErroAPI, buscarEstatisticas } from './api'
import type { RelatorioEstatisticas } from './api'
import { dataHora, minutosEmHoras, motivoIndisponivel } from './formatar'

// O servidor recalcula a cada 5 min; consultar a cada 1 min basta.
const INTERVALO_ESTATISTICAS = 60000

// Estatisticas mostra o tempo jogado por pessoa, lido do log do servidor.
function Estatisticas() {
  const [relatorio, setRelatorio] = useState<RelatorioEstatisticas | null>(null)
  const [aviso, setAviso] = useState('')

  useEffect(() => {
    async function atualizar() {
      try {
        setRelatorio(await buscarEstatisticas())
        setAviso('')
      } catch (e) {
        if (e instanceof ErroAPI && e.status === 503) {
          setAviso(motivoIndisponivel(e.message))
        } else {
          setAviso('Não foi possível consultar as estatísticas.')
        }
      }
    }
    atualizar()
    const id = setInterval(atualizar, INTERVALO_ESTATISTICAS)
    return () => clearInterval(id)
  }, [])

  const jogadores = relatorio?.jogadores ?? []

  return (
    <div className="rounded-xl border border-zinc-800 bg-zinc-900/85 p-5 backdrop-blur-sm">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm text-zinc-400">Tempo jogado</p>
        {relatorio && !relatorio.atualizado && (
          <span className="rounded-md bg-amber-950 px-2 py-0.5 text-xs text-amber-300" data-desatualizado>
            desatualizado
          </span>
        )}
      </div>

      {aviso && !relatorio && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
      {!aviso && !relatorio && <p className="mt-3 text-sm text-zinc-400">Consultando...</p>}

      {relatorio && (
        <>
          <dl className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-3">
            <Numero rotulo="Sessões" valor={String(relatorio.total_sessoes)} />
            <Numero rotulo="Pico simultâneo" valor={String(relatorio.pico_simultaneo)} />
            <Numero rotulo="Jogadores" valor={String(jogadores.length)} />
          </dl>

          {jogadores.length === 0 ? (
            <p className="mt-4 text-sm text-zinc-400">Ninguém jogou ainda.</p>
          ) : (
            <div className="mt-4 overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="text-xs text-zinc-500">
                  <tr>
                    <th className="pb-2 font-medium">Jogador</th>
                    <th className="pb-2 text-right font-medium">Sessões</th>
                    <th className="pb-2 text-right font-medium">Tempo</th>
                    <th className="pb-2 text-right font-medium">Última entrada</th>
                  </tr>
                </thead>
                <tbody>
                  {jogadores.map((j) => (
                    <tr key={j.jogador} className="border-t border-zinc-800">
                      <td className="py-2">
                        <span className="flex items-center gap-2">
                          {j.jogador}
                          {j.online && (
                            <span className="rounded bg-emerald-950 px-1.5 text-xs text-emerald-300">online</span>
                          )}
                        </span>
                      </td>
                      <td className="py-2 text-right tabular-nums">{j.sessoes}</td>
                      <td className="py-2 text-right tabular-nums">{minutosEmHoras(j.minutos_jogados)}</td>
                      <td className="py-2 text-right text-zinc-400">{dataHora(j.ultima_entrada)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          <p className="mt-3 text-xs text-zinc-500">Calculado até {dataHora(relatorio.calculado_ate)}</p>
        </>
      )}
    </div>
  )
}

function Numero({ rotulo, valor }: { rotulo: string; valor: string }) {
  return (
    <div className="rounded-lg bg-zinc-800/60 px-3 py-2">
      <dt className="text-xs text-zinc-500">{rotulo}</dt>
      <dd className="text-lg font-semibold tabular-nums">{valor}</dd>
    </div>
  )
}

export default Estatisticas
