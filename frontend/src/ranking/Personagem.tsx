import { useEffect, useState } from 'react'
import { ErroAPI, buscarPersonagem } from '../api'
import type { FichaPersonagem, ParteDoCorpo, RespostaPersonagem } from '../api'
import { dataHora, motivoIndisponivel } from '../formatar'
import { Abas, Numero, Titulo } from './pecas'

// Nomes das profissões e das partes do corpo (o jogo manda os ids em inglês).
const PROFISSOES: Record<string, string> = {
  unemployed: 'Desempregado',
  policeofficer: 'Policial',
  fireofficer: 'Bombeiro',
  parkranger: 'Guarda-florestal',
  constructionworker: 'Pedreiro',
  securityguard: 'Segurança',
  carpenter: 'Carpinteiro',
  burglar: 'Ladrão',
  chef: 'Chef',
  repairman: 'Faz-tudo',
  farmer: 'Agricultor',
  fisherman: 'Pescador',
  doctor: 'Médico',
  nurse: 'Enfermeiro',
  lumberjack: 'Lenhador',
  fitnessinstructor: 'Instrutor de academia',
  burgerflipper: 'Chapeiro',
  electrician: 'Eletricista',
  engineer: 'Engenheiro',
  metalworker: 'Metalúrgico',
  mechanics: 'Mecânico',
  veteran: 'Veterano',
}

const PARTES: Record<string, string> = {
  Head: 'Cabeça',
  Neck: 'Pescoço',
  Torso_Upper: 'Peito',
  Torso_Lower: 'Barriga',
  Groin: 'Virilha',
  UpperArm_L: 'Braço esq.',
  UpperArm_R: 'Braço dir.',
  ForeArm_L: 'Antebraço esq.',
  ForeArm_R: 'Antebraço dir.',
  Hand_L: 'Mão esq.',
  Hand_R: 'Mão dir.',
  UpperLeg_L: 'Coxa esq.',
  UpperLeg_R: 'Coxa dir.',
  LowerLeg_L: 'Canela esq.',
  LowerLeg_R: 'Canela dir.',
  Foot_L: 'Pé esq.',
  Foot_R: 'Pé dir.',
}

// O boneco: o lado direito do personagem fica à esquerda da tela (de frente).
const BONECO: (string | null)[][] = [
  [null, 'Head', null],
  [null, 'Neck', null],
  ['UpperArm_R', 'Torso_Upper', 'UpperArm_L'],
  ['ForeArm_R', 'Torso_Lower', 'ForeArm_L'],
  ['Hand_R', 'Groin', 'Hand_L'],
  ['UpperLeg_R', null, 'UpperLeg_L'],
  ['LowerLeg_R', null, 'LowerLeg_L'],
  ['Foot_R', null, 'Foot_L'],
]

const ESTADOS: { chave: string; nome: string; ruim: 'alto' | 'baixo' }[] = [
  { chave: 'hunger', nome: 'Fome', ruim: 'alto' },
  { chave: 'thirst', nome: 'Sede', ruim: 'alto' },
  { chave: 'fatigue', nome: 'Cansaço', ruim: 'alto' },
  { chave: 'endurance', nome: 'Fôlego', ruim: 'baixo' },
  { chave: 'panic', nome: 'Pânico', ruim: 'alto' },
  { chave: 'stress', nome: 'Estresse', ruim: 'alto' },
  { chave: 'pain', nome: 'Dor', ruim: 'alto' },
  { chave: 'sickness', nome: 'Enjoo', ruim: 'alto' },
  { chave: 'boredom', nome: 'Tédio', ruim: 'alto' },
  { chave: 'unhappiness', nome: 'Tristeza', ruim: 'alto' },
  { chave: 'wetness', nome: 'Molhado', ruim: 'alto' },
  { chave: 'intoxication', nome: 'Embriaguez', ruim: 'alto' },
]

function semPrefixo(id: string): string {
  return id.includes(':') ? id.slice(id.indexOf(':') + 1) : id
}

function nomeProfissao(id: string): string {
  const s = semPrefixo(id)
  return PROFISSOES[s] ?? (s ? s.charAt(0).toUpperCase() + s.slice(1) : '—')
}

