const fs = require('node:fs')
const path = require('node:path')

const root = path.resolve(__dirname, '..')
const envFile = path.join(root, '.env')
const outputFile = path.join(root, 'src', 'env.js')

function readDotEnv(file) {
  if (!fs.existsSync(file)) return {}
  const values = {}
  for (const rawLine of fs.readFileSync(file, 'utf8').split(/\r?\n/)) {
    const line = rawLine.trim()
    if (!line || line.startsWith('#')) continue
    const separator = line.indexOf('=')
    if (separator < 0) continue
    const key = line.slice(0, separator).trim()
    let value = line.slice(separator + 1).trim()
    if ((value.startsWith('"') && value.endsWith('"')) || (value.startsWith("'") && value.endsWith("'"))) value = value.slice(1, -1)
    values[key] = value
  }
  return values
}

const fileValues = readDotEnv(envFile)
const value = (key, fallback) => process.env[key] || fileValues[key] || fallback
const config = {
  userBaseUrl: value('RISK_MESH_USER_BASE_URL', 'http://127.0.0.1:8085'),
  httpBaseUrl: value('RISK_MESH_HTTP_BASE_URL', 'http://127.0.0.1:8086'),
  controlBaseUrl: value('RISK_MESH_CONTROL_BASE_URL', 'http://127.0.0.1:8080'),
  websocketBaseUrl: value('RISK_MESH_WEBSOCKET_BASE_URL', 'ws://127.0.0.1:8083')
}

const source = `// Generated file. Do not edit by hand.\nexport const BUILD_CONFIG = ${JSON.stringify(config, null, 2)}\n`
fs.writeFileSync(outputFile, source, 'utf8')
console.log(`Generated ${path.relative(root, outputFile)} from build environment`)
