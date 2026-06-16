const WebSocket = require('ws')
const http = require('http')
const { Pool } = require('pg')
const Y = require('yjs')

// ─── Configuration ───────────────────────────────────────────────────────────
const PORT = parseInt(process.env.PORT || '1234', 10)
const DATABASE_URL = process.env.DATABASE_URL || 'postgres://whiteboard:whiteboard_pass@postgres:5432/whiteboard'
const BACKEND_URL = process.env.BACKEND_URL || 'http://backend:8080'
const FLUSH_DEBOUNCE_MS = 5000

// ─── PostgreSQL ──────────────────────────────────────────────────────────────
const pool = new Pool({ connectionString: DATABASE_URL })

pool.on('error', (err) => {
  console.error('[pg] Unexpected pool error:', err.message)
})

async function loadState(boardId) {
  const { rows } = await pool.query(
    'SELECT state FROM yjs_documents WHERE board_id = $1',
    [boardId]
  )
  if (rows.length > 0 && rows[0].state && rows[0].state.length > 0) {
    return rows[0].state
  }
  return null
}

async function flushState(boardId, doc) {
  const state = Y.encodeStateAsUpdate(doc)
  const stateBuffer = Buffer.from(state)
  await pool.query(
    `INSERT INTO yjs_documents (board_id, state, updated_at)
     VALUES ($1, $2, now())
     ON CONFLICT (board_id)
     DO UPDATE SET state = $2, updated_at = now()`,
    [boardId, stateBuffer]
  )
  console.log(`[persist] Flushed state for board ${boardId} (${stateBuffer.length} bytes)`)
}

// ─── Document Management ─────────────────────────────────────────────────────
const docs = new Map()       // boardId → Y.Doc
const connections = new Map() // boardId → Set<WebSocket>
const flushTimers = new Map() // boardId → timeout

function getDoc(boardId) {
  if (!docs.has(boardId)) {
    const doc = new Y.Doc()
    docs.set(boardId, doc)
    connections.set(boardId, new Set())
    console.log(`[doc] Created Y.Doc for board ${boardId}`)
  }
  return docs.get(boardId)
}

async function loadDocState(boardId) {
  const doc = getDoc(boardId)
  try {
    const state = await loadState(boardId)
    if (state) {
      Y.applyUpdate(doc, new Uint8Array(state))
      console.log(`[doc] Loaded persisted state for board ${boardId} (${state.length} bytes)`)
    }
  } catch (err) {
    console.error(`[doc] Failed to load state for board ${boardId}:`, err.message)
  }
}

function scheduleFlush(boardId) {
  if (flushTimers.has(boardId)) {
    clearTimeout(flushTimers.get(boardId))
  }
  flushTimers.set(boardId, setTimeout(async () => {
    flushTimers.delete(boardId)
    const doc = docs.get(boardId)
    if (doc) {
      try {
        await flushState(boardId, doc)
      } catch (err) {
        console.error(`[persist] Failed to flush board ${boardId}:`, err.message)
      }
    }
  }, FLUSH_DEBOUNCE_MS))
}

function closeDoc(boardId) {
  if (flushTimers.has(boardId)) {
    clearTimeout(flushTimers.get(boardId))
    flushTimers.delete(boardId)
  }
  const doc = docs.get(boardId)
  if (doc) {
    // Final flush before closing
    flushState(boardId, doc).then(() => {
      doc.destroy()
      docs.delete(boardId)
      connections.delete(boardId)
      console.log(`[doc] Closed and flushed board ${boardId}`)
    }).catch((err) => {
      console.error(`[persist] Failed to flush on close for board ${boardId}:`, err.message)
      doc.destroy()
      docs.delete(boardId)
      connections.delete(boardId)
    })
  }
}

// ─── JWT Validation ─────────────────────────────────────────────────────────
async function validateToken(token) {
  return new Promise((resolve) => {
    const url = new URL('/api/health', BACKEND_URL)
    const req = http.request(url, {
      method: 'GET',
      headers: {
        'Authorization': `Bearer ${token}`
      }
    }, (res) => {
      let body = ''
      res.on('data', (chunk) => { body += chunk })
      res.on('end', () => {
        resolve(res.statusCode === 200)
      })
    })
    req.on('error', (err) => {
      console.error('[auth] Token validation error:', err.message)
      resolve(false)
    })
    req.setTimeout(5000, () => {
      req.destroy()
      resolve(false)
    })
    req.end()
  })
}

// ─── y-websocket Protocol ───────────────────────────────────────────────────
// Message types
const MESSAGE_SYNC = 0
const MESSAGE_AWARENESS = 1

// Sync step types
const SYNC_STEP1 = 0
const SYNC_STEP2 = 1
const SYNC_UPDATE = 2

function readVarUint(decoder) {
  // Simple var-uint reader from a Uint8Array starting at decoder.position
  let num = 0
  let len = 0
  while (true) {
    const byte = decoder[decoder.position++]
    num |= (byte & 0x7f) << (7 * len)
    len++
    if ((byte & 0x80) === 0) break
    if (len > 5) throw new Error('var-uint too long')
  }
  return num
}

function writeVarUint(encoder, num) {
  while (num >= 0x80) {
    encoder.push(num & 0x7f | 0x80)
    num >>>= 7
  }
  encoder.push(num & 0x7f)
  return encoder
}

function encodeSyncMessage(type, data) {
  const encoder = [MESSAGE_SYNC]
  writeVarUint(encoder, type)
  writeVarUint(encoder, data.length)
  for (let i = 0; i < data.length; i++) {
    encoder.push(data[i])
  }
  return new Uint8Array(encoder)
}

