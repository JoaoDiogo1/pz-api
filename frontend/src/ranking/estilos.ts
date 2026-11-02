import type { Aparencia, Condecoracao, RaridadeCondecoracao } from '../api'

// Cores dos níveis das trilhas: bronze, prata, ouro e diamante.
export const corNivel = ['text-zinc-600', 'text-amber-600', 'text-zinc-200', 'text-yellow-300', 'text-cyan-300']
export const fundoNivel = ['bg-zinc-900/60', 'bg-amber-950/50', 'bg-zinc-700/40', 'bg-yellow-950/50', 'bg-cyan-950/50']
export const barraProximo = ['bg-amber-600', 'bg-zinc-300', 'bg-yellow-400', 'bg-cyan-300', 'bg-cyan-300']
export const simboloNivel = ['', '🥉', '🥈', '🥇', '💎']
export const nomeNivel = ['Bronze', 'Prata', 'Ouro', 'Diamante']

export const nomeRaridade: Record<RaridadeCondecoracao, string> = {
  comum: 'Comum',
  rara: 'Rara',
  epica: 'Épica',
  lendaria: 'Lendária',
  zoeira: 'Zoeira',
  sombria: 'Sombria comum',
  'sombria-rara': 'Sombria rara',
  'sombria-epica': 'Sombria épica',
  'lendaria-sombria': 'Lendária sombria',
  'sombria-zoeira': 'Sombria · zoeira',
}

// Visual de cada raridade: cartão do catálogo, selo da vitrine e etiqueta.
export const estiloRaridade: Record<RaridadeCondecoracao, { cartao: string; titulo: string; etiqueta: string }> = {
  comum: { cartao: 'border-green-500/60 bg-green-950/30', titulo: 'text-green-300', etiqueta: 'bg-green-950 text-green-300' },
  rara: { cartao: 'border-blue-500/60 bg-blue-950/30', titulo: 'text-blue-300', etiqueta: 'bg-blue-950 text-blue-300' },
  epica: { cartao: 'border-purple-500/70 bg-purple-950/30', titulo: 'text-purple-300', etiqueta: 'bg-purple-950 text-purple-300' },
  lendaria: {
    cartao: 'border-amber-400 bg-gradient-to-br from-amber-950/70 to-zinc-950/80 shadow-[0_0_18px_rgba(251,191,36,0.25)]',
    titulo: 'text-amber-200',
    etiqueta: 'bg-amber-900 text-amber-100',
  },
  zoeira: { cartao: 'border-zinc-600 bg-zinc-800/50', titulo: 'text-pink-300', etiqueta: 'bg-zinc-800 text-pink-300' },
  sombria: { cartao: 'border-red-950 bg-gradient-to-br from-red-950/50 to-zinc-950/90', titulo: 'text-red-300/90', etiqueta: 'bg-red-950/70 text-red-300/90' },
  'sombria-rara': { cartao: 'border-red-800 bg-gradient-to-br from-red-950/70 to-zinc-950/90', titulo: 'text-red-300', etiqueta: 'bg-red-950 text-red-300' },
  'sombria-epica': {
    cartao: 'border-red-600/80 bg-gradient-to-br from-red-950/90 to-black shadow-[0_0_12px_rgba(220,38,38,0.2)]',
    titulo: 'text-red-200',
    etiqueta: 'bg-red-900/80 text-red-200',
  },
  'lendaria-sombria': {
    cartao: 'border-red-600 bg-gradient-to-br from-red-950 to-black shadow-[0_0_20px_rgba(220,38,38,0.35)]',
    titulo: 'text-red-200',
    etiqueta: 'bg-red-900 text-red-100',
  },
  'sombria-zoeira': { cartao: 'border-red-950 bg-zinc-950/80', titulo: 'text-red-300/80', etiqueta: 'bg-zinc-900 text-red-300/80' },
}

// Força de cada raridade (igual ao servidor): ordena selos e escolhe a cor.
export const forcaRaridade: Record<RaridadeCondecoracao, number> = {
  zoeira: 1,
  'sombria-zoeira': 1,
  comum: 2,
  sombria: 2,
  rara: 3,
  'sombria-rara': 3,
  epica: 5,
  'sombria-epica': 5,
  lendaria: 6,
  'lendaria-sombria': 6,
}

// Cores que o admin pode dar ao nome (iguais às do servidor), com o tom da tela.
export const hexCor: Record<string, string> = {
  branco: '#f4f4f5',
  verde: '#4ade80',
  azul: '#60a5fa',
  ciano: '#22d3ee',
  roxo: '#c084fc',
  rosa: '#f472b6',
  amarelo: '#fbbf24',
  laranja: '#fb923c',
  vermelho: '#ef4444',
  cinza: '#a8a29e',
}

export const nomeEfeito: Record<string, string> = {
  nenhum: 'Nenhum',
  brilho: '✨ Brilho',
  dourado: '🥇 Dourado',
  sangue: '🩸 Sangue',
  'arco-iris': '🌈 Arco-íris',
  pulsando: '🔥 Pulsando',
}

const visualAutomatico: Partial<Record<RaridadeCondecoracao, [string, string]>> = {
  comum: ['verde', ''],
  rara: ['azul', ''],
  epica: ['roxo', ''],
  'sombria-epica': ['vermelho', ''],
  lendaria: ['amarelo', 'dourado'],
  'lendaria-sombria': ['vermelho', 'sangue'],
}

// aparenciaAutomatica repete a regra do servidor (para a prévia do admin):
// a cor vem da condecoração mais alta que pinta o nome; os emojis são as 3
// mais fortes. A lista vem com a mais recente primeiro.
export function aparenciaAutomatica(condecoracoes: Condecoracao[]): Aparencia {
  let cor = ''
  let efeito = ''
  let melhor = 0
  for (const c of condecoracoes) {
    const v = visualAutomatico[c.raridade]
    if (v && forcaRaridade[c.raridade] > melhor) {
      melhor = forcaRaridade[c.raridade]
      ;[cor, efeito] = v
    }
  }
  const emojis: string[] = []
  for (const c of [...condecoracoes].sort((a, b) => forcaRaridade[b.raridade] - forcaRaridade[a.raridade])) {
    if (emojis.length < 3 && !emojis.includes(c.icone)) emojis.push(c.icone)
  }
  return { cor, efeito, emojis }
}

export function raridadePct(r?: number): string {
  if (!r) return ''
  return r >= 100 ? 'todos têm' : `${r}% têm`
}

export function posicaoEmoji(i: number): string {
  return ['🥇', '🥈', '🥉'][i] ?? String(i + 1)
}

export function plural(n: number, um: string, varios: string): string {
  return `${n} ${n === 1 ? um : varios}`
}
