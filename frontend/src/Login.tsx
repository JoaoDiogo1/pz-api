import { useState } from 'react'
import type { FormEvent } from 'react'
import { ErroAPI, entrar } from './api'
import Marca from './Marca'

type Props = {
  aoEntrar: () => void
}

function Login({ aoEntrar }: Props) {
  const [username, setUsername] = useState('')
  const [senha, setSenha] = useState('')
  const [mostrarSenha, setMostrarSenha] = useState(false)
  const [erro, setErro] = useState('')
  const [enviando, setEnviando] = useState(false)

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setErro('')
    setEnviando(true)
    try {
      await entrar(username, senha)
      aoEntrar()
    } catch (e) {
      if (e instanceof ErroAPI && e.status === 401) {
        setErro('Usuário ou senha incorretos.')
      } else if (e instanceof ErroAPI && e.status === 429) {
        setErro(e.message) // a API já diz quanto tempo esperar
      } else {
        setErro('Não foi possível entrar. Tente de novo em instantes.')
      }
    } finally {
      setEnviando(false)
    }
  }

  const campo =
    'mt-1.5 w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2.5 text-sm outline-none placeholder:text-zinc-600 focus:border-violet-500 focus:ring-2 focus:ring-violet-500/30'

  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-8 px-4">
      <Marca />

      <form onSubmit={enviar} className="w-full max-w-sm space-y-4 rounded-xl border border-zinc-800 bg-zinc-900/85 p-6 shadow-xl backdrop-blur-sm">
        <div>
          <h1 className="text-lg font-semibold">Entrar</h1>
          <p className="text-sm text-zinc-400">Acesse o painel do servidor</p>
        </div>

        <label className="block text-sm">
          <span className="text-zinc-300">Usuário</span>
          <input
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            autoComplete="username"
            placeholder="seu usuário"
            required
            className={campo}
          />
        </label>

        <label className="block text-sm">
          <span className="text-zinc-300">Senha</span>
          <div className="relative">
            <input
              type={mostrarSenha ? 'text' : 'password'}
              value={senha}
              onChange={(e) => setSenha(e.target.value)}
              autoComplete="current-password"
              placeholder="••••••••"
              required
              className={campo + ' pr-10'}
            />
            <button
              type="button"
              onClick={() => setMostrarSenha(!mostrarSenha)}
              aria-label={mostrarSenha ? 'Esconder senha' : 'Mostrar senha'}
              className="absolute inset-y-0 right-0 mt-1.5 flex items-center px-3 text-zinc-500 hover:text-zinc-300"
            >
              <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" />
                <circle cx="12" cy="12" r="3" />
                {mostrarSenha && <path d="M3 3l18 18" />}
              </svg>
            </button>
          </div>
        </label>

        {erro && (
          <p role="alert" className="rounded-lg border border-red-900 bg-red-950/60 px-3 py-2 text-sm text-red-300">
            {erro}
          </p>
        )}

        <button
          type="submit"
          disabled={enviando}
          className="w-full rounded-lg bg-violet-600 py-2.5 text-sm font-medium text-white hover:bg-violet-500 disabled:opacity-50"
        >
          {enviando ? 'Entrando...' : 'Entrar'}
        </button>

        <p className="text-center text-xs text-zinc-500">Contas são criadas pelo administrador.</p>
      </form>
    </div>
  )
}

export default Login