function decodeSyncMessage(buf) {
  const decoder = Object.assign(new Uint8Array(buf), { position: 0 })
  const msgType = decoder[decoder.position++]
  if (msgType !== MESSAGE_SYNC) return null

  const syncType = readVarUint(decoder)
  const len = readVarUint(decoder)
  const data = new Uint8Array(len)
  for (let i = 0; i < len; i++) {
    data[i] = decoder[decoder.position++]
  }
  return { syncType, data }
}

function handleSyncStep1(doc, data) {
  // Client sent their state vector, we reply with the diff
  const diff = Y.encodeStateAsUpdate(doc, data)
  return encodeSyncMessage(SYNC_STEP2, diff)
}

function handleSyncStep2(doc, data) {
  // Client sent us a diff based on our state vector — apply it
  Y.applyUpdate(doc, data)
}

function handleUpdate(doc, data) {
  // Client sent a full update — apply it
  Y.applyUpdate(doc, data)
}

function broadcastUpdate(boardId, update, sender) {
  const conns = connections.get(boardId)
  if (!conns) return
  const msg = encodeSyncMessage(SYNC_UPDATE, update)
  for (const conn of conns) {
    if (conn !== sender && conn.readyState === WebSocket.OPEN) {
      conn.send(msg)
    }
  }
}

// ─── WebSocket Server ────────────────────────────────────────────────────────
const wss = new WebSocket.Server({ noServer: true })

wss.on('connection', async (ws, req) => {
  // Extract board ID from URL path: /boardId or /room/boardId
  const urlPath = req.url || '/'
  const parts = urlPath.split('/').filter(Boolean)
  const boardId = parts[0] || parts[1] || ''

  if (!boardId) {
    console.warn('[ws] Connection rejected: no board ID in path')
    ws.close(4001, 'Board ID required')
    return
  }

  // JWT auth from query param or protocol header
  const queryParams = new URL(urlPath, 'ws://localhost').searchParams
  const token = queryParams.get('token') || (req.headers['sec-websocket-protocol'] || '').replace('token-', '')

  if (token) {
    const valid = await validateToken(token)
    if (!valid) {
      console.warn(`[ws] Connection rejected for board ${boardId}: invalid token`)
      ws.close(4003, 'Unauthorized')
      return
    }
  } else {
    console.warn(`[ws] Connection rejected for board ${boardId}: no token provided`)
    ws.close(4001, 'Token required')
    return
  }

  console.log(`[ws] Client connected to board ${boardId}`)

  // Ensure doc is loaded
  const doc = getDoc(boardId)

  // Load persisted state on first connection
  const conns = connections.get(boardId)
  if (conns.size === 0) {
    await loadDocState(boardId)
  }

  conns.add(ws)

  // Send current state to the new client (sync step 1 reply)
  const state = Y.encodeStateAsUpdate(doc)
  if (state.length > 0) {
    // Send sync step 2 with full state as initial sync
    const syncStep1Reply = encodeSyncMessage(SYNC_STEP2, state)
    ws.send(syncStep1Reply)
  }

  // Listen for document updates to broadcast
  const updateHandler = (update, origin) => {
    if (origin !== ws) {
      const msg = encodeSyncMessage(SYNC_UPDATE, update)
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(msg)
      }
    }
  }
  doc.on('update', updateHandler)

  ws.on('message', (raw) => {
    try {
      const buf = raw instanceof Buffer ? new Uint8Array(raw) : new Uint8Array(raw)
      const msg = decodeSyncMessage(buf)
      if (!msg) return

      switch (msg.syncType) {
        case SYNC_STEP1: {
          // Client is sending their state vector
          const reply = handleSyncStep1(doc, msg.data)
          if (reply && ws.readyState === WebSocket.OPEN) {
            ws.send(reply)
          }
          break
        }
        case SYNC_STEP2: {
          // Client is sending us a diff
          handleSyncStep2(doc, msg.data)
          broadcastUpdate(boardId, msg.data, ws)
          scheduleFlush(boardId)
          break
        }
        case SYNC_UPDATE: {
          // Client is sending an update
          handleUpdate(doc, msg.data)
          broadcastUpdate(boardId, msg.data, ws)
          scheduleFlush(boardId)
          break
        }
      }
    } catch (err) {
      console.error(`[ws] Error processing message for board ${boardId}:`, err.message)
    }
  })

  ws.on('close', () => {
    console.log(`[ws] Client disconnected from board ${boardId}`)
    doc.off('update', updateHandler)
    conns.delete(ws)
    // Close doc when no more connections (debounced)
    if (conns.size === 0) {
      closeDoc(boardId)
    }
  })

  ws.on('error', (err) => {
    console.error(`[ws] WebSocket error for board ${boardId}:`, err.message)
    doc.off('update', updateHandler)
    conns.delete(ws)
    if (conns.size === 0) {
      closeDoc(boardId)
    }
  })
})

// ─── HTTP Server ─────────────────────────────────────────────────────────────
const server = http.createServer((req, res) => {
  // Health check endpoint
  if (req.method === 'GET' && req.url === '/health') {
    res.writeHead(200, { 'Content-Type': 'application/json' })
    res.end(JSON.stringify({ status: 'ok', service: 'y-websocket', connections: wss.clients.size }))
    return
  }
  res.writeHead(404)
  res.end('Not Found')
})

// Handle WebSocket upgrade
server.on('upgrade', (req, socket, head) => {
  wss.handleUpgrade(req, socket, head, (ws) => {
    wss.emit('connection', ws, req)
  })
})

server.listen(PORT, () => {
  console.log(`[y-websocket] Server listening on port ${PORT}`)
  console.log(`[y-websocket] Database: ${DATABASE_URL.replace(/:[^:@]+@/, ':****@')}`)
  console.log(`[y-websocket] Health check: http://localhost:${PORT}/health`)
})
