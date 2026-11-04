// Funções que conversam com a API Go. O navegador manda o cookie de sessão
// sozinho, porque o painel e a API estão no mesmo endereço.

export type Usuario = {
  username: string
  admin: boolean
}

// ErroAPI guarda o código HTTP, para a tela decidir o que mostrar.
export class ErroAPI extends Error {
  status: number

  constructor(status: number, mensagem: string) {
    super(mensagem)
    this.name = 'ErroAPI'
    this.status = status
  }
}

async function pedir(caminho: string, opcoes: RequestInit = {}): Promise<Response> {
  const resposta = await fetch(caminho, { credentials: 'same-origin', ...opcoes })
  if (!resposta.ok) {
    const texto = (await resposta.text()).trim()
    throw new ErroAPI(resposta.status, texto || resposta.statusText)
  }
  return resposta
}

// quemSouEu devolve o usuário logado, ou null se não houver sessão.
export async function quemSouEu(): Promise<Usuario | null> {
  try {
    const resposta = await pedir('/me')
    return (await resposta.json()) as Usuario
  } catch (erro) {
    if (erro instanceof ErroAPI && erro.status === 401) {
      return null
    }
    throw erro
  }
}

export async function entrar(username: string, senha: string): Promise<void> {
  await pedir('/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, senha }),
  })
}

export async function sair(): Promise<void> {
  await pedir('/logout', { method: 'POST' })
}

// Estados que o GET /status pode devolver (iguais às constantes Estado do Go).
export type EstadoServidor = 'desligado' | 'ligando' | 'carregando' | 'pronto' | 'desligando' | 'desconhecido'

export type Job = {
  id: string
  tipo: string
  estado: string
  mensagem: string
  criado_em: string
  atualizado_em: string
}

// Estados finais de um job (constantes EstadoConcluido e EstadoFalhou do Go).
export const JOB_CONCLUIDO = 'concluido'
export const JOB_FALHOU = 'falhou'

export function jobTerminou(job: Job): boolean {
  return job.estado === JOB_CONCLUIDO || job.estado === JOB_FALHOU
}

export async function buscarStatus(): Promise<EstadoServidor> {
  const resposta = await pedir('/status')
  const corpo = (await resposta.json()) as { estado: EstadoServidor }
  return corpo.estado
}

export async function ligarServidor(): Promise<Job> {
  const resposta = await pedir('/servidor/ligar', { method: 'POST' })
  return (await resposta.json()) as Job
}

export async function desligarServidor(): Promise<Job> {
  const resposta = await pedir('/servidor/desligar', { method: 'POST' })
  return (await resposta.json()) as Job
}

export async function buscarJob(id: string): Promise<Job> {
  const resposta = await pedir('/jobs/' + encodeURIComponent(id))
  return (await resposta.json()) as Job
}

// Foto de quem está online (GET /jogadores). disponivel = false quando o jogo
// não respondeu na última consulta (servidor desligado ou carregando).
export type FotoJogadores = {
  jogadores: string[] | null
  atualizado_em: string
  disponivel: boolean
}

export async function buscarJogadores(): Promise<FotoJogadores> {
  const resposta = await pedir('/jogadores')
  return (await resposta.json()) as FotoJogadores
}

// Resumo de um jogador e relatório completo (GET /estatisticas).
export type ResumoJogador = {
  jogador: string
  sessoes: number
  minutos_jogados: number
  ultima_entrada: string
  online: boolean
}

export type RelatorioEstatisticas = {
  jogadores: ResumoJogador[] | null
  total_sessoes: number
  pico_simultaneo: number
  calculado_ate: string
  eventos_lidos: number
  linhas_descartadas: number
  atualizado: boolean
}

export async function buscarEstatisticas(): Promise<RelatorioEstatisticas> {
  const resposta = await pedir('/estatisticas')
  return (await resposta.json()) as RelatorioEstatisticas
}

// O que um amigo precisa saber antes de entrar (GET /mundo).
export type ItemWorkshop = {
  id: string
  nome?: string
  link: string
  mods: string[]
}

export type RegraMundo = {
  grupo: string
  rotulo: string
  texto: string
  descricao?: string
}

export type OpcaoMundo = {
  chave: string
  valor: string
  texto: string
  descricao?: string
}

