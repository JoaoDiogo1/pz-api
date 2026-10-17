import type { ReactNode } from 'react'

// Cartao é a caixa padrão do painel, meio transparente para a arte do fundo
// aparecer por trás.
function Cartao({ titulo, extra, children, className = '' }: { titulo: string; extra?: ReactNode; children: ReactNode; className?: string }) {
  return (
    <section className={`rounded-xl border border-zinc-800 bg-zinc-900/85 p-5 backdrop-blur-sm ${className}`} aria-label={titulo}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-sm text-zinc-400">{titulo}</h2>
        {extra}
      </div>
      {children}
    </section>
  )
}

export default Cartao
