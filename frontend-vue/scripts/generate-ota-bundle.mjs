import fs from 'node:fs'
import path from 'node:path'
import zlib from 'node:zlib'
import { execSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const distDir = path.resolve(__dirname, '../dist')
const otaDir = path.join(distDir, 'ota')

if (!fs.existsSync(distDir)) {
  console.error('dist/ directory not found; run vite build first.')
  process.exit(1)
}

// Standard CRC-32 table (IEEE 802.3)
const crcTable = new Uint32Array(256)
for (let i = 0; i < 256; i++) {
  let c = i
  for (let k = 0; k < 8; k++) {
    c = (c & 1) ? (0xedb88320 ^ (c >>> 1)) : (c >>> 1)
  }
  crcTable[i] = c >>> 0
}

function crc32(buf) {
  let c = 0xffffffff
  for (let i = 0; i < buf.length; i++) {
    c = crcTable[(c ^ buf[i]) & 0xff] ^ (c >>> 8)
  }
  return (c ^ 0xffffffff) >>> 0
}

function walkFiles(dir, base = dir, acc = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    const rel = path.relative(base, full).replace(/\\/g, '/')
    if (rel === 'ota' || rel.startsWith('ota/')) continue
    if (entry.isDirectory()) walkFiles(full, base, acc)
    else acc.push({ full, rel })
  }
  return acc
}

function createZipBuffer(files) {
  const localParts = []
  const centralParts = []
  let offset = 0

  for (const file of files) {
    const raw = fs.readFileSync(file.full)
    const compressed = zlib.deflateRawSync(raw, { level: 6 })
    const nameBuf = Buffer.from(file.rel, 'utf8')
    const crc = crc32(raw)

    const localHeader = Buffer.alloc(30)
    localHeader.writeUInt32LE(0x04034b50, 0) // Local file header signature
    localHeader.writeUInt16LE(20, 4)         // Version needed
    localHeader.writeUInt16LE(0, 6)          // Flags
    localHeader.writeUInt16LE(8, 8)          // Compression: deflate
    localHeader.writeUInt16LE(0, 10)         // Mod time
    localHeader.writeUInt16LE(0, 12)         // Mod date
    localHeader.writeUInt32LE(crc, 14)       // CRC-32
    localHeader.writeUInt32LE(compressed.length, 18)
    localHeader.writeUInt32LE(raw.length, 22)
    localHeader.writeUInt16LE(nameBuf.length, 26)
    localHeader.writeUInt16LE(0, 28)

    localParts.push(localHeader, nameBuf, compressed)

    const centralHeader = Buffer.alloc(46)
    centralHeader.writeUInt32LE(0x02014b50, 0) // Central dir signature
    centralHeader.writeUInt16LE(20, 4)         // Version made by
    centralHeader.writeUInt16LE(20, 6)         // Version needed
    centralHeader.writeUInt16LE(0, 8)          // Flags
    centralHeader.writeUInt16LE(8, 10)         // Compression: deflate
    centralHeader.writeUInt16LE(0, 12)         // Mod time
    centralHeader.writeUInt16LE(0, 14)         // Mod date
    centralHeader.writeUInt32LE(crc, 16)       // CRC-32
    centralHeader.writeUInt32LE(compressed.length, 20)
    centralHeader.writeUInt32LE(raw.length, 24)
    centralHeader.writeUInt16LE(nameBuf.length, 28)
    centralHeader.writeUInt16LE(0, 30)         // Extra len
    centralHeader.writeUInt16LE(0, 32)         // Comment len
    centralHeader.writeUInt16LE(0, 34)         // Disk number
    centralHeader.writeUInt16LE(0, 36)         // Internal attrs
    centralHeader.writeUInt32LE(0, 38)         // External attrs
    centralHeader.writeUInt32LE(offset, 42)    // Local header offset

    centralParts.push(centralHeader, nameBuf)
    offset += localHeader.length + nameBuf.length + compressed.length
  }

  const centralDir = Buffer.concat(centralParts)
  const eocd = Buffer.alloc(22)
  eocd.writeUInt32LE(0x06054b50, 0)
  eocd.writeUInt16LE(0, 4)
  eocd.writeUInt16LE(0, 6)
  eocd.writeUInt16LE(files.length, 8)
  eocd.writeUInt16LE(files.length, 10)
  eocd.writeUInt32LE(centralDir.length, 12)
  eocd.writeUInt32LE(offset, 16)
  eocd.writeUInt16LE(0, 20)

  return Buffer.concat([...localParts, centralDir, eocd])
}

let gitSha = ''
try {
  gitSha = execSync('git rev-parse --short HEAD', { stdio: ['ignore', 'pipe', 'ignore'] }).toString().trim()
} catch {
  gitSha = Date.now().toString(36)
}

const now = new Date()
const stamp = `${now.getUTCFullYear()}.${String(now.getUTCMonth() + 1).padStart(2, '0')}.${String(now.getUTCDate()).padStart(2, '0')}-${String(now.getUTCHours()).padStart(2, '0')}${String(now.getUTCMinutes()).padStart(2, '0')}`
const version = `${stamp}-${gitSha}`

fs.mkdirSync(otaDir, { recursive: true })
const files = walkFiles(distDir)
const zipBuf = createZipBuffer(files)
fs.writeFileSync(path.join(otaDir, 'bundle.zip'), zipBuf)

const manifest = {
  version,
  url: 'https://www.gofund.com.br/ota/bundle.zip',
  builtAt: now.toISOString(),
  sizeBytes: zipBuf.length,
}
fs.writeFileSync(path.join(otaDir, 'version.json'), JSON.stringify(manifest, null, 2) + '\n')
console.log(`OTA bundle generated: ${version} (${(zipBuf.length / 1024).toFixed(1)} KB, ${files.length} files)`)
