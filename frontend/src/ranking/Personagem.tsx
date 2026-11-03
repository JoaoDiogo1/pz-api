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

// Silhueta do personagem, de frente (o lado direito dele fica à esquerda da
// tela, como na janela de saúde do jogo). Cada parte é uma forma do SVG.
type Forma = { tipo: 'ret'; x: number; y: number; w: number; h: number; r: number; giro?: number } | { tipo: 'elipse'; cx: number; cy: number; rx: number; ry: number } | { tipo: 'caminho'; d: string }

const SILHUETA: Record<string, Forma> = {
  Head: { tipo: 'elipse', cx: 100, cy: 42, rx: 25, ry: 30 },
  Neck: { tipo: 'ret', x: 89, y: 69, w: 22, h: 18, r: 5 },
  Torso_Upper: { tipo: 'caminho', d: 'M66 90 Q100 81 134 90 Q141 94 140 104 L137 168 L63 168 L60 104 Q59 94 66 90 Z' },
  Torso_Lower: { tipo: 'caminho', d: 'M63 171 L137 171 L134 230 L66 230 Z' },
  Groin: { tipo: 'caminho', d: 'M67 233 L133 233 L120 266 L80 266 Z' },
  UpperArm_R: { tipo: 'ret', x: 37, y: 94, w: 21, h: 84, r: 10, giro: 9 },
  UpperArm_L: { tipo: 'ret', x: 142, y: 94, w: 21, h: 84, r: 10, giro: -9 },
  ForeArm_R: { tipo: 'ret', x: 25, y: 182, w: 20, h: 78, r: 10, giro: 5 },
  ForeArm_L: { tipo: 'ret', x: 155, y: 182, w: 20, h: 78, r: 10, giro: -5 },
  Hand_R: { tipo: 'elipse', cx: 30, cy: 280, rx: 11, ry: 15 },
  Hand_L: { tipo: 'elipse', cx: 170, cy: 280, rx: 11, ry: 15 },
  UpperLeg_R: { tipo: 'ret', x: 71, y: 269, w: 27, h: 88, r: 12 },
  UpperLeg_L: { tipo: 'ret', x: 102, y: 269, w: 27, h: 88, r: 12 },
  LowerLeg_R: { tipo: 'ret', x: 73, y: 360, w: 23, h: 80, r: 10 },
  LowerLeg_L: { tipo: 'ret', x: 104, y: 360, w: 23, h: 80, r: 10 },
  Foot_R: { tipo: 'ret', x: 62, y: 442, w: 34, h: 16, r: 7 },
  Foot_L: { tipo: 'ret', x: 104, y: 442, w: 34, h: 16, r: 7 },
}

function desenhar(forma: Forma, props: { fill: string; stroke: string }) {
  const comum = { ...props, strokeWidth: 2 }
  if (forma.tipo === 'elipse') return <ellipse cx={forma.cx} cy={forma.cy} rx={forma.rx} ry={forma.ry} {...comum} />
  if (forma.tipo === 'caminho') return <path d={forma.d} {...comum} />
  const cx = forma.x + forma.w / 2
  const cy = forma.y + forma.h / 2
  return <rect x={forma.x} y={forma.y} width={forma.w} height={forma.h} rx={forma.r} transform={forma.giro ? `rotate(${forma.giro} ${cx} ${cy})` : undefined} {...comum} />
}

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
  if (p.mordida) l.push('mordida')
  if (p.sangrando) l.push('sangrando')
  if (p.ferida_funda) l.push('ferida funda')
  if (p.corte) l.push('corte')
  if (p.arranhao) l.push('arranhão')
  if (p.fratura) l.push('fratura')
  if (p.queimadura) l.push('queimadura')
  if (p.bala) l.push('bala alojada')
  if (p.vidro) l.push('vidro')
  if (p.infeccao) l.push('infecção')
  return l
}

// Cores do boneco: [preenchimento, contorno].
const COR = {
  ok: ['#14532d', '#22c55e'],
  curativo: ['#0c4a6e', '#38bdf8'],
  leve: ['#713f12', '#facc15'],
  grave: ['#7c2d12', '#f97316'],
  mordida: ['#450a0a', '#dc2626'],
} as const

// Mordida/infecção aparece sempre; o resto, com curativo, fica azul (como no jogo).
function corDaParte(p: ParteDoCorpo): readonly [string, string] {
  if (p.mordida || p.infeccao) return COR.mordida
  if (p.curativo) return COR.curativo
  if (p.sangrando || p.ferida_funda || p.fratura) return COR.grave
  if (p.arranhao || p.corte || p.queimadura || p.bala || p.vidro) return COR.leve
  return COR.ok
}

// corDaProtecao: quanto mais protegido, mais verde.
function corDaProtecao(v: number): [string, string] {
  if (v >= 60) return ['#065f46', '#34d399']
  if (v >= 30) return ['#365314', '#a3e635']
  if (v > 0) return ['#422006', '#facc15']
  return ['#27272a', '#52525b']
}

type Visao = 'ferimentos' | 'mordida' | 'arranhao'

