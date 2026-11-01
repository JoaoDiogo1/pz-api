// Clima do fundo do painel. O porteiro (internal/porteiro) usa o mesmo quadro.
export type Clima = 'neve' | 'amanhecer' | 'chuva' | 'calor' | 'sol' | 'tempestade' | 'noite'

// climaDaHora: o clima do fundo pela hora do relógio de quem abre o painel.
export function climaDaHora(hora: number): Clima {
  if (hora < 5) return 'neve' // madrugada
  if (hora < 9) return 'amanhecer'
  if (hora < 12) return 'chuva' // manhã
  if (hora < 15) return 'calor' // meio do dia
  if (hora < 17) return 'sol' // tarde
  if (hora < 19) return 'tempestade' // fim de tarde
  return 'noite'
}
