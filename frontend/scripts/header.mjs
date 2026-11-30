// Acrescenta um cabeçalho ao ficheiro gerado pelo openapi-typescript.
import { readFileSync, writeFileSync } from 'node:fs'

const file = process.argv[2]
const header = `// Gerado a partir de contracts/openapi/go-stats-api.yaml. NÃO EDITAR.
// Para regenerar: npm run gen:types (a CI falha se estiver desatualizado).
`
writeFileSync(file, header + readFileSync(file, 'utf8').replace(/^\/\*\*[\s\S]*?\*\/\n\n/, ''))
