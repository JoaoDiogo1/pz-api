import { useEffect, useState } from 'react'
import { ErroAPI, buscarSaude } from './api'
import type { Saude } from './api'
import Cartao from './Cartao'
import { bytesEmGB, duracao, motivoIndisponivel } from './formatar'

const INTERVALO_SAUDE = 10000

// SaudeMaquina mostra CPU, memória, memória do jogo e disco da máquina.
function SaudeMaquina() {
  const [saude, setSaude] = useState<Saude | null>(null)
  const [aviso, setAviso] = useState('')

  useEffect(() => {
    async function atualizar() {
      try {
        setSaude(await buscarSaude())
        setAviso('')
      } catch (e) {
        setAviso(e instanceof ErroAPI && e.status === 503 ? motivoIndisponivel(e.message) : 'Não foi possível ler a saúde da máquina.')
      }
    }
    atualizar()
    const id = setInterval(atualizar, INTERVALO_SAUDE)
    return () => clearInterval(id)
  }, [])

  const extra = saude && <span className="text-xs text-zinc-500">ligada há {duracao(saude.ligada_ha_segundos)}</span>

  return (
    <Cartao titulo="Saúde da máquina" extra={extra}>
      {aviso && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
      {!aviso && !saude && <p className="mt-3 text-sm text-zinc-400">Consultando...</p>}
      {saude && (
        <div className="mt-3 grid gap-3 sm:grid-cols-2">
          <Medidor rotulo="CPU" valor={`${saude.cpu_percent.toLocaleString('pt-BR')}%`} fracao={saude.cpu_percent / 100} detalhe={`${saude.nucleos} vCPU`} />
          <Medidor
            rotulo="Memória"
            valor={`${bytesEmGB(saude.mem_usada)} / ${bytesEmGB(saude.mem_total)} GB`}
            fracao={saude.mem_usada / (saude.mem_total || 1)}
            detalhe={saude.swap_total > 0 ? `swap: ${bytesEmGB(saude.swap_usada)} de ${bytesEmGB(saude.swap_total)} GB` : 'sem swap'}
          />
          {saude.jogo ? (
            <Medidor
              rotulo="Memória do jogo"
              valor={saude.jogo.heap_max > 0 ? `${bytesEmGB(saude.jogo.mem_usada)} / ${bytesEmGB(saude.jogo.heap_max)} GB` : `${bytesEmGB(saude.jogo.mem_usada)} GB`}
              fracao={saude.jogo.heap_max > 0 ? saude.jogo.mem_usada / saude.jogo.heap_max : 0}
              detalhe={saude.jogo.heap_max > 0 ? `heap configurado: -Xmx${Math.round(saude.jogo.heap_max / 1024 ** 3)}g` : 'heap não encontrado na linha de comando'}
            />
          ) : (
            <Medidor rotulo="Memória do jogo" valor="jogo parado" fracao={0} detalhe="o processo do jogo não está rodando" />
          )}
          <Medidor
            rotulo="Disco"
            valor={`${bytesEmGB(saude.disco_usado)} / ${bytesEmGB(saude.disco_total)} GB`}
            fracao={saude.disco_usado / (saude.disco_total || 1)}
            detalhe={`${bytesEmGB(saude.disco_total - saude.disco_usado)} GB livres`}
          />
        </div>
      )}
    </Cartao>
  )
}

// Medidor: rótulo, valor, barra e uma linha de detalhe. A barra fica âmbar
// acima de 80% e vermelha acima de 90%.
function Medidor({ rotulo, valor, fracao, detalhe }: { rotulo: string; valor: string; fracao: number; detalhe: string }) {
  const pct = Math.max(0, Math.min(100, Math.round(fracao * 100)))
  let cor = 'bg-violet-500'
  if (pct > 80) cor = 'bg-amber-400'
  if (pct > 90) cor = 'bg-red-500'
  return (
    <div className="rounded-lg bg-zinc-800/80 p-3">
      <div className="flex items-baseline justify-between gap-2">
        <span className="text-xs text-zinc-400">{rotulo}</span>
        <span className="font-mono text-sm font-semibold tabular-nums">{valor}</span>
      </div>
      <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-zinc-700" role="meter" aria-label={rotulo} aria-valuenow={pct} aria-valuemin={0} aria-valuemax={100}>
        <div className={`h-full rounded-full ${cor}`} style={{ width: `${pct}%` }} />
      </div>
      <p className="mt-1.5 text-xs text-zinc-500">{detalhe}</p>
    </div>
  )
}

export default SaudeMaquina
