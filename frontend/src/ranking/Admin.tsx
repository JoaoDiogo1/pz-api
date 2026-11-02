import { useCallback, useEffect, useState } from 'react'
import { ErroAPI, condecorar, limparVisual, listarCondecoracoes, novaTemporada, retirarCondecoracao, salvarVisual } from '../api'
import type { GrupoCatalogo, ItemCatalogo, JogadorRanking, ListaCondecoracoes } from '../api'
import Cartao from '../Cartao'
import NomeJogador, { NomeVisual } from '../NomeJogador'
import { dataHora, motivoIndisponivel } from '../formatar'
import { useRanking } from './contexto'
import { aparenciaAutomatica, hexCor, nomeEfeito, nomeNivel, simboloNivel } from './estilos'
import { Abas, Carregando, CartaoCondecoracao, Titulo } from './pecas'
import { TemporadaAnterior } from './Telas'

const campo = 'mt-1 block w-full rounded-lg border border-zinc-700 bg-zinc-950/60 px-3 py-2 text-sm text-zinc-100'

function mensagemDeErro(e: unknown, padrao: string): string {
  return e instanceof ErroAPI ? motivoIndisponivel(e.message) : padrao
}

// useListaAdmin: medalhas dadas nesta temporada e os nomes personalizados.
function useListaAdmin() {
  const [lista, setLista] = useState<ListaCondecoracoes | null>(null)
  const [erro, setErro] = useState('')
  const recarregar = useCallback(async () => {
    try {
      setLista(await listarCondecoracoes())
      setErro('')
    } catch (e) {
      setErro(mensagemDeErro(e, 'Não foi possível listar as medalhas.'))
    }
  }, [])
  useEffect(() => {
    recarregar()
  }, [recarregar])
  return { lista, erro, recarregar }
}

function EscolherJogador({ jogadores, valor, aoMudar }: { jogadores: JogadorRanking[]; valor: string; aoMudar: (n: string) => void }) {
  return (
    <label className="block text-xs text-zinc-400">
      Jogador
      <select value={valor} onChange={(e) => aoMudar(e.target.value)} className={campo}>
        <option value="">Escolha...</option>
        {jogadores.map((j) => (
          <option key={j.nome} value={j.nome}>
            {j.nome}
          </option>
        ))}
      </select>
    </label>
  )
}

const grupos: { id: GrupoCatalogo; nome: string }[] = [
  { id: 'heroico', nome: '🛡️ Heroicas' },
  { id: 'sombrio', nome: '💀 Sombrias' },
  { id: 'trilha', nome: '📊 Em níveis' },
  { id: 'especial', nome: '⭐ Especiais' },
  { id: 'conquista', nome: '🏅 Conquistas' },
]

