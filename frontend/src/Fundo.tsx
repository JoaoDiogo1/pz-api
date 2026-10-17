import type { ReactNode } from 'react'

// Fundo põe a cena em pixel art no topo da página, desbotando para o escuro
// embaixo. cidade: porteiro, login e admin; mata: painel dos amigos. Quem
// pediu ao sistema para reduzir animações vê a versão parada (index.css).
function Fundo({ cena, children }: { cena: 'cidade' | 'mata'; children: ReactNode }) {
  return (
    <div className="relative min-h-screen overflow-hidden bg-zinc-950">
      <div aria-hidden="true" className={`fundo fundo-${cena} pointer-events-none absolute inset-x-0 top-0`} />
      <div
        aria-hidden="true"
        className="fundo-tamanho pointer-events-none absolute inset-x-0 top-0 bg-gradient-to-b from-zinc-950/10 via-zinc-950/45 to-zinc-950"
      />
      <div className="relative">{children}</div>
    </div>
  )
}

export default Fundo