// fracao: os valores vêm de 0 a 1 ou de 0 a 100, conforme a estatística.
function fracao(v: number): number {
  return Math.max(0, Math.min(1, v > 1 ? v / 100 : v))
}

type Aba = 'estado' | 'saude' | 'habilidades' | 'equipamento'

// Personagem: a janela do "I" do jogo, no painel. Só o próprio jogador vê.
function Personagem() {
  const [resposta, setResposta] = useState<RespostaPersonagem | null>(null)
  const [aviso, setAviso] = useState('')
  const [aba, setAba] = useState<Aba>('estado')

  useEffect(() => {
    let vivo = true
    async function buscar() {
      try {
        const r = await buscarPersonagem()
        if (vivo) {
          setResposta(r)
          setAviso('')
        }
      } catch (e) {
        if (vivo) setAviso(e instanceof ErroAPI ? motivoIndisponivel(e.message) : 'Não foi possível ler a ficha do personagem.')
      }
    }
    buscar()
    const id = setInterval(buscar, 60000)
    return () => {
      vivo = false
      clearInterval(id)
    }
  }, [])

  if (aviso) return <p className="text-sm text-zinc-400">{aviso}</p>
  if (!resposta) return <p className="text-sm text-zinc-400">Consultando...</p>
  const f = resposta.ficha
  if (!f) {
    return <p className="text-sm text-zinc-400">O personagem ainda não mandou a ficha. Ela chega 1 minuto depois de você entrar no servidor com o mod PZ API Ponte.</p>
  }
  const tracos = Array.isArray(f.tracos) ? f.tracos : []
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <p className="text-sm text-zinc-300">
          <strong className="text-zinc-100">{f.nome}</strong> · {nomeProfissao(f.profissao)}
          {f.faccao ? ` · facção ${f.faccao}` : ''}
        </p>
        <p className="text-xs text-zinc-500">🔒 Só você vê esta aba{resposta.recebida_em && ` · foto de ${dataHora(resposta.recebida_em)}`}</p>
      </div>
      {f.infectado && <p className="rounded-lg border border-red-700 bg-red-950/60 px-3 py-2 text-sm text-red-200">🧟 Infectado. Procure uma cura (ou uma serra).</p>}
      <Abas
        atual={aba}
        aoEscolher={setAba}
        abas={[
          { id: 'estado', nome: 'Estado' },
          { id: 'saude', nome: 'Saúde' },
          { id: 'habilidades', nome: 'Habilidades' },
          { id: 'equipamento', nome: 'Equipamento' },
        ]}
      />
      {aba === 'estado' && <Estado ficha={f} tracos={tracos} />}
      {aba === 'saude' && <Saude ficha={f} />}
      {aba === 'habilidades' && <Habilidades ficha={f} />}
      {aba === 'equipamento' && <Equipamento ficha={f} />}
    </div>
  )
}

