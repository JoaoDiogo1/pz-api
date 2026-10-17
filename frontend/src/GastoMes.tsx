import { useEffect, useState } from 'react'
import { ErroAPI, buscarGasto } from './api'
import type { Gasto } from './api'
import Cartao from './Cartao'
import { dataHora, dolares, motivoIndisponivel } from './formatar'

// A API guarda a resposta por 24 h; pedir de novo a cada 30 min é de graça.
const INTERVALO_GASTO = 30 * 60 * 1000

// GastoMes mostra quanto a conta da AWS gastou no mês e a previsão.
function GastoMes() {
  const [gasto, setGasto] = useState<Gasto | null>(null)
  const [aviso, setAviso] = useState('')

  useEffect(() => {
    async function atualizar() {
      try {
        setGasto(await buscarGasto())
        setAviso('')
      } catch (e) {
        setAviso(e instanceof ErroAPI && (e.status === 503 || e.status === 502) ? motivoIndisponivel(e.message) : 'Não foi possível consultar o gasto.')
      }
    }
    atualizar()
    const id = setInterval(atualizar, INTERVALO_GASTO)
    return () => clearInterval(id)
  }, [])

  const fracao = gasto ? Math.min(1, (gasto.previsao ?? gasto.valor) / gasto.limite) : 0
  const passaDoLimite = gasto !== null && (gasto.previsao ?? gasto.valor) > gasto.limite

  return (
    <Cartao titulo="Gasto do mês">
      {aviso && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
      {!aviso && !gasto && <p className="mt-3 text-sm text-zinc-400">Consultando...</p>}
      {gasto && (
        <>
          <p className="mt-2 font-mono text-3xl font-semibold tabular-nums">{dolares(gasto.valor)}</p>
          <p className="mt-1 text-sm text-zinc-400">
            {gasto.previsao !== null ? <>Previsão até o fim do mês: <strong className="text-zinc-200">{dolares(gasto.previsao)}</strong></> : 'A AWS ainda não tem dados para prever.'}
          </p>
          <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-zinc-700">
            <div className={`h-full rounded-full ${passaDoLimite ? 'bg-red-500' : 'bg-emerald-500'}`} style={{ width: `${Math.round(fracao * 100)}%` }} />
          </div>
          <p className="mt-1.5 text-xs text-zinc-500">Limite do Budgets: {dolares(gasto.limite)}</p>
          {gasto.aviso && <p className="mt-2 text-xs text-amber-300">{motivoIndisponivel(gasto.aviso)}</p>}
          <p className="mt-2 text-xs text-zinc-500">
            Consultado em {dataHora(gasto.consultado_em)}. A AWS cobra por consulta, então a API pergunta no máximo uma vez por dia.
          </p>
        </>
      )}
    </Cartao>
  )
}

export default GastoMes
