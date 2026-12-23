import { writeFile } from 'node:fs/promises'
import { PGlite } from '@electric-sql/pglite'
import { PGLiteSocketServer } from '@electric-sql/pglite-socket'

const readyFile = process.argv[2]
const db = await PGlite.create('memory://')
const server = new PGLiteSocketServer({
  db,
  host: '127.0.0.1',
  port: 0,
  maxConnections: 16,
})

await server.start()
await writeFile(readyFile, server.getServerConn())
