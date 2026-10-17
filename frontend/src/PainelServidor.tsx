import { useCallback, useEffect, useState } from 'react'
import {
  ErroAPI,
  JOB_CONCLUIDO,
  buscarJob,
  buscarStatus,
  desligarServidor,
  jobTerminou,
  ligarServidor,
} from './api'
import type { EstadoServidor, Job } from './api'

const INTERVALO_STATUS = 5000
const INTERVALO_JOB = 2000

// Como cada estado aparece no cartão.
const aparencia: Record<EstadoServidor, { texto: string; cor: string; pulsando: boolean }> = {
  desligado: { texto: 'Desligado', cor: 'bg-zinc-500', pulsando: false },
  ligando: { texto: 'Ligando a máquina', cor: 'bg-amber-400', pulsando: true },
  carregando: { texto: 'Carregando o mundo', cor: 'bg-amber-400', pulsando: true },
  pronto: { texto: 'Pronto para jogar', cor: 'bg-emerald-400', pulsando: false },
  desligando: { texto: 'Desligando', cor: 'bg-amber-400', pulsando: true },
  desconhecido: { texto: 'Estado desconhecido', cor: 'bg-red-500', pulsando: false },
}

type Props = {
  admin: boolean
}

function PainelServidor({ admin }: Props) {
  const [estado, setEstado] = useState<EstadoServidor | null>(null)
  const [erroStatus, setErroStatus] = useState('')
  const [job, setJob] = useState<Job | null>(null)
  const [erroAcao, setErroAcao] = useState('')
  const [confirmandoDesligar, setConfirmandoDesligar] = useState(false)

  const atualizarStatus = useCallback(async () => {
    try {
      setEstado(await buscarStatus())
      setErroStatus('')
    } catch {
      setErroStatus('Não foi possível consultar o servidor.')
    }
  }, [])

  // Status: na hora e depois a cada INTERVALO_STATUS.
  useEffect(() => {
    atualizarStatus()
    const id = setInterval(atualizarStatus, INTERVALO_STATUS)
    return () => clearInterval(id)
  }, [atualizarStatus])

  // Job em andamento: acompanha até terminar.
  const jobAtivo = job !== null && !jobTerminou(job)
  const idJob = job?.id
  useEffect(() => {
    if (!jobAtivo || !idJob) return
    const id = setInterval(async () => {
      try {
        const atual = await buscarJob(idJob)
        setJob(atual)
        if (jobTerminou(atual)) atualizarStatus()
      } catch {
        // falha passageira: tenta de novo no próximo intervalo
      }
    }, INTERVALO_JOB)
    return () => clearInterval(id)
  }, [jobAtivo, idJob, atualizarStatus])

  async function iniciar(acao: () => Promise<Job>) {
    setErroAcao('')
    setConfirmandoDesligar(false)
    try {
      setJob(await acao())
    } catch (e) {
      if (e instanceof ErroAPI && e.status === 403) {
        setErroAcao('Só o administrador pode ligar ou desligar o servidor.')
      } else {
        setErroAcao('Não foi possível enviar o pedido. Tente de novo.')
      }
    }
  }

  // Enquanto um job anda, o cartão segue o job (o status da máquina demora a mudar).
  let exibido: EstadoServidor | null = estado
  if (jobAtivo && job?.tipo === 'desligar') exibido = 'desligando'
  if (jobAtivo && job?.tipo === 'ligar' && estado === 'desligado') exibido = 'ligando'
  const visual = exibido ? aparencia[exibido] : null
  const podeLigar = estado === 'desligado' && !jobAtivo
  const podeDesligar = (estado === 'pronto' || estado === 'carregando') && !jobAtivo

  return (
    <section className="space-y-4">
      <div className="rounded-xl border border-zinc-800 bg-zinc-900/85 p-5 backdrop-blur-sm">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <p className="text-sm text-zinc-400">Servidor do jogo</p>
            <div className="mt-1 flex items-center gap-2.5" aria-live="polite">
              {visual ? (
                <>
                  <span className="relative flex h-3 w-3">
                    {visual.pulsando && (
                      <span className={`absolute inline-flex h-full w-full animate-ping rounded-full opacity-60 ${visual.cor}`} />
                    )}
                    <span className={`relative inline-flex h-3 w-3 rounded-full ${visual.cor}`} />
                  </span>
                  <span className="text-lg font-semibold" data-estado={exibido}>
                    {visual.texto}
                  </span>
                </>
              ) : (
                <span className="text-zinc-400">Consultando...</span>
              )}
            </div>
          </div>

          {admin && (
            <div className="flex gap-2">
              <button
                onClick={() => iniciar(ligarServidor)}
                disabled={!podeLigar}
                className="rounded-lg bg-violet-600 px-4 py-2 text-sm font-medium text-white hover:bg-violet-500 disabled:cursor-not-allowed disabled:opacity-40"
              >
                Ligar
              </button>
              <button
                onClick={() => setConfirmandoDesligar(true)}
                disabled={!podeDesligar}
                className="rounded-lg border border-zinc-700 px-4 py-2 text-sm font-medium hover:bg-zinc-800 disabled:cursor-not-allowed disabled:opacity-40"
              >
                Desligar
              </button>
            </div>
          )}
        </div>

        {erroStatus && <p className="mt-3 text-sm text-red-300">{erroStatus}</p>}
        {!admin && <p className="mt-3 text-xs text-zinc-500">Só o administrador liga e desliga o servidor.</p>}
      </div>

      {confirmandoDesligar && (
        <div role="alertdialog" aria-label="Confirmar desligamento" className="rounded-xl border border-amber-900 bg-amber-950/40 p-4">
          <p className="text-sm text-amber-200">
            Desligar o servidor? Quem estiver jogando será desconectado. O backup do mundo é feito antes de a máquina
            desligar.
          </p>
          <div className="mt-3 flex gap-2">
            <button
              onClick={() => iniciar(desligarServidor)}
              className="rounded-lg bg-amber-600 px-4 py-2 text-sm font-medium text-white hover:bg-amber-500"
            >
              Sim, desligar
            </button>
            <button
              onClick={() => setConfirmandoDesligar(false)}
              className="rounded-lg border border-zinc-700 px-4 py-2 text-sm hover:bg-zinc-800"
            >
              Cancelar
            </button>
          </div>
        </div>
      )}

      {erroAcao && (
        <p role="alert" className="rounded-lg border border-red-900 bg-red-950/60 px-3 py-2 text-sm text-red-300">
          {erroAcao}
        </p>
      )}

      {job && <CartaoJob job={job} aoFechar={() => setJob(null)} />}
    </section>
  )
}

