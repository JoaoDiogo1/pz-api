import { useEffect, useState } from 'react'
import { buscarTags, escolherTag, type OpcaoTag, type RespostaTags } from '../api'
import { hexCor } from './estilos'
import { Titulo } from './pecas'

// Os mesmos ícones em pixel art que o mod desenha no jogo (docs/arte/icones_do_jogo.py).
const icones = import.meta.glob<string>('./icones/*.png', { eager: true, import: 'default' })
function iconeDoJogo(nome?: string): string | undefined {
  return nome ? icones[`./icones/${nome}.png`] : undefined
}

// Plaquinha igual à do jogo: fundo escuro, cor da tag por cima, borda e ícone.
export function PlaquinhaDaTag({ opcao, perigo }: { opcao: OpcaoTag; perigo?: string }) {
  const cor = hexCor[opcao.cor] ?? hexCor.branco
  const icone = iconeDoJogo(opcao.pixel)
  return (
    <span
      className="inline-flex items-center gap-1.5 rounded-[2px] border-2 px-1.5 py-0.5 font-mono text-[13px] leading-none"
      style={{ borderColor: cor, background: `linear-gradient(${cor}48, ${cor}48), rgba(0,0,0,0.62)`, boxShadow: `0 0 0 2px ${cor}22`, color: cor, textShadow: '1px 1px 0 #000' }}
    >
      {icone && <img src={icone} alt="" width={16} height={16} style={{ imageRendering: 'pixelated' }} />}
      {comoNoJogo(opcao.texto)}
      {perigo && <span className="text-red-400">[{perigo}]</span>}
    </span>
  )
}

const nomeGrupo: Record<string, string> = {
  titulo: 'Título do admin',
  condecoracao: 'Condecorações',
  trilha: 'Trilhas',
  especial: 'Especiais',
  caminho: 'Caminho',
  especialista: 'Especialista',
  patente: 'Patente',
  conquista: 'Conquistas',
}

// O jogo mostra sem acento (a fonte e os arquivos do jogo lidam mal com acento).
function comoNoJogo(texto: string): string {
  return texto.normalize('NFD').replace(/[̀-ͯ]/g, '')
}

// A automática é a mesma regra do servidor: o título do admin, senão a
// condecoração mais forte; sem nenhum dos dois, fica sem tag.
function automatica(opcoes: OpcaoTag[]): OpcaoTag | undefined {
  return opcoes.find((o) => o.grupo === 'titulo' || o.grupo === 'condecoracao')
}

function grupos(opcoes: OpcaoTag[]): [string, OpcaoTag[]][] {
  const mapa = new Map<string, OpcaoTag[]>()
  for (const o of opcoes) {
    mapa.set(o.grupo, [...(mapa.get(o.grupo) ?? []), o])
  }
  return [...mapa.entries()]
}

// TagNoJogo: a tag que aparece em cima do personagem no jogo. O dono da ficha
// escolhe entre as que conquistou; o admin escolhe a de qualquer um. Para os
// outros (a API responde 403) o cartão não aparece.
export default function TagNoJogo({ jogador }: { jogador: string }) {
  const [dados, setDados] = useState<RespostaTags | null>(null)
  const [escondido, setEscondido] = useState(false)
  const [escolha, setEscolha] = useState('auto')
  const [estado, setEstado] = useState('')

  useEffect(() => {
    let vivo = true
    buscarTags(jogador)
      .then((r) => {
        if (vivo) {
          setDados(r)
          setEscolha(r.escolha)
        }
      })
      .catch(() => {
        if (vivo) setEscondido(true)
      })
    return () => {
      vivo = false
    }
  }, [jogador])

  if (escondido || !dados) {
    return null
  }
  const previa = escolha === 'nenhuma' ? undefined : escolha === 'auto' ? automatica(dados.opcoes) : dados.opcoes.find((o) => o.id === escolha)
  const mudou = escolha !== dados.escolha

  async function salvar() {
    setEstado('salvando')
    try {
      await escolherTag(jogador, escolha)
      setDados((d) => (d ? { ...d, escolha } : d))
      setEstado('Salvo! Aparece no jogo em até 1 minuto.')
    } catch (erro) {
      setEstado(erro instanceof Error ? `Não deu para salvar: ${erro.message}` : 'Não deu para salvar.')
    }
  }

  return (
    <div className="rounded-lg bg-zinc-800/50 p-3">
      <Titulo>🏷️ Tag no jogo</Titulo>
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
        <div className="flex min-h-[4.5rem] min-w-[11rem] flex-col items-center justify-center rounded-md bg-zinc-950/80 px-4 py-2 font-mono text-sm" aria-label="Como aparece no jogo">
          {previa ? <PlaquinhaDaTag opcao={previa} /> : <span className="text-zinc-500 italic">sem tag</span>}
          <span className="mt-1.5 text-zinc-200" style={{ textShadow: '1px 1px 0 #000' }}>
            {dados.jogador}
          </span>
        </div>
        <div className="flex-1 space-y-2">
          <select
            value={escolha}
            onChange={(e) => {
              setEscolha(e.target.value)
              setEstado('')
            }}
            aria-label="Escolher a tag"
            className="w-full rounded-lg border border-zinc-700 bg-zinc-950/60 px-2 py-1.5 text-sm text-zinc-100"
          >
            <option value="auto">Automática (a melhor que tiver)</option>
            <option value="nenhuma">Sem tag</option>
            {grupos(dados.opcoes).map(([grupo, lista]) => (
              <optgroup key={grupo} label={nomeGrupo[grupo] ?? grupo}>
                {lista.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.texto}
                  </option>
                ))}
              </optgroup>
            ))}
          </select>
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={salvar}
              disabled={!mudou || estado === 'salvando'}
              className="rounded-lg bg-violet-600 px-3 py-1.5 text-sm font-semibold text-white disabled:cursor-not-allowed disabled:opacity-40"
            >
              {estado === 'salvando' ? 'Salvando…' : 'Salvar'}
            </button>
            {estado && estado !== 'salvando' && <span className="text-xs text-zinc-300">{estado}</span>}
          </div>
          <p className="text-[11px] leading-snug text-zinc-500">
            Aparece em cima do personagem para quem estiver perto. O perigo da vida atual ([Perigoso], [Letal], [Ceifador]) entra do lado, sozinho. Só as tags que você já conquistou.
          </p>
        </div>
      </div>
    </div>
  )
}
