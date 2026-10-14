// O pacote swagger-ui-dist não traz tipos do TypeScript. Esta declaração diz
// o mínimo que usamos: uma função que recebe as opções e monta a página.
declare module 'swagger-ui-dist/swagger-ui-bundle.js' {
  const SwaggerUIBundle: (opcoes: Record<string, unknown>) => unknown
  export default SwaggerUIBundle
}
