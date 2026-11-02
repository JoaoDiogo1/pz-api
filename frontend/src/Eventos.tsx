import { useEffect, useState } from 'react'
import { ErroAPI, buscarEventos } from './api'
import type { Evento } from './api'
import Cartao from './Cartao'
import { diaHora, motivoIndisponivel } from './formatar'

const INTERVALO_EVENTOS = 30000

// Cor do ponto e nome de cada tipo de evento.
const visual: Record<Evento['tipo'], { cor: string; nome: string }> = {
  ligar: { cor: 'bg-violet-400', nome: 'Ligar' },
  desligar: { cor: 'bg-zinc-400', nome: 'Desligar' },
  pronto: { cor: 'bg-emerald-400', nome: 'Pronto' },
  backup: { cor: 'bg-sky-400', nome: 'Backup' },
  falha: { cor: 'bg-red-500', nome: 'Falha' },
  temporada: { cor: 'bg-amber-400', nome: 'Temporada' },
  honra: { cor: 'bg-yellow-300', nome: 'Honra' },
  condecoracao: { cor: 'bg-yellow-300', nome: 'Medalha' },
  visual: { cor: 'bg-fuchsia-400', nome: 'Visual' },
  api: { cor: 'bg-amber-400', nome: 'Sistema' },
}

// Eventos é o histórico: quem ligou, quem desligou, backups e falhas.
function Eventos() {
  const [eventos, setEventos] = useState<Evento[] | null>(null)
  const [aviso, setAviso] = useState('')

  useEffect(() => {
    async function atualizar() {
      try {
        setEventos(await buscarEventos(30))
        setAviso('')
      } catch (e) {
        setAviso(e instanceof ErroAPI && e.status === 503 ? motivoIndisponivel(e.message) : 'Não foi possível consultar o histórico.')
      }
    }
    atualizar()
    const id = setInterval(atualizar, INTERVALO_EVENTOS)
    return () => clearInterval(id)
  }, [])

  return (
    <Cartao titulo="Histórico de eventos">
      {aviso && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
      {!aviso && !eventos && <p className="mt-3 text-sm text-zinc-400">Consultando...</p>}
      {eventos && eventos.length === 0 && <p className="mt-3 text-sm text-zinc-400">Nada anotado ainda.</p>}
      {eventos && eventos.length > 0 && (
        <div className="mt-3 max-h-80 overflow-y-auto">
          <table className="w-full text-left text-sm">
            <thead className="sticky top-0 bg-zinc-900 text-xs text-zinc-500">
              <tr>
                <th className="py-1.5 pr-3 font-medium">Horário</th>
                <th className="py-1.5 pr-3 font-medium">Quem</th>
                <th className="py-1.5 font-medium">Evento</th>
              </tr>
            </thead>
            <tbody className="tabular-nums">
              {eventos.map((e) => (
                <tr key={e.id} className="border-t border-zinc-800 align-top">
                  <td className="whitespace-nowrap py-2 pr-3 text-zinc-400">{diaHora(e.quando)}</td>
                  <td className="py-2 pr-3">{e.quem}</td>
                  <td className="py-2">
                    <span className="inline-flex items-center gap-2">
                      <span className={`h-2 w-2 shrink-0 rounded-full ${visual[e.tipo]?.cor ?? 'bg-zinc-500'}`} aria-hidden="true" />
                      <span className="sr-only">{visual[e.tipo]?.nome ?? e.tipo}: </span>
                      {e.detalhe}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Cartao>
  )
}

export default Eventos
