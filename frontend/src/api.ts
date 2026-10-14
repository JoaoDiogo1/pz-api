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
