import { useEffect, useState } from 'react'
import { ErroAPI, listarDiagnosticos, rodarDiagnostico } from './api'
import type { ComandoDiagnostico, ResultadoDiagnostico } from './api'
import Cartao from './Cartao'
import LogAoVivo from './LogAoVivo'
import { dataHora, motivoIndisponivel } from './formatar'

// Diagnostico: botões de comandos fixos e só de leitura, a saída do último
// comando e o log do jogo ao vivo. Não existe campo para digitar comando.
function Diagnostico() {
  const [comandos, setComandos] = useState<ComandoDiagnostico[] | null>(null)
  const [aviso, setAviso] = useState('')
  const [escolhido, setEscolhido] = useState('')
  const [resultado, setResultado] = useState<ResultadoDiagnostico | null>(null)
  const [rodando, setRodando] = useState(false)
  const [filtro, setFiltro] = useState('')
  const [copiado, setCopiado] = useState(false)

  useEffect(() => {
    listarDiagnosticos()
      .then(setComandos)
      .catch((e) => setAviso(e instanceof ErroAPI && e.status === 503 ? motivoIndisponivel(e.message) : 'Não foi possível carregar os comandos.'))
  }, [])

  async function rodar(id: string) {
    setEscolhido(id)
    setRodando(true)
    setCopiado(false)
    try {
      setResultado(await rodarDiagnostico(id))
    } catch {
      setResultado(null)
      setAviso('O comando não respondeu. A máquina pode estar desligando, ou o SSM demorou demais.')
    } finally {
      setRodando(false)
    }
  }

  async function copiar() {
    if (!resultado) return
    try {
      await navigator.clipboard.writeText(resultado.saida)
      setCopiado(true)
    } catch {
      setCopiado(false)
    }
  }

  const linhas = (resultado?.saida ?? '').split('\n')
  const visiveis = filtro ? linhas.filter((l) => l.toLowerCase().includes(filtro.toLowerCase())) : linhas

  return (
    <div className="mt-6 grid items-start gap-4 lg:grid-cols-[18rem_1fr]">
      <Cartao titulo="Comandos">
        <p className="mt-1 text-xs text-zinc-500">Fixos e só de leitura. Não existe campo para digitar comando.</p>
        {aviso && !comandos && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
        <div className="mt-3 flex flex-col gap-2">
          {comandos?.map((c) => (
            <button
              key={c.id}
              onClick={() => rodar(c.id)}
              disabled={rodando}
              aria-pressed={escolhido === c.id}
              className={`flex min-h-12 flex-col items-start justify-center rounded-lg border px-3 py-2 text-left disabled:cursor-wait ${
                escolhido === c.id ? 'border-violet-500 bg-violet-950/70' : 'border-zinc-800 bg-zinc-800/60 hover:bg-zinc-800'
              }`}
            >
              <span className="text-sm font-medium">{c.nome}</span>
              <span className="text-xs text-zinc-400">{c.descricao}</span>
            </button>
          ))}
        </div>
        <p className="mt-3 text-xs text-zinc-500">
          Precisa de mais? O terminal completo é pelo Session Manager, no console da AWS.
        </p>
      </Cartao>

      <div className="space-y-4 min-w-0">
        <Cartao
          titulo="Saída"
          extra={
            resultado && (
              <div className="flex gap-2">
                <input
                  value={filtro}
                  onChange={(e) => setFiltro(e.target.value)}
                  placeholder="Filtrar"
                  aria-label="Filtrar linhas da saída"
                  className="w-32 rounded-lg border border-zinc-700 bg-zinc-950 px-2 py-1 text-xs outline-none focus:border-violet-500"
                />
                <button onClick={copiar} className="rounded-lg border border-zinc-700 px-2 py-1 text-xs hover:bg-zinc-800">
                  {copiado ? 'Copiado' : 'Copiar saída'}
                </button>
              </div>
            )
          }
        >
          {!resultado && !rodando && <p className="mt-3 text-sm text-zinc-400">Escolha um comando ao lado.</p>}
          {rodando && <p className="mt-3 text-sm text-zinc-400">Rodando pelo SSM (leva alguns segundos)...</p>}
          {resultado && !rodando && (
            <>
              <pre className="mt-3 max-h-96 overflow-auto rounded-lg bg-zinc-950 p-3 font-mono text-xs leading-relaxed text-zinc-200">
                <span className="text-violet-300">$ {resultado.exibido}</span>
                {'\n'}
                {visiveis.join('\n')}
              </pre>
              {resultado.erro && <p className="mt-2 text-xs text-red-300">Erro: {resultado.erro}</p>}
              <p className="mt-2 text-xs text-zinc-500">
                Rodado em {dataHora(resultado.executado_em)}. IPs de fora, IDs da AWS e números longos saem mascarados.
              </p>
            </>
          )}
        </Cartao>
        <LogAoVivo />
      </div>
    </div>
  )
}

export default Diagnostico