// Condecorar (admin): dá qualquer medalha do catálogo, repete e retira.
export function Condecorar() {
  const { dados, aviso, atualizar } = useRanking()
  const { lista, erro, recarregar } = useListaAdmin()
  const [jogador, setJogador] = useState('')
  const [grupo, setGrupo] = useState<GrupoCatalogo>('heroico')
  const [escolhida, setEscolhida] = useState<ItemCatalogo | null>(null)
  const [nivel, setNivel] = useState(1)
  const [motivo, setMotivo] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [mensagem, setMensagem] = useState('')
  const [filtrar, setFiltrar] = useState(true)

  if (!dados) {
    return (
      <Cartao titulo="🎖️ Condecorar">
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  const catalogo = dados.catalogo ?? []
  const itens = catalogo.filter((i) => i.grupo === grupo)
  const faltaMotivo = Boolean(escolhida?.motivo) && !motivo.trim()

  async function dar() {
    if (!escolhida || !jogador) return
    const nomeMedalha = escolhida.niveis ? `${escolhida.nome} ${nomeNivel[nivel - 1]}` : escolhida.nome
    if (escolhida.motivo && !window.confirm(`Dar ${escolhida.icone} ${nomeMedalha} (lendária, +${escolhida.pontos}) para ${jogador}?`)) return
    setEnviando(true)
    setMensagem('')
    try {
      await condecorar(jogador, escolhida.id, escolhida.niveis ? nivel : 0, motivo.trim())
      setMensagem(`${escolhida.icone} ${nomeMedalha} dada para ${jogador}.`)
      setMotivo('')
      await Promise.all([recarregar(), atualizar()])
    } catch (e) {
      setMensagem(mensagemDeErro(e, 'Não foi possível dar a medalha.'))
    } finally {
      setEnviando(false)
    }
  }

  async function retirar(id: number, texto: string) {
    if (!window.confirm(`Retirar ${texto}?`)) return
    try {
      await retirarCondecoracao(id)
      await Promise.all([recarregar(), atualizar()])
    } catch (e) {
      setMensagem(mensagemDeErro(e, 'Não foi possível retirar a medalha.'))
    }
  }

  const dadas = (lista?.concedidas ?? []).filter((c) => !filtrar || !jogador || c.jogador.toLowerCase() === jogador.toLowerCase())

  return (
    <div className="space-y-4">
      <Cartao titulo="🎖️ Condecorar (admin)">
        <div className="mt-3 grid gap-3 sm:grid-cols-[16rem_1fr] sm:items-end">
          <EscolherJogador jogadores={dados.jogadores} valor={jogador} aoMudar={setJogador} />
          <p className="text-xs text-zinc-500">Todas as {catalogo.length} medalhas podem ser dadas. Repetir conta de novo (×2, ×3); dá para retirar na lista abaixo.</p>
        </div>
        <div className="mt-4">
          <Abas
            atual={grupo}
            aoEscolher={(g) => {
              setGrupo(g)
              setEscolhida(null)
            }}
            abas={grupos.map((g) => ({ id: g.id, nome: `${g.nome} (${catalogo.filter((i) => i.grupo === g.id).length})` }))}
          />
        </div>
        <ul className="mt-3 grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4">
          {itens.map((i) => (
            <li key={i.id}>
              <button
                onClick={() => setEscolhida(i)}
                aria-pressed={escolhida?.id === i.id}
                title={i.descricao}
                className={`w-full rounded-lg px-2.5 py-2 text-left text-sm ${escolhida?.id === i.id ? 'bg-violet-700 text-white ring-2 ring-violet-400' : 'bg-zinc-800 text-zinc-200 hover:bg-zinc-700'}`}
              >
                <span aria-hidden="true">{i.icone}</span> {i.nome}
                <span className="block text-[11px] opacity-70">{i.pontos ? `+${i.pontos}${i.niveis ? ' no diamante' : ''}` : '0 pontos'}</span>
              </button>
            </li>
          ))}
        </ul>

        {escolhida && (
          <div className="mt-4 grid gap-4 rounded-xl bg-zinc-950/50 p-4 md:grid-cols-[14rem_1fr]">
            {escolhida.raridade ? (
              <CartaoCondecoracao item={escolhida} />
            ) : (
              <div className="rounded-xl border border-zinc-700 bg-zinc-800/60 p-3">
                <span className="text-3xl">{escolhida.icone}</span>
                <p className="mt-1 font-semibold">{escolhida.nome}</p>
                <p className="text-xs text-zinc-400">{escolhida.descricao}</p>
              </div>
            )}
            <div className="space-y-3">
              {escolhida.niveis && (
                <div>
                  <p className="text-xs text-zinc-400">Nível</p>
                  <div className="mt-1 flex flex-wrap gap-1.5">
                    {nomeNivel.map((n, i) => (
                      <button key={n} onClick={() => setNivel(i + 1)} className={`rounded-lg px-3 py-1.5 text-sm ${nivel === i + 1 ? 'bg-violet-600 text-white' : 'bg-zinc-800 text-zinc-300'}`}>
                        {simboloNivel[i + 1]} {n}
                      </button>
                    ))}
                  </div>
                  <p className="mt-1 text-xs text-zinc-500">Se o jogador já tiver um nível maior pelo jogo, fica o maior.</p>
                </div>
              )}
              <label className="block text-xs text-zinc-400">
                Motivo {escolhida.motivo ? <strong className="text-amber-300">(obrigatório)</strong> : '(opcional)'}
                <input value={motivo} onChange={(e) => setMotivo(e.target.value)} maxLength={120} placeholder="Segurou a base contra 40 NPCs" className={campo} />
              </label>
              <button
                onClick={dar}
                disabled={enviando || !jogador || faltaMotivo}
                className="rounded-lg bg-yellow-500 px-4 py-2 text-sm font-semibold text-zinc-950 hover:bg-yellow-400 disabled:opacity-50"
              >
                {enviando ? 'Dando...' : jogador ? `Dar para ${jogador}` : 'Escolha o jogador'}
              </button>
            </div>
          </div>
        )}
        {mensagem && <p className="mt-3 text-sm text-zinc-200">{mensagem}</p>}
      </Cartao>

      <Cartao
        titulo="Dadas nesta temporada"
        extra={
          jogador && (
            <label className="flex items-center gap-2 text-xs text-zinc-400">
              <input type="checkbox" checked={filtrar} onChange={(e) => setFiltrar(e.target.checked)} /> só de {jogador}
            </label>
          )
        }
      >
        {erro && <p className="mt-2 text-sm text-red-300">{erro}</p>}
        {!lista && !erro && <Carregando aviso="" />}
        {lista && dadas.length === 0 && <p className="mt-2 text-sm text-zinc-400">Nenhuma medalha dada ainda.</p>}
        <ul className="mt-2 max-h-96 space-y-1 overflow-y-auto pr-1 text-sm">
          {dadas.map((c) => {
            const texto = `${c.icone} ${c.nome}${c.nivel ? ` ${nomeNivel[c.nivel - 1]}` : ''}`
            return (
              <li key={c.id} className="flex flex-wrap items-center gap-x-2 gap-y-1 rounded-lg bg-zinc-800/50 px-3 py-1.5">
                <span>{texto}</span>
                <span className="text-zinc-500">→</span>
                <NomeJogador nome={c.jogador} />
                {c.motivo && <span className="text-xs text-zinc-400">“{c.motivo}”</span>}
                <span className="text-xs text-zinc-500">
                  · {c.por} · {dataHora(c.quando)}
                </span>
                <button onClick={() => retirar(c.id, `${texto} de ${c.jogador}`)} className="ml-auto rounded-md border border-red-900 px-2 py-0.5 text-xs text-red-300 hover:bg-red-950">
                  Retirar
                </button>
              </li>
            )
          })}
        </ul>
      </Cartao>
    </div>
  )
}

const AUTO = ''

// Personalizar (admin): cor, efeito, emojis e título do nome no painel.
export function Personalizar() {
  const { dados, aviso, atualizar } = useRanking()
  const { lista, erro, recarregar } = useListaAdmin()
  const [jogador, setJogador] = useState('')
  const [cor, setCor] = useState(AUTO)
  const [efeito, setEfeito] = useState(AUTO)
  const [emojis, setEmojis] = useState<string[]>([])
  const [titulo, setTitulo] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [mensagem, setMensagem] = useState('')

  if (!dados) {
    return (
      <Cartao titulo="🎨 Personalizar jogador">
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  const alvo = dados.jogadores.find((j) => j.nome === jogador)
  const auto = aparenciaAutomatica(alvo?.condecoracoes ?? [])
  const previa = {
    cor: cor || auto.cor,
    efeito: efeito === 'nenhum' ? '' : efeito || auto.efeito,
    emojis: emojis.length ? emojis : auto.emojis,
    titulo: titulo.trim(),
  }
  const icones = alvo?.condecoracoes?.map((c) => c.icone) ?? []
  const todosEmojis = [...new Set([...icones, ...(lista?.emojis ?? [])])]

  function escolherJogador(nome: string) {
    setJogador(nome)
    setMensagem('')
    const v = lista?.visuais.find((x) => x.jogador === nome.toLowerCase())
    setCor(v?.cor ?? AUTO)
    setEfeito(v?.efeito ?? AUTO)
    setEmojis(v?.emojis ?? [])
    setTitulo(v?.titulo ?? '')
  }

  function alternarEmoji(e: string) {
    setEmojis((atual) => (atual.includes(e) ? atual.filter((x) => x !== e) : atual.length >= 3 ? atual : [...atual, e]))
  }

  async function enviar(acao: 'salvar' | 'limpar') {
    if (!jogador) return
    setEnviando(true)
    setMensagem('')
    try {
      if (acao === 'salvar') {
        await salvarVisual(jogador, { cor, efeito, emojis, titulo: titulo.trim() })
        setMensagem(`Visual de ${jogador} salvo.`)
      } else {
        await limparVisual(jogador)
        setCor(AUTO)
        setEfeito(AUTO)
        setEmojis([])
        setTitulo('')
        setMensagem(`${jogador} voltou ao automático.`)
      }
      await Promise.all([recarregar(), atualizar()])
    } catch (e) {
      setMensagem(mensagemDeErro(e, 'Não foi possível salvar o visual.'))
    } finally {
      setEnviando(false)
    }
  }

  const chip = (ativo: boolean) => `rounded-lg px-3 py-1.5 text-sm ${ativo ? 'bg-violet-600 font-medium text-white' : 'bg-zinc-800 text-zinc-300 hover:bg-zinc-700'}`

  return (
    <div className="grid items-start gap-4 lg:grid-cols-[1.2fr_1fr]">
      <Cartao titulo="🎨 Personalizar jogador (admin)">
        {erro && <p className="mt-2 text-sm text-red-300">{erro}</p>}
        <div className="mt-3 max-w-xs">
          <EscolherJogador jogadores={dados.jogadores} valor={jogador} aoMudar={escolherJogador} />
        </div>
        <fieldset disabled={!jogador} className="mt-4 space-y-4 disabled:opacity-50">
          <div>
            <p className="text-xs text-zinc-400">Cor do nome</p>
            <div className="mt-1.5 flex flex-wrap gap-2">
              <button onClick={() => setCor(AUTO)} title="Automático (pela condecoração mais alta)" className={`grid h-9 w-9 place-items-center rounded-lg bg-gradient-to-br from-zinc-600 to-zinc-900 text-[10px] text-zinc-300 ${cor === AUTO ? 'ring-2 ring-violet-400' : ''}`}>
                auto
              </button>
              {(lista?.cores ?? Object.keys(hexCor)).map((c) => (
                <button key={c} onClick={() => setCor(c)} title={c} aria-label={c} className={`h-9 w-9 rounded-lg border-2 ${cor === c ? 'border-white ring-2 ring-violet-400' : 'border-zinc-800'}`} style={{ background: hexCor[c] }} />
              ))}
            </div>
          </div>
          <div>
            <p className="text-xs text-zinc-400">Efeito</p>
            <div className="mt-1.5 flex flex-wrap gap-1.5">
              <button onClick={() => setEfeito(AUTO)} className={chip(efeito === AUTO)}>
                Automático
              </button>
              {(lista?.efeitos ?? Object.keys(nomeEfeito)).map((e) => (
                <button key={e} onClick={() => setEfeito(e)} className={chip(efeito === e)}>
                  {nomeEfeito[e] ?? e}
                </button>
              ))}
            </div>
          </div>
          <div>
            <p className="text-xs text-zinc-400">
              Emojis ao lado do nome (até 3) · {emojis.length ? `${emojis.length}/3 escolhidos` : 'automático: as 3 condecorações mais altas'}
              {emojis.length > 0 && (
                <button onClick={() => setEmojis([])} className="ml-2 text-violet-300 underline">
                  voltar ao automático
                </button>
              )}
            </p>
            <div className="mt-1.5 flex flex-wrap gap-1.5">
              {todosEmojis.map((e) => (
                <button key={e} onClick={() => alternarEmoji(e)} aria-pressed={emojis.includes(e)} className={`grid h-9 w-9 place-items-center rounded-lg text-lg ${emojis.includes(e) ? 'bg-violet-950 outline-2 outline-violet-400' : icones.includes(e) ? 'bg-zinc-700' : 'bg-zinc-800'}`}>
                  {e}
                </button>
              ))}
            </div>
            <p className="mt-1 text-[11px] text-zinc-500">Os mais claros são das condecorações que o jogador já tem.</p>
          </div>
          <label className="block max-w-sm text-xs text-zinc-400">
            Título (opcional, até 30 letras)
            <input value={titulo} onChange={(e) => setTitulo(e.target.value)} maxLength={30} placeholder="O Açougueiro de Muldraugh" className={campo} />
          </label>
          <div className="flex flex-wrap justify-end gap-2">
            <button onClick={() => enviar('limpar')} disabled={enviando} className="rounded-lg bg-zinc-800 px-4 py-2 text-sm text-zinc-200 hover:bg-zinc-700">
              Voltar ao automático
            </button>
            <button onClick={() => enviar('salvar')} disabled={enviando} className="rounded-lg bg-violet-600 px-4 py-2 text-sm font-medium text-white hover:bg-violet-500">
              {enviando ? 'Salvando...' : 'Salvar'}
            </button>
          </div>
        </fieldset>
        {mensagem && <p className="mt-3 text-sm text-zinc-200">{mensagem}</p>}
      </Cartao>

      <div className="space-y-4">
        <Cartao titulo="👀 Prévia">
          {!jogador ? (
            <p className="mt-2 text-sm text-zinc-400">Escolha um jogador.</p>
          ) : (
            <ul className="mt-2 divide-y divide-zinc-800 text-sm">
              <li className="flex items-center gap-3 py-2">
                <span className="w-28 shrink-0 text-xs text-zinc-500">Ranking</span>
                <NomeVisual nome={jogador} aparencia={previa} titulo />
              </li>
              <li className="flex items-center gap-3 py-2">
                <span className="w-28 shrink-0 text-xs text-zinc-500">Jogadores online</span>
                <span className="h-2 w-2 rounded-full bg-emerald-400" />
                <NomeVisual nome={jogador} aparencia={previa} />
              </li>
              <li className="flex items-center gap-3 py-2">
                <span className="w-28 shrink-0 text-xs text-zinc-500">Ficha</span>
                <NomeVisual nome={jogador} aparencia={previa} tamanho="g" titulo />
              </li>
            </ul>
          )}
        </Cartao>
        <Cartao titulo="Personalizados">
          {!lista ? (
            <Carregando aviso="" />
          ) : lista.visuais.length === 0 ? (
            <p className="mt-2 text-sm text-zinc-400">Ninguém personalizado: todos seguem as condecorações.</p>
          ) : (
            <ul className="mt-2 space-y-1.5 text-sm">
              {lista.visuais.map((v) => {
                const nome = dados.jogadores.find((j) => j.nome.toLowerCase() === v.jogador)?.nome ?? v.jogador
                return (
                  <li key={v.jogador}>
                    <button onClick={() => escolherJogador(nome)} className="text-left hover:underline">
                      <NomeJogador nome={nome} titulo />
                    </button>
                  </li>
                )
              })}
            </ul>
          )}
        </Cartao>
      </div>
    </div>
  )
}

// Temporadas (admin): encerra a atual guardando o ranking final e abre outra.
export function Temporadas() {
  const { dados, temporadas, atualizar } = useRanking()
  const temAtual = Boolean(dados?.temporada)
  const [nome, setNome] = useState('')
  const [inicio, setInicio] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [mensagem, setMensagem] = useState('')

  async function enviar(e: React.FormEvent) {
    e.preventDefault()
    if (temAtual && !window.confirm('Encerrar a temporada atual? O ranking dela fica guardado no Hall da fama e o novo começa do zero.')) return
    setEnviando(true)
    setMensagem('')
    try {
      await novaTemporada(nome.trim(), inicio)
      setNome('')
      setInicio('')
      setMensagem('Temporada aberta.')
      await atualizar()
    } catch (erro) {
      setMensagem(mensagemDeErro(erro, 'Não foi possível abrir a temporada.'))
    } finally {
      setEnviando(false)
    }
  }

  return (
    <div className="space-y-4">
      <Cartao titulo="📅 Temporadas (admin)">
        <p className="mt-1 text-sm text-zinc-300">
          Atual: <strong>{dados?.temporada ? dados.temporada.nome : 'nenhuma (o ranking usa todo o log)'}</strong>
        </p>
        <Titulo>
          <span className="mt-4 block">{temAtual ? 'Encerrar a temporada e abrir outra' : 'Abrir a primeira temporada'}</span>
        </Titulo>
        <form onSubmit={enviar} className="grid gap-3 sm:grid-cols-[1fr_auto_auto] sm:items-end">
          <label className="text-xs text-zinc-400">
            Nome
            <input value={nome} onChange={(e) => setNome(e.target.value)} maxLength={60} required placeholder="Temporada 2 · NPCs no limite" className={campo} />
          </label>
          <label className="text-xs text-zinc-400">
            Começou em (opcional)
            <input type="date" value={inicio} onChange={(e) => setInicio(e.target.value)} className={campo} />
          </label>
          <button type="submit" disabled={enviando || !nome.trim()} className="rounded-lg bg-violet-600 px-4 py-2 text-sm font-medium text-white hover:bg-violet-500 disabled:opacity-50">
            {enviando ? 'Abrindo...' : 'Abrir temporada'}
          </button>
        </form>
        <p className="mt-2 text-xs text-zinc-500">Sem data, começa agora. O ranking só conta o que aconteceu a partir do início; as condecorações da temporada encerrada ficam no Hall da fama.</p>
        {mensagem && <p className="mt-2 text-sm text-zinc-200">{mensagem}</p>}
      </Cartao>
      {temporadas.some((t) => t.fim) && (
        <Cartao titulo="Temporadas encerradas">
          <ul className="mt-3 space-y-3">
            {temporadas
              .filter((t) => t.fim)
              .map((t) => (
                <TemporadaAnterior key={t.id} temporada={t} />
              ))}
          </ul>
        </Cartao>
      )}
    </div>
  )
}
