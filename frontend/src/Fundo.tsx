import { useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import { climaDaHora } from './clima'
import type { Clima } from './clima'

// Cenas do horário: <clima>-<cena>.gif (animada) e .png (parada), 320x180.
// O porteiro (internal/porteiro) usa o mesmo quadro de horários.
const cenas = import.meta.glob('./assets/fundos/*-*.{gif,png}', { eager: true, import: 'default' }) as Record<string, string>

// Confere a hora a cada minuto: com o painel aberto, o fundo troca sozinho.
function useClima(): Clima {
  const [clima, setClima] = useState(() => climaDaHora(new Date().getHours()))
  useEffect(() => {
    const id = setInterval(() => setClima(climaDaHora(new Date().getHours())), 60000)
    return () => clearInterval(id)
  }, [])
  return clima
}

// Quem pediu ao sistema para reduzir animações vê a versão parada.
function usePoucoMovimento(): boolean {
  const consulta = '(prefers-reduced-motion: reduce)'
  const [parado, setParado] = useState(() => window.matchMedia?.(consulta).matches ?? false)
  useEffect(() => {
    const m = window.matchMedia?.(consulta)
    if (!m) return
    const mudou = () => setParado(m.matches)
    m.addEventListener('change', mudou)
    return () => m.removeEventListener('change', mudou)
  }, [])
  return parado
}

// Fundo põe a cena em pixel art no topo da página, desbotando para o escuro
// embaixo. cidade: porteiro, login e admin; mata: painel dos amigos. A cena
// muda com o horário; se alguma imagem faltar, fica a cena clássica (index.css).
function Fundo({ cena, children }: { cena: 'cidade' | 'mata'; children: ReactNode }) {
  const clima = useClima()
  const parado = usePoucoMovimento()
  const imagem = cenas[`./assets/fundos/${clima}-${cena}.${parado ? 'png' : 'gif'}`]
  return (
    <div className="relative min-h-screen overflow-hidden bg-zinc-950">
      <div
        aria-hidden="true"
        data-clima={clima}
        className={`fundo fundo-${cena} pointer-events-none absolute inset-x-0 top-0`}
        style={imagem ? { backgroundImage: `url("${imagem}")` } : undefined}
      />
      <div
        aria-hidden="true"
        className="fundo-tamanho pointer-events-none absolute inset-x-0 top-0 bg-gradient-to-b from-zinc-950/10 via-zinc-950/45 to-zinc-950"
      />
      <div className="relative">{children}</div>
    </div>
  )
}

export default Fundo
