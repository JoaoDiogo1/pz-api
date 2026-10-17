import { useEffect, useRef, useState } from 'react'
import { ErroAPI, buscarLogJogo } from './api'
import Cartao from './Cartao'
import { motivoIndisponivel } from './formatar'

const INTERVALO_LOG = 3000
const MAXIMO_LINHAS = 500

// LogAoVivo mostra o console do jogo chegando, como um tail -f: pergunta à
// API a cada 3 s o que tem de novo depois da última posição.
function LogAoVivo() {
  const [linhas, setLinhas] = useState<string[]>([])
  const [pausado, setPausado] = useState(false)
  const [aviso, setAviso] = useState('')
  const posicao = useRef(-1)
  const caixa = useRef<HTMLPreElement>(null)

  useEffect(() => {
    if (pausado) return
    let ativo = true
    async function buscar() {
      try {
        const trecho = await buscarLogJogo(posicao.current)
        if (!ativo) return
        posicao.current = trecho.proximo
        setAviso('')
        if (trecho.linhas.length > 0) {
          setLinhas((atuais) => {
            const base = trecho.reiniciado ? ['--- o jogo começou um log novo ---'] : atuais
            return [...base, ...trecho.linhas].slice(-MAXIMO_LINHAS)
          })
        }
      } catch (e) {
        if (ativo) setAviso(e instanceof ErroAPI && e.status === 503 ? motivoIndisponivel(e.message) : 'Sem resposta do log agora.')
      }
    }
    buscar()
    const id = setInterval(buscar, INTERVALO_LOG)
    return () => {
      ativo = false
      clearInterval(id)
    }
  }, [pausado])

  // Rola para o fim quando chega linha nova, se a pessoa já estava no fim.
  useEffect(() => {
    const el = caixa.current
    if (el && el.scrollHeight - el.scrollTop - el.clientHeight < 80) {
      el.scrollTop = el.scrollHeight
    }
  }, [linhas])

  return (
    <Cartao
      titulo="Log do jogo ao vivo"
      extra={
        <button onClick={() => setPausado(!pausado)} className="rounded-lg border border-zinc-700 px-2 py-1 text-xs hover:bg-zinc-800">
          {pausado ? 'Continuar' : 'Pausar'}
        </button>
      }
    >
      {aviso && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
      <pre ref={caixa} className="mt-3 h-72 overflow-auto rounded-lg bg-zinc-950 p-3 font-mono text-xs leading-relaxed text-zinc-300" aria-live="off">
        {linhas.length > 0 ? linhas.join('\n') : 'Aguardando linhas...'}
      </pre>
    </Cartao>
  )
}

export default LogAoVivo