function Saude({ ficha: f }: { ficha: FichaPersonagem }) {
  const [visao, setVisao] = useState<Visao>('ferimentos')
  const porNome = new Map(f.corpo.map((p) => [p.parte, p]))
  const feridas = f.corpo.filter((p) => problemas(p).length > 0 || p.curativo)
  const protegidas = f.corpo.filter((p) => p.protecao_mordida > 0 || p.protecao_arranhao > 0)
  const legenda =
    visao === 'ferimentos'
      ? [
          [COR.ok, 'sem ferimento'],
          [COR.curativo, 'com curativo'],
          [COR.leve, 'arranhão / corte'],
          [COR.grave, 'sangrando / fratura'],
          [COR.mordida, 'mordida / infecção'],
        ]
      : [
          [corDaProtecao(0), 'sem proteção'],
          [corDaProtecao(10), 'até 29%'],
          [corDaProtecao(40), '30% a 59%'],
          [corDaProtecao(70), '60% ou mais'],
        ]
  return (
    <div className="grid gap-5 md:grid-cols-[15rem_1fr]">
      <div>
        <div className="mb-2 flex flex-wrap gap-1">
          {(
            [
              ['ferimentos', 'Ferimentos'],
              ['mordida', 'Proteção: mordida'],
              ['arranhao', 'Proteção: arranhão'],
            ] as const
          ).map(([id, nome]) => (
            <button key={id} onClick={() => setVisao(id)} className={`rounded-md px-2 py-1 text-[11px] ${visao === id ? 'bg-violet-600 text-white' : 'bg-zinc-800 text-zinc-300'}`}>
              {nome}
            </button>
          ))}
        </div>
        <svg viewBox="0 0 200 470" className="mx-auto h-96 w-auto" role="img" aria-label="Silhueta do personagem com as partes do corpo">
          <text x="18" y="70" fill="#71717a" fontSize="11">direita</text>
          <text x="140" y="70" fill="#71717a" fontSize="11">esquerda</text>
          {Object.entries(SILHUETA).map(([id, forma]) => {
            const p = porNome.get(id)
            if (!p) return null
            const [fill, stroke] =
              visao === 'ferimentos' ? corDaParte(p) : corDaProtecao(visao === 'mordida' ? p.protecao_mordida : p.protecao_arranhao)
            const texto =
              visao === 'ferimentos'
                ? `${problemas(p).join(', ') || 'ok'}${p.curativo ? ' · com curativo' : ''}`
                : `proteção contra ${visao === 'mordida' ? 'mordida' : 'arranhão'}: ${visao === 'mordida' ? p.protecao_mordida : p.protecao_arranhao}%`
            return (
              <g key={id} className="cursor-help transition-opacity hover:opacity-80">
                <title>{`${PARTES[id] ?? id}: ${texto}`}</title>
                {desenhar(forma, { fill, stroke })}
              </g>
            )
          })}
        </svg>
        <ul className="mt-2 space-y-0.5 text-[11px] text-zinc-400">
          {legenda.map(([cor, nome]) => (
            <li key={nome as string} className="flex items-center gap-1.5">
              <span className="h-2.5 w-2.5 rounded-sm border" style={{ background: (cor as readonly string[])[0], borderColor: (cor as readonly string[])[1] }} />
              {nome as string}
            </li>
          ))}
        </ul>
      </div>
      <div className="space-y-4">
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
                {p.curativo && <span className="text-sky-300"> · {p.curativo_sujo ? 'curativo sujo, troque' : 'com curativo'}</span>}
                {p.tala && <span className="text-zinc-400"> · tala</span>}
                {p.pontos && <span className="text-zinc-400"> · pontos</span>}
              </li>
            ))}
          </ul>
        )}
        <div>
          <Titulo>Proteção das roupas</Titulo>
          {protegidas.length === 0 ? (
            <p className="text-xs text-zinc-500">Nenhuma roupa protegendo contra mordida ou arranhão.</p>
          ) : (
            <ul className="grid gap-2 sm:grid-cols-2">
              {protegidas.map((p) => (
                <li key={p.parte} className="rounded-lg bg-zinc-800/60 px-3 py-2 text-xs">
                  <p className="mb-1 font-medium text-zinc-200">{PARTES[p.parte] ?? p.parte}</p>
                  <BarraProtecao rotulo="Mordida" valor={p.protecao_mordida} />
                  <BarraProtecao rotulo="Arranhão" valor={p.protecao_arranhao} />
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </div>
  )
}

function BarraProtecao({ rotulo, valor }: { rotulo: string; valor: number }) {
  return (
    <div className="mt-1 flex items-center gap-2">
      <span className="w-16 shrink-0 text-zinc-400">{rotulo}</span>
      <span className="h-1.5 flex-1 overflow-hidden rounded-full bg-zinc-700">
        <span className="block h-full rounded-full" style={{ width: `${Math.min(100, valor)}%`, background: corDaProtecao(valor)[1] }} />
      </span>
      <span className="w-9 text-right tabular-nums text-zinc-300">{valor}%</span>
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