export type InfoMundo = {
  versao?: string
  mapa: string[]
  workshop: ItemWorkshop[]
  mods_soltos: string[]
  regras: RegraMundo[]
  todas: OpcaoMundo[]
}

export async function buscarMundo(): Promise<InfoMundo> {
  const resposta = await pedir('/mundo')
  return (await resposta.json()) as InfoMundo
}

// Ranking da temporada (GET /ranking), tirado do PerkLog do jogo.
export type Requisito = {
  texto: string
  feito: boolean
  atual: number
  precisa: number
}

export type Patente = {
  nivel: number
  nome: string
  icone: string
  requisitos?: Requisito[]
}

export type Conquista = {
  id: string
  nome: string
  icone: string
  descricao: string
  obtida: boolean
  pontos?: number // só as especiais dão pontos
  raridade?: number // % dos jogadores que têm
  admin?: boolean // dada pelo admin
  vezes?: number // especial dada mais de uma vez
}

// Medalha em níveis: 1 bronze, 2 prata, 3 ouro, 4 diamante (0 = nenhuma).
export type Trilha = {
  id: string
  nome: string
  icone: string
  descricao: string
  unidade: string
  valor: number
  metas: number[]
  nivel: number
  nome_nivel?: string
  raridade: number
  admin?: boolean
}

// Raridade das condecorações dadas pelo admin.
export type RaridadeCondecoracao = 'comum' | 'rara' | 'epica' | 'lendaria' | 'zoeira' | 'sombria' | 'sombria-rara' | 'sombria-epica' | 'lendaria-sombria' | 'sombria-zoeira'

// Condecoração heroica ou sombria na vitrine do jogador.
export type Condecoracao = {
  id: number
  medalha: string
  nome: string
  icone: string
  raridade: RaridadeCondecoracao
  lado: 'heroico' | 'sombrio'
  pontos: number
  motivo?: string
  por: string
  quando: string
  descricao: string
}

// Como o nome aparece no painel (automático ou personalizado pelo admin).
export type Aparencia = {
  cor?: string
  efeito?: string
  emojis: string[]
  titulo?: string
  raridade?: RaridadeCondecoracao
  personalizada?: boolean
}

export type Caminho = {
  heroico: number
  sombrio: number
  posicao: number // 0 = todo herói, 100 = todo sombrio
  titulo?: string
}

export type GrupoCatalogo = 'conquista' | 'trilha' | 'especial' | 'heroico' | 'sombrio'

// Uma medalha do catálogo (o admin pode dar qualquer uma).
export type ItemCatalogo = {
  id: string
  grupo: GrupoCatalogo
  nome: string
  icone: string
  descricao: string
  raridade?: RaridadeCondecoracao
  lado?: 'heroico' | 'sombrio'
  pontos: number
  niveis?: boolean
  motivo?: boolean
  automatica?: string // regra com que o jogo dá sozinha (mod PZ API Ponte)
}

// Abates da temporada, contados pelo servidor (mod PZ API Ponte).
export type Abates = {
  zumbis: number
  corredores: number
  npcs: number
  jogadores: number
  corpo_a_corpo: number
  fogo: number
  atropelados: number
}

export type Vida = {
  numero: number
  inicio: string
  fim?: string
  horas: number
  cidade_inicio?: string
  cidade_morte?: string
  viva: boolean
}

export type Desafio = {
  icone: string
  titulo: string
  descricao: string
  meta: number
  unidade: string
  inicio: string
  fim: string
  pontos: number
}

export type Recorde = {
  icone: string
  titulo: string
  jogadores: string[]
  valor: string
}

export type Acontecimento = {
  quando: string
  icone: string
  texto: string
  jogador?: string
}

export type Podio = {
  temporada: string
  fim: string
  jogadores: string[]
  lendarios?: { jogador: string; nome: string; icone: string; motivo?: string }[]
}

export type JogadorRanking = {
  nome: string
  horas_vivo: number
  maior_vida: number
  vivo: boolean
  mortes: number
  soma_niveis: number
  ultima_vez: string
  pontos: number
  conta: { rotulo: string; pontos: number }[]
  titulos: string[]
  patente: Patente
  proxima?: Patente
  conquistas: Conquista[]
  total_conquistas: number
  niveis_semana: number
  // Campos novos: podem faltar nas fotos de temporadas antigas.
  trilhas?: Trilha[]
  especiais?: Conquista[]
  condecoracoes?: Condecoracao[]
  aparencia?: Aparencia
  caminho?: Caminho
  abates?: Abates
  cidades?: string[]
  horas_online?: number
  maior_sessao_min?: number
  dias_seguidos?: number
  vidas?: Vida[]
  desafio?: { atual: number; meta: number; feito: boolean }
  desafios_cumpridos?: number
}

