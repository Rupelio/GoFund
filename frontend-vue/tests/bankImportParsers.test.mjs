import test from 'node:test'
import assert from 'node:assert/strict'
import {
  isOfxContent,
  parseOfxStatement,
  locateCsvHeaderRow,
  detectBankFromMetadata,
  isSummaryOrBalanceRow,
} from '../src/utils/bankImportParsers.js'
import { parseFlexibleNumber, normalizeCsvDate, parseCsvLine } from '../src/helpers.js'

const TEST_ALIASES = {
  date: ['date', 'data', 'datalancamento', 'datamovimento', 'datadecompra', 'datamov', 'releasedate'],
  description: ['description', 'descricao', 'title', 'historico', 'lancamento', 'estabelecimento', 'transactiontype'],
  amount: ['amount', 'valor', 'valorr', 'valoremr', 'valorrs', 'transactionnetamount'],
  debit: ['debit', 'debito', 'debitor', 'debitors', 'saida'],
  credit: ['credit', 'credito', 'creditor', 'creditors', 'entrada'],
}

test('Santander OFX v1 (SGML) parses bank ID, ledger balance and transactions', () => {
  const ofx = `OFXHEADER:100
DATA:OFXSGML
<OFX>
<SIGNONMSGSRSV1><SONRS><FI><ORG>Banco Santander</FI></SONRS></SIGNONMSGSRSV1>
<BANKMSGSRSV1><STMTTRNRS><STMTRS>
<BANKACCTFROM><BANKID>0033<ACCTID>123456<ACCTTYPE>CHECKING</BANKACCTFROM>
<BANKTRANLIST>
<STMTTRN>
<TRNTYPE>DEBIT
<DTPOSTED>20261205101500[-3:BRT]
<TRNAMT>-89.90
<FITID>SANT001
<MEMO>COMPRA CARTAO DROGASIL
</STMTTRN>
<STMTTRN>
<TRNTYPE>CREDIT
<DTPOSTED>20261206090000[-3:BRT]
<TRNAMT>4500.00
<FITID>SANT002
<MEMO>PIX RECEBIDO EMPRESA LTDA
</STMTTRN>
</BANKTRANLIST>
<LEDGERBAL><BALAMT>5210.45<DTASOF>20261207</LEDGERBAL>
</STMTRS></STMTTRNRS></BANKMSGSRSV1>
</OFX>`

  assert.equal(isOfxContent(ofx, 'extrato-santander.ofx'), true)
  const parsed = parseOfxStatement(ofx, 'extrato-santander.ofx')
  assert.equal(parsed.source.label, 'Santander Conta (OFX)')
  assert.equal(parsed.isCreditCard, false)
  assert.equal(parsed.knownBalance, 5210.45)
  assert.equal(parsed.rows.length, 2)
  assert.equal(parsed.rows[0].date, '2026-12-05')
  assert.equal(parsed.rows[0].rawAmount, -89.90)
  assert.equal(parsed.rows[0].description, 'COMPRA CARTAO DROGASIL')
  assert.equal(parsed.rows[1].rawAmount, 4500)
})

test('Santander CSV with 5 metadata header lines is located accurately', () => {
  const csv = [
    'Banco Santander (Brasil) S.A.',
    'Extrato de Conta Corrente',
    'Agencia: 1234 | Conta: 01001234-5',
    'Periodo: 01/11/2026 a 30/11/2026',
    'Data;Histórico;Docto.;Valor (R$);Saldo (R$)',
    '05/11/2026;SALDO ANTERIOR;;0,00;1.200,00',
    '06/11/2026;PIX ENVIADO PADARIA CENTRAL;001;-32,50;1.167,50',
    '07/11/2026;TED RECEBIDA CLIENTE X;002;1.500,00;2.667,50',
  ]
  const loc = locateCsvHeaderRow(csv, TEST_ALIASES)
  assert.equal(loc.headerIndex, 4)
  assert.equal(loc.delimiter, ';')
  assert.equal(loc.headerless, false)
  const bank = detectBankFromMetadata(loc.metadataLines, 'santander.csv')
  assert.equal(bank?.label, 'Santander')
  assert.equal(isSummaryOrBalanceRow('SALDO ANTERIOR'), true)
  assert.equal(isSummaryOrBalanceRow('PIX ENVIADO PADARIA CENTRAL'), false)
})

test('Bradesco CSV with split Credito/Debito columns and metadata rows', () => {
  const csv = [
    'Bradesco Internet Banking',
    'Extrato Mensal',
    'Data;Lançamento;Dcto.;Crédito (R$);Débito (R$);Saldo (R$)',
    '02/12/2026;SUPERMERCADO CARREFOUR;123;;-245,80;954,20',
    '05/12/2026;SALARIO EMPRESA;124;5.200,00;;6.154,20',
  ]
  const loc = locateCsvHeaderRow(csv, TEST_ALIASES)
  assert.equal(loc.headerIndex, 2)
  assert.equal(loc.headers.includes('creditor') || loc.headers.includes('credito'), true)
  assert.equal(loc.headers.includes('debitor') || loc.headers.includes('debito'), true)
  const cols = parseCsvLine(csv[3], loc.delimiter)
  assert.equal(parseFlexibleNumber(cols[4]), -245.80)
})

test('Itau headerless 3-column CSV is auto-detected', () => {
  const csv = [
    '05/12/2026;PIX ENVIADO UBER;-28,90',
    '06/12/2026;PIX RECEBIDO FREELANCE;850,00',
  ]
  const loc = locateCsvHeaderRow(csv, TEST_ALIASES)
  assert.equal(loc.headerless, true)
  assert.equal(loc.headerIndex, -1)
  assert.deepEqual(loc.headers, ['data', 'descricao', 'valor'])
})

test('Banco do Brasil D/C suffix & 2-digit dates normalize accurately', () => {
  assert.equal(parseFlexibleNumber('150,40 D'), -150.40)
  assert.equal(parseFlexibleNumber('1.250,00 C'), 1250)
  assert.equal(normalizeCsvDate('07/12/26'), '2026-12-07')
  assert.equal(normalizeCsvDate('20261207143000[-3:BRT]'), '2026-12-07')
  assert.equal(isSummaryOrBalanceRow('S A L D O'), true)
})

test('Banco Inter CSV with 4 metadata rows skips header cleanly', () => {
  const csv = [
    'Extrato Conta Corrente',
    'Banco Inter S.A.',
    'Conta;12345678',
    'Saldo;R$ 2.340,00',
    'Data Lançamento;Histórico;Descrição;Valor;Saldo',
    '06/12/2026;Pix enviado;iFood;-49,90;2.290,10',
  ]
  const loc = locateCsvHeaderRow(csv, TEST_ALIASES)
  assert.equal(loc.headerIndex, 4)
  assert.equal(detectBankFromMetadata(loc.metadataLines, 'inter.csv')?.label, 'Banco Inter')
})
