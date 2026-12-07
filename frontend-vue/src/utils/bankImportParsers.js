import {
  normalizeHeader,
  findHeaderIdx,
  detectCsvDelimiter,
  parseCsvLine,
  parseFlexibleNumber,
  normalizeCsvDate,
} from '../helpers.js'

const COMPE_BANK_MAP = {
  '001': { key: 'banco_do_brasil_ofx', label: 'Banco do Brasil' },
  '0001': { key: 'banco_do_brasil_ofx', label: 'Banco do Brasil' },
  '033': { key: 'santander_ofx', label: 'Santander' },
  '0033': { key: 'santander_ofx', label: 'Santander' },
  '077': { key: 'inter_ofx', label: 'Banco Inter' },
  '0077': { key: 'inter_ofx', label: 'Banco Inter' },
  '104': { key: 'caixa_ofx', label: 'Caixa' },
  '0104': { key: 'caixa_ofx', label: 'Caixa' },
  '208': { key: 'btg_ofx', label: 'BTG Pactual' },
  '0208': { key: 'btg_ofx', label: 'BTG Pactual' },
  '237': { key: 'bradesco_ofx', label: 'Bradesco' },
  '0237': { key: 'bradesco_ofx', label: 'Bradesco' },
  '260': { key: 'nubank_ofx', label: 'Nubank' },
  '0260': { key: 'nubank_ofx', label: 'Nubank' },
  '323': { key: 'mercadopago_ofx', label: 'Mercado Pago' },
  '0323': { key: 'mercadopago_ofx', label: 'Mercado Pago' },
  '336': { key: 'c6_ofx', label: 'C6 Bank' },
  '0336': { key: 'c6_ofx', label: 'C6 Bank' },
  '341': { key: 'itau_ofx', label: 'Itaú' },
  '0341': { key: 'itau_ofx', label: 'Itaú' },
  '290': { key: 'pagbank_ofx', label: 'PagBank' },
  '0290': { key: 'pagbank_ofx', label: 'PagBank' },
}

export function isOfxContent(text = '', fileName = '') {
  const name = String(fileName || '').toLowerCase().trim()
  if (name.endsWith('.ofx') || name.endsWith('.qfx')) return true
  const head = String(text || '').slice(0, 1200).toUpperCase()
  return head.includes('<OFX>') || head.includes('OFXHEADER:') || head.includes('<STMTTRN>')
}

export function isSummaryOrBalanceRow(description = '') {
  const norm = String(description || '')
    .trim()
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/\s+/g, ' ')
  if (!norm) return true
  const exactMatches = new Set([
    'saldo', 's a l d o', 'saldo anterior', 'saldo inicial', 'saldo final',
    'saldo atual', 'saldo do dia', 'saldo disponivel', 'saldo bloqueado',
    'saldo em conta', 'total', 'subtotal', 'total lancamentos', 'total de lancamentos',
    'saldo anterior em', 'saldo total',
  ])
  if (exactMatches.has(norm)) return true
  return /^(?:saldo\s+(?:anterior|atual|final|do\s+dia|disponivel|total|em\s+conta|bloqueado)|s\s+a\s+l\s+d\s+o)\b/.test(norm)
}

function extractOfxTag(block, tag) {
  // Supports XML (<TAG>value</TAG>) and SGML OFX v1 (<TAG>value\n)
  const xmlRe = new RegExp(`<${tag}>\\s*([^<\\r\\n]+?)\\s*</${tag}>`, 'i')
  const mXml = block.match(xmlRe)
  if (mXml && mXml[1]) return decodeXmlEntities(mXml[1].trim())

  const sgmlRe = new RegExp(`<${tag}>\\s*([^<\\r\\n]+)`, 'i')
  const mSgml = block.match(sgmlRe)
  if (mSgml && mSgml[1]) return decodeXmlEntities(mSgml[1].trim())
  return ''
}