export type Especialista = {
  habilidade: string
  rotulo: string
  nivel: number
  jogadores: string[]
}

export type Morte = {
  jogador: string
  quando: string
  horas: number
  cidade?: string
}

export type Ranking = {
  desde?: string
  jogadores: JogadorRanking[]
  especialistas: Especialista[]
  mortes: Morte[]
  dias_sem_mortes: number
  destaque_semana?: { jogadores: string[]; niveis: number }
  patentes: Patente[]
  regras: string[]
  desafio?: Desafio
  recordes?: Recorde[]
  linha_do_tempo?: Acontecimento[]
  hall_da_fama?: Podio[]
  destaques?: Acontecimento[]
  catalogo?: ItemCatalogo[]
  tem_presenca?: boolean
  tem_mod?: boolean
  calculado_em: string
}

export type Temporada = {
  id: number
  nome: string
  inicio: string
  fim?: string
  foto?: Ranking
}

export type RespostaRanking = Ranking & { temporada: Temporada | null; eu?: string }

export async function buscarRanking(): Promise<RespostaRanking> {
  const resposta = await pedir('/ranking')
  return (await resposta.json()) as RespostaRanking
}

export async function listarTemporadas(): Promise<Temporada[]> {
  const resposta = await pedir('/temporadas')
  return (await resposta.json()) as Temporada[]
}

// Só admin: encerra a temporada atual (guardando o ranking final) e abre outra.
export async function novaTemporada(nome: string, inicio: string): Promise<void> {
  await pedir('/servidor/temporada', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ nome, inicio }),
  })
}

function postarJSON(caminho: string, corpo: unknown) {
  return pedir(caminho, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(corpo),
  })
}

// Só admin: dá qualquer medalha do catálogo (nível só para trilhas).
export async function condecorar(jogador: string, medalha: string, nivel: number, motivo: string): Promise<void> {
  await postarJSON('/servidor/condecorar', { jogador, medalha, nivel, motivo })
}

// Só admin: tira uma medalha dada por engano.
export async function retirarCondecoracao(id: number): Promise<void> {
  await postarJSON('/servidor/condecorar/retirar', { id })
}

export type Visual = { cor?: string; efeito?: string; emojis?: string[]; titulo?: string }

// Só admin: personaliza o nome (campo vazio = automático).
export async function salvarVisual(jogador: string, visual: Visual): Promise<void> {
  await postarJSON('/servidor/visual', { jogador, ...visual })
}

// Só admin: volta o nome ao automático.
export async function limparVisual(jogador: string): Promise<void> {
  await postarJSON('/servidor/visual/limpar', { jogador })
}

// Tag que aparece em cima do personagem no jogo (mod PZ API Ponte).
export type OpcaoTag = { id: string; texto: string; cor: string; grupo: string; pixel?: string }
export type RespostaTags = {
  jogador: string
  escolha: string // "auto", "nenhuma" ou o id de uma opção
  mostrando?: OpcaoTag
  opcoes: OpcaoTag[]
}

// O próprio jogador (ou o admin, para qualquer um) vê as tags que pode usar.
export async function buscarTags(jogador: string): Promise<RespostaTags> {
  const resposta = await pedir(`/tags?jogador=${encodeURIComponent(jogador)}`)
  return (await resposta.json()) as RespostaTags
}

export async function escolherTag(jogador: string, tag: string): Promise<void> {
  await postarJSON('/servidor/tag', { jogador, tag })
}

export type Concedida = {
  id: number
  jogador: string
  medalha: string
  nivel?: number
  motivo?: string
  por: string
  quando: string
  nome: string
  icone: string
  grupo: GrupoCatalogo
  raridade?: RaridadeCondecoracao
}

export type ListaCondecoracoes = {
  concedidas: Concedida[]
  visuais: (Visual & { jogador: string; por: string; quando: string })[]
  cores: string[]
  efeitos: string[]
  emojis: string[]
}

