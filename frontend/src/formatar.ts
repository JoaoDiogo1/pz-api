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

// bytesEmGB: 12025908428 vira "11,2"; usa base 1024, como o free e o df.
export function bytesEmGB(bytes: number): string {
  return (bytes / 1024 ** 3).toLocaleString('pt-BR', { maximumFractionDigits: 1, minimumFractionDigits: 1 })
}

// duracao: 4320 segundos vira "1h 12min".
export function duracao(segundos: number): string {
  return minutosEmHoras(Math.floor(segundos / 60))
}

// dolares: 3.4 vira "US$ 3,40".
export function dolares(valor: number): string {
  return 'US$ ' + valor.toLocaleString('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

// hora: "2026-10-14T21:39:49Z" vira "14/10, 18:39" (no fuso do navegador).
export function diaHora(iso: string): string {
  return new Date(iso).toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })
}
