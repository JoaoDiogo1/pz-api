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