function decodeXmlEntities(str) {
  return String(str || '')
    .replace(/&amp;/gi, '&')
    .replace(/&lt;/gi, '<')
    .replace(/&gt;/gi, '>')
    .replace(/&quot;/gi, '"')
    .replace(/&#39;|&apos;/gi, "'")
    .trim()
}

function detectOfxBankSource(text, isCreditCard) {
  const bankId = extractOfxTag(text, 'BANKID').replace(/\D/g, '')
  const org = extractOfxTag(text, 'ORG')
  const suffix = isCreditCard ? ' Cartão (OFX)' : ' Conta (OFX)'
  const keySuffix = isCreditCard ? '_credit' : '_account'

  if (bankId && COMPE_BANK_MAP[bankId]) {
    const base = COMPE_BANK_MAP[bankId]
    return { key: base.key + keySuffix, label: base.label + suffix, confidence: 'high' }
  }
  const orgLow = org.toLowerCase()
  const nameHints = [
    ['santander', 'santander_ofx', 'Santander'],
    ['itau', 'itau_ofx', 'Itaú'],
    ['bradesco', 'bradesco_ofx', 'Bradesco'],
    ['brasil', 'banco_do_brasil_ofx', 'Banco do Brasil'],
    ['caixa', 'caixa_ofx', 'Caixa'],
    ['nubank', 'nubank_ofx', 'Nubank'],
    ['nu pagamentos', 'nubank_ofx', 'Nubank'],
    ['inter', 'inter_ofx', 'Banco Inter'],
    ['c6', 'c6_ofx', 'C6 Bank'],
    ['mercado pago', 'mercadopago_ofx', 'Mercado Pago'],
    ['btg', 'btg_ofx', 'BTG Pactual'],
  ]
  for (const [needle, key, label] of nameHints) {
    if (orgLow.includes(needle)) {
      return { key: key + keySuffix, label: label + suffix, confidence: 'high' }
    }
  }
  return {
    key: isCreditCard ? 'ofx_credit' : 'ofx_account',
    label: org ? `${org}${suffix}` : `Extrato${suffix}`,
    confidence: 'medium',
  }
}

export function parseOfxStatement(rawText, fileName = 'extrato.ofx') {
  const text = String(rawText || '')
  const upper = text.toUpperCase()
  const isCreditCard = upper.includes('<CREDITCARDMSGSRSV1>')
    || upper.includes('<CCSTMTRS>')
    || upper.includes('<CCACCTFROM>')
    || extractOfxTag(text, 'ACCTTYPE').toUpperCase() === 'CREDITCARD'

  const source = detectOfxBankSource(text, isCreditCard)

  // Extract ledger balance if present
  let knownBalance = null
  const ledgerMatch = text.match(/<LEDGERBAL>([\s\S]*?)(?:<\/LEDGERBAL>|<AVAILBAL>|<\/STMTRS>|<\/CCSTMTRS>)/i)
  if (ledgerMatch) {
    const balRaw = extractOfxTag(ledgerMatch[1], 'BALAMT')
    const balNum = parseFlexibleNumber(balRaw)
    if (Number.isFinite(balNum)) knownBalance = balNum
  }

  // Split every <STMTTRN> transaction block (handles both XML closed and SGML unclosed tags)
  const blocks = []
  const xmlBlocks = text.match(/<STMTTRN>[\s\S]*?<\/STMTTRN>/gi)
  if (xmlBlocks && xmlBlocks.length) {
    blocks.push(...xmlBlocks)
  } else {
    const parts = text.split(/<STMTTRN>/i)
    for (let i = 1; i < parts.length; i++) {
      const endIdx = parts[i].search(/<\/BANKTRANLIST>|<\/STMTTRN>|<LEDGERBAL>/i)
      blocks.push(endIdx >= 0 ? parts[i].slice(0, endIdx) : parts[i])
    }
  }

  const rows = []
  let skipped = 0
  for (const block of blocks) {
    const dtRaw = extractOfxTag(block, 'DTPOSTED') || extractOfxTag(block, 'DTUSER')
    const amtRaw = extractOfxTag(block, 'TRNAMT')
    const memo = extractOfxTag(block, 'MEMO')
    const name = extractOfxTag(block, 'NAME')
    const fitId = extractOfxTag(block, 'FITID')
    const trnType = extractOfxTag(block, 'TRNTYPE').toUpperCase()

    const date = normalizeCsvDate(dtRaw)
    const amount = parseFlexibleNumber(amtRaw)
    let description = memo || name
    if (name && memo && !memo.toLowerCase().includes(name.toLowerCase())) {
      description = `${name} - ${memo}`
    }
    description = String(description || '').replace(/\s+/g, ' ').trim()

    if (!date || !Number.isFinite(amount) || amount === 0 || !description || isSummaryOrBalanceRow(description)) {
      skipped++
      continue
    }

    rows.push({
      id: fitId,
      date,
      rawAmount: amount,
      description,
      trnType,
      isCreditCard,
    })
  }

  return {
    rows,
    skipped,
    source,
    isCreditCard,
    knownBalance,
    fileName,
    totalRows: blocks.length,
  }
}

/**
 * Scans the first N lines of a Brazilian bank CSV to locate the actual table header
 * (skipping Santander / Bradesco / Inter / BB / Caixa metadata lines at the top)
 * or detects headerless 3-column bank CSVs (Itau style: DD/MM/YYYY;Desc;-120,00).
 */
export function locateCsvHeaderRow(rawLines, headerAliases) {
  const maxScan = Math.min(rawLines.length, 30)
  for (let i = 0; i < maxScan; i++) {
    const line = rawLines[i]
    const delimiter = detectCsvDelimiter(line)
    const cols = parseCsvLine(line, delimiter)
    if (cols.length < 3) continue
    const headers = cols.map(normalizeHeader)
    const dateIdx = findHeaderIdx(headers, headerAliases.date)
    const descIdx = findHeaderIdx(headers, headerAliases.description)
    const amtIdx = findHeaderIdx(headers, headerAliases.amount)
    const debitIdx = findHeaderIdx(headers, headerAliases.debit)
    const creditIdx = findHeaderIdx(headers, headerAliases.credit)

    if (dateIdx >= 0 && descIdx >= 0 && (amtIdx >= 0 || debitIdx >= 0 || creditIdx >= 0)) {
      return {
        headerIndex: i,
        delimiter,
        headers,
        headerless: false,
        metadataLines: rawLines.slice(0, i),
      }
    }
  }

  // Fallback: detect headerless 3-column CSV (e.g. Itau: 07/12/2026;PIX ENVIADO FULANO;-120,00)
  for (let i = 0; i < Math.min(rawLines.length, 10); i++) {
    const line = rawLines[i]
    const delimiter = detectCsvDelimiter(line)
    const cols = parseCsvLine(line, delimiter)
    if (cols.length >= 3) {
      const maybeDate = normalizeCsvDate(cols[0])
      const maybeAmt = parseFlexibleNumber(cols[2])
      if (/^\d{4}-\d{2}-\d{2}$/.test(maybeDate) && String(cols[1] || '').trim().length >= 2 && Number.isFinite(maybeAmt)) {
        return {
          headerIndex: i - 1,
          delimiter,
          headers: ['data', 'descricao', 'valor'],
          headerless: true,
          metadataLines: rawLines.slice(0, i),
        }
      }
    }
  }

  // Default to first line so caller can produce a clear diagnostic error message
  const fallbackDelim = detectCsvDelimiter(rawLines[0] || '')
  return {
    headerIndex: 0,
    delimiter: fallbackDelim,
    headers: parseCsvLine(rawLines[0] || '', fallbackDelim).map(normalizeHeader),
    headerless: false,
    metadataLines: [],
  }
}

export function detectBankFromMetadata(metadataLines = [], fileName = '') {
  const combined = `${metadataLines.join(' ')} ${fileName}`
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')

  const hints = [
    ['santander', 'santander_account', 'Santander'],
    ['bradesco', 'bradesco_account', 'Bradesco'],
    ['banco inter', 'inter_account', 'Banco Inter'],
    ['intermedium', 'inter_account', 'Banco Inter'],
    ['itau', 'itau_account', 'Itaú'],
    ['banco do brasil', 'banco_do_brasil_account', 'Banco do Brasil'],
    ['caixa economica', 'caixa_account', 'Caixa'],
    ['c6 bank', 'c6_account', 'C6 Bank'],
    ['nubank', 'nubank_account', 'Nubank'],
    ['mercado pago', 'mercado_pago_account', 'Mercado Pago'],
    ['btg', 'btg_account', 'BTG Pactual'],
  ]
  for (const [needle, key, label] of hints) {
    if (combined.includes(needle)) {
      return { key, label, confidence: 'high' }
    }
  }
  return null
}
