// Formatação de números e datas para a tela, em português.

// minutosEmHoras: 315 vira "5h 15min"; 45 vira "45min"; 120 vira "2h".
export function minutosEmHoras(minutos: number): string {
  const horas = Math.floor(minutos / 60)
  const resto = minutos % 60
  if (horas === 0) return `${resto}min`
  if (resto === 0) return `${horas}h`
  return `${horas}h ${resto}min`
}

// dataHora: "2026-10-11T19:00:00Z" vira "11/10/2026, 16:00" (no fuso do navegador).
export function dataHora(iso: string): string {
  return new Date(iso).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
}

// motivoIndisponivel transforma o texto de erro da API em uma frase da tela.
export function motivoIndisponivel(mensagem: string): string {
  const frase = mensagem.charAt(0).toUpperCase() + mensagem.slice(1)
  return frase.endsWith('.') ? frase : frase + '.'
}