function Estado({ ficha: f, tracos }: { ficha: FichaPersonagem; tracos: string[] }) {
  const temperatura = f.stats.temperature
  return (
    <div className="space-y-4">
      <dl className="grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
        <Numero rotulo="Saúde" valor={`${Math.round(f.saude)}%`} />
        <Numero rotulo="Vida atual" valor={`${f.horas_vivo.toLocaleString('pt-BR')}h`} />
        <Numero rotulo="Peso do corpo" valor={`${f.peso.toLocaleString('pt-BR')} kg`} />
        <Numero rotulo="Carga" valor={`${f.carga.toLocaleString('pt-BR')} / ${f.carga_max.toLocaleString('pt-BR')}`} />
        {temperatura !== undefined && <Numero rotulo="Temperatura" valor={`${temperatura.toLocaleString('pt-BR')} °C`} />}
        <Numero rotulo="Onde está" valor={f.veiculo ? 'num carro' : f.na_base ? 'na base' : 'na rua'} />
      </dl>
      <div>
        <Titulo>Como está se sentindo</Titulo>
        <ul className="grid gap-x-4 gap-y-2 sm:grid-cols-2">
          {ESTADOS.filter((e) => f.stats[e.chave] !== undefined).map((e) => {
            const v = fracao(f.stats[e.chave])
            const ruim = e.ruim === 'alto' ? v : 1 - v
            const cor = ruim > 0.66 ? 'bg-red-500' : ruim > 0.33 ? 'bg-amber-400' : 'bg-emerald-400'
            return (
              <li key={e.chave} className="text-sm">
                <div className="flex justify-between text-xs text-zinc-400">
                  <span>{e.nome}</span>
                  <span className="tabular-nums">{Math.round(v * 100)}%</span>
                </div>
                <div className="mt-1 h-1.5 overflow-hidden rounded-full bg-zinc-800">
                  <div className={`h-full rounded-full ${cor}`} style={{ width: `${Math.round(v * 100)}%` }} />
                </div>
              </li>
            )
          })}
        </ul>
      </div>
      <div>
        <Titulo>Traços</Titulo>
        {tracos.length === 0 ? (
          <p className="text-sm text-zinc-500">Nenhum traço.</p>
        ) : (
          <ul className="flex flex-wrap gap-1.5">
            {tracos.map((t) => (
              <li key={t} className="rounded-full bg-zinc-800 px-2.5 py-1 text-xs text-zinc-200">
                {semPrefixo(t)}
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}

function problemas(p: ParteDoCorpo): string[] {
  const l: string[] = []
  if (p.mordida) l.push('🦷 mordida')
  if (p.sangrando) l.push('🩸 sangrando')
  if (p.ferida_funda) l.push('ferida funda')
  if (p.corte) l.push('corte')
  if (p.arranhao) l.push('arranhão')
  if (p.fratura) l.push('🦴 fratura')
  if (p.queimadura) l.push('🔥 queimadura')
  if (p.bala) l.push('bala alojada')
  if (p.vidro) l.push('vidro')
  if (p.infeccao) l.push('☣️ infecção')
  return l
}

function corDaParte(p: ParteDoCorpo): string {
  if (p.mordida || p.infeccao) return 'border-red-600 bg-red-950/80 text-red-100'
  if (p.sangrando || p.ferida_funda || p.fratura) return 'border-orange-600 bg-orange-950/70 text-orange-100'
  if (p.arranhao || p.corte || p.queimadura || p.bala || p.vidro) return 'border-amber-600 bg-amber-950/60 text-amber-100'
  if (p.curativo) return 'border-sky-700 bg-sky-950/60 text-sky-100'
  return 'border-emerald-800 bg-emerald-950/40 text-emerald-200'
}

function Saude({ ficha: f }: { ficha: FichaPersonagem }) {
  const porNome = new Map(f.corpo.map((p) => [p.parte, p]))
  const feridas = f.corpo.filter((p) => problemas(p).length > 0 || p.curativo)
  return (
    <div className="grid gap-4 md:grid-cols-[18rem_1fr]">
      <div className="grid grid-cols-3 gap-1" aria-label="Boneco com as partes do corpo">
        {BONECO.flat().map((id, i) => {
          const p = id ? porNome.get(id) : undefined
          if (!id || !p) return <span key={i} />
          return (
            <span
              key={id}
              title={`${PARTES[id] ?? id}: ${problemas(p).join(', ') || 'ok'}${p.curativo ? ' · com curativo' : ''}`}
              className={`flex h-9 items-center justify-center rounded-md border text-[10px] leading-tight ${corDaParte(p)}`}
            >
              {PARTES[id] ?? id}
              {p.curativo && ' 🩹'}
            </span>
          )
        })}
      </div>
      <div className="space-y-3">
        <p className="text-sm text-zinc-300">
          Saúde geral <strong>{Math.round(f.saude)}%</strong>
          {f.infectado ? <span className="text-red-300"> · infectado</span> : ''}
        </p>
        {feridas.length === 0 ? (
          <p className="text-sm text-emerald-300">Nenhum ferimento. 💪</p>
        ) : (
          <ul className="space-y-1 text-sm">
            {feridas.map((p) => (
              <li key={p.parte} className="rounded-lg bg-zinc-800/60 px-3 py-1.5">
                <strong>{PARTES[p.parte] ?? p.parte}</strong>: {problemas(p).join(', ') || 'só o curativo'}
                {p.curativo && <span className="text-sky-300"> · 🩹 {p.curativo_sujo ? 'curativo sujo, troque' : 'com curativo'}</span>}
                {p.tala && <span className="text-zinc-400"> · tala</span>}
                {p.pontos && <span className="text-zinc-400"> · pontos</span>}
              </li>
            ))}
          </ul>
        )}
        <div>
          <Titulo>Proteção das roupas</Titulo>
          <ul className="grid grid-cols-2 gap-1 text-xs sm:grid-cols-3">
            {f.corpo
              .filter((p) => p.protecao_mordida > 0 || p.protecao_arranhao > 0)
              .map((p) => (
                <li key={p.parte} className="rounded-md bg-zinc-800/60 px-2 py-1">
                  {PARTES[p.parte] ?? p.parte}: 🦷 {p.protecao_mordida}% · 🩹 {p.protecao_arranhao}%
                </li>
              ))}
          </ul>
          {f.corpo.every((p) => p.protecao_mordida === 0 && p.protecao_arranhao === 0) && <p className="text-xs text-zinc-500">Nenhuma roupa protegendo contra mordida ou arranhão.</p>}
        </div>
      </div>
    </div>
  )
}

const GRUPOS: Record<string, string> = {
  Combat: 'Combate',
  Firearm: 'Armas de fogo',
  Crafting: 'Ofícios',
  Survivalist: 'Sobrevivência',
  PhysicalCategory: 'Físico',
  FarmingCategory: 'Agricultura',
}

function Habilidades({ ficha: f }: { ficha: FichaPersonagem }) {
  const grupos = new Map<string, typeof f.habilidades>()
  for (const h of f.habilidades) grupos.set(h.grupo, [...(grupos.get(h.grupo) ?? []), h])
  return (
    <div className="grid gap-4 md:grid-cols-2">
      {[...grupos.entries()].map(([grupo, lista]) => (
        <div key={grupo}>
          <Titulo>{GRUPOS[grupo] ?? grupo}</Titulo>
          <ul className="space-y-1.5">
            {lista.map((h) => {
              // xp e xp_proximo são totais; a barra mostra o caminho até o próximo nível.
              const fr = h.nivel >= 10 ? 1 : Math.min(1, Math.max(0, h.xp / (h.xp_proximo || 1)))
              return (
                <li key={h.id} className="text-sm">
                  <div className="flex items-center justify-between gap-2">
                    <span className={h.nivel > 0 ? 'text-zinc-100' : 'text-zinc-500'}>{h.nome}</span>
                    <span className="flex gap-0.5" aria-label={`nível ${h.nivel}`}>
                      {Array.from({ length: 10 }, (_, i) => (
                        <span key={i} className={`h-2.5 w-2.5 rounded-sm ${i < h.nivel ? 'bg-amber-400' : 'bg-zinc-700'}`} />
                      ))}
                    </span>
                  </div>
                  {h.nivel < 10 && (
                    <div className="mt-1 h-1 overflow-hidden rounded-full bg-zinc-800" title={`${h.xp} / ${h.xp_proximo} XP`}>
                      <div className="h-full rounded-full bg-amber-600" style={{ width: `${Math.round(fr * 100)}%` }} />
                    </div>
                  )}
                </li>
              )
            })}
          </ul>
        </div>
      ))}
    </div>
  )
}

function Equipamento({ ficha: f }: { ficha: FichaPersonagem }) {
  return (
    <div className="space-y-3">
      <p className="text-sm text-zinc-300">
        Na mão: <strong className="text-zinc-100">{f.arma === 'sem arma' ? 'nada' : f.arma}</strong>
      </p>
      <div>
        <Titulo>Vestindo</Titulo>
        {f.roupas.length === 0 ? (
          <p className="text-sm text-zinc-500">Nada.</p>
        ) : (
          <ul className="grid gap-1 text-sm sm:grid-cols-2">
            {f.roupas.map((r) => (
              <li key={r.local + r.nome} className="rounded-md bg-zinc-800/60 px-3 py-1.5">
                {r.nome} <span className="text-xs text-zinc-500">· {semPrefixo(r.local)}</span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}

export default Personagem
