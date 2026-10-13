// Marca é o logo do painel: um ícone de servidor e o nome do projeto.
function Marca() {
  return (
    <div className="flex items-center gap-2.5">
      <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-violet-600">
        <svg viewBox="0 0 24 24" className="h-4.5 w-4.5" fill="none" stroke="white" strokeWidth="2" aria-hidden="true">
          <rect x="4" y="4" width="16" height="7" rx="2" />
          <rect x="4" y="13" width="16" height="7" rx="2" />
          <path d="M8 7.5h.01M8 16.5h.01" strokeLinecap="round" />
        </svg>
      </span>
      <span className="text-lg font-semibold tracking-tight">pz-api</span>
    </div>
  )
}

export default Marca