// Só admin: medalhas dadas nesta temporada e nomes personalizados.
export async function listarCondecoracoes(): Promise<ListaCondecoracoes> {
  const resposta = await pedir('/admin/condecoracoes')
  return (await resposta.json()) as ListaCondecoracoes
}

// Ficha do personagem do próprio usuário (GET /personagem, mod PZ API Ponte).
export type ParteDoCorpo = {
  parte: string
  saude: number
  arranhao: boolean
  corte: boolean
  mordida: boolean
  sangrando: boolean
  ferida_funda: boolean
  fratura: boolean
  tala: boolean
  curativo: boolean
  curativo_sujo: boolean
  pontos: boolean
  queimadura: boolean
  bala: boolean
  vidro: boolean
  infeccao: boolean
  protecao_mordida: number
  protecao_arranhao: number
}

export type HabilidadeFicha = { id: string; nome: string; grupo: string; nivel: number; xp: number; xp_proximo: number }

export type FichaPersonagem = {
  versao?: string
  nome: string
  profissao: string
  tracos: string[] | Record<string, never>
  horas_vivo: number
  zumbis: number
  saude: number
  infectado: boolean
  peso: number
  carga: number
  carga_max: number
  arma: string
  stats: Record<string, number>
  corpo: ParteDoCorpo[]
  roupas: { local: string; nome: string }[]
  habilidades: HabilidadeFicha[]
  faccao?: string
  na_base?: boolean
  veiculo?: boolean
}

export type RespostaPersonagem = { ficha: FichaPersonagem | null; recebida_em?: string }

export async function buscarPersonagem(): Promise<RespostaPersonagem> {
  const resposta = await pedir('/personagem')
  return (await resposta.json()) as RespostaPersonagem
}

// ---- Painel do admin (rotas /admin/*) ----

// Saúde da máquina (GET /maquina), para qualquer usuário logado. Tamanhos em bytes.
export type Saude = {
  cpu_percent: number
  nucleos: number
  mem_total: number
  mem_usada: number
  swap_total: number
  swap_usada: number
  disco_total: number
  disco_usado: number
  ligada_ha_segundos: number
  jogo: { pid: number; mem_usada: number; heap_max: number } | null
}

export async function buscarSaude(): Promise<Saude> {
  const resposta = await pedir('/maquina')
  return (await resposta.json()) as Saude
}

// Um botão do diagnóstico: o painel só conhece o id, nunca o comando.
export type ComandoDiagnostico = {
  id: string
  nome: string
  descricao: string
  exibido: string
}

export type ResultadoDiagnostico = ComandoDiagnostico & {
  saida: string
  erro?: string
  executado_em: string
}

export async function listarDiagnosticos(): Promise<ComandoDiagnostico[]> {
  const resposta = await pedir('/admin/diagnostico')
  return (await resposta.json()) as ComandoDiagnostico[]
}

export async function rodarDiagnostico(id: string): Promise<ResultadoDiagnostico> {
  const resposta = await pedir('/admin/diagnostico/' + encodeURIComponent(id))
  return (await resposta.json()) as ResultadoDiagnostico
}

// Trecho novo do log do console do jogo (GET /admin/log-jogo?desde=N).
export type TrechoLog = {
  linhas: string[]
  proximo: number
  reiniciado: boolean
}

export async function buscarLogJogo(desde: number): Promise<TrechoLog> {
  const resposta = await pedir('/admin/log-jogo?desde=' + desde)
  return (await resposta.json()) as TrechoLog
}

// Histórico (GET /admin/eventos), do mais recente ao mais antigo.
export type Evento = {
  id: number
  quando: string
  quem: string
  tipo: 'ligar' | 'desligar' | 'pronto' | 'backup' | 'falha' | 'temporada' | 'honra' | 'condecoracao' | 'visual' | 'api'
  detalhe: string
}

export async function buscarEventos(limite = 30): Promise<Evento[]> {
  const resposta = await pedir('/admin/eventos?limite=' + limite)
  return (await resposta.json()) as Evento[]
}

// Gasto do mês na AWS (GET /admin/gasto), consultado no máximo 1x por dia.
export type Gasto = {
  mes: string
  valor: number
  previsao: number | null
  moeda: string
  limite: number
  consultado_em: string
  aviso?: string
}

export async function buscarGasto(): Promise<Gasto> {
  const resposta = await pedir('/admin/gasto')
  return (await resposta.json()) as Gasto
}
