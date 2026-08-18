const http = require('node:http')
const fs = require('node:fs')
const path = require('node:path')

const root = path.resolve(__dirname, 'src')
const host = process.env.FRONTEND_HOST || '127.0.0.1'
const port = Number(process.env.FRONTEND_PORT || 5173)
const contentTypes = {
  '.css': 'text/css; charset=utf-8',
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.ico': 'image/x-icon'
}

function safePath(requestURL) {
  const pathname = decodeURIComponent(new URL(requestURL, 'http://localhost').pathname)
  const relative = pathname === '/' ? 'index.html' : pathname.replace(/^\/+/, '')
  const filePath = path.resolve(root, relative)
  if (filePath !== root && !filePath.startsWith(`${root}${path.sep}`)) return null
  return filePath
}

const server = http.createServer((request, response) => {
  if (request.method !== 'GET' && request.method !== 'HEAD') {
    response.writeHead(405, { Allow: 'GET, HEAD' })
    response.end()
    return
  }
  let filePath
  try {
    filePath = safePath(request.url || '/')
  } catch {
    response.writeHead(400)
    response.end('Bad request')
    return
  }
  if (!filePath) {
    response.writeHead(403)
    response.end('Forbidden')
    return
  }
  fs.stat(filePath, (statError, stat) => {
    if (statError || !stat.isFile()) {
      response.writeHead(404)
      response.end('Not found')
      return
    }
    response.writeHead(200, {
      'Content-Type': contentTypes[path.extname(filePath).toLowerCase()] || 'application/octet-stream',
      'Cache-Control': 'no-cache'
    })
    if (request.method === 'HEAD') response.end()
    else fs.createReadStream(filePath).pipe(response)
  })
})

server.listen(port, host, () => {
  console.log(`RiskMesh IM browser client: http://${host}:${port}`)
  console.log('Backend endpoints are supplied at build time through frontend/.env.')
})

for (const signal of ['SIGINT', 'SIGTERM']) {
  process.once(signal, () => server.close(() => process.exit(0)))
}