function CartaoJob({ job, aoFechar }: { job: Job; aoFechar: () => void }) {
  const terminou = jobTerminou(job)
  const deuCerto = job.estado === JOB_CONCLUIDO
  const titulo = job.tipo === 'ligar' ? 'Ligando o servidor' : 'Desligando o servidor'

  let borda = 'border-zinc-800'
  if (terminou) borda = deuCerto ? 'border-emerald-900' : 'border-red-900'

  return (
    <div className={`rounded-xl border bg-zinc-900/85 p-4 backdrop-blur-sm ${borda}`} data-job-estado={job.estado}>
      <div className="flex items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          {!terminou && (
            <span className="h-4 w-4 animate-spin rounded-full border-2 border-violet-400 border-t-transparent" aria-hidden="true" />
          )}
          {terminou && <span aria-hidden="true">{deuCerto ? '✓' : '✕'}</span>}
          <div>
            <p className="text-sm font-medium">{titulo}</p>
            <p className={`text-sm ${terminou && !deuCerto ? 'text-red-300' : 'text-zinc-400'}`}>
              {job.mensagem || 'na fila...'}
            </p>
          </div>
        </div>
        {terminou && (
          <button onClick={aoFechar} className="rounded-lg border border-zinc-700 px-3 py-1 text-xs hover:bg-zinc-800">
            Fechar
          </button>
        )}
      </div>
    </div>
  )
}

export default PainelServidor
