// Pure vector SVG icon mapping for categories (ZERO emojis)

export const CATEGORY_ICON_CHOICES = [
  { id: 'utensils', label: 'Alimentação' },
  { id: 'car', label: 'Transporte' },
  { id: 'home', label: 'Moradia' },
  { id: 'heart', label: 'Saúde' },
  { id: 'book', label: 'Educação' },
  { id: 'bag', label: 'Compras' },
  { id: 'target', label: 'Lazer' },
  { id: 'wallet', label: 'Salário / Renda' },
  { id: 'trend', label: 'Investimentos' },
  { id: 'card', label: 'Cartão / Fatura' },
  { id: 'arrows', label: 'Transferência' },
  { id: 'repeat', label: 'Assinaturas' },
  { id: 'shield', label: 'Seguros' },
  { id: 'bank', label: 'Impostos / Banco' },
  { id: 'tag', label: 'Outros' },
]

const VALID_IDS = new Set(CATEGORY_ICON_CHOICES.map(i => i.id))

export function getCategoryIconName(categoryName = '', savedIcon = '') {
  const cleanSaved = String(savedIcon || '').trim().toLowerCase()
  if (cleanSaved && VALID_IDS.has(cleanSaved)) return cleanSaved

  const key = String(categoryName || '')
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .trim()

  if (!key) return 'tag'
  if (key.includes('aliment') || key.includes('restaur') || key.includes('delivery') || key.includes('ifood') || key.includes('mercado') || key.includes('supermerc') || key.includes('lanche')) return 'utensils'
  if (key.includes('transp') || key.includes('uber') || key.includes('combust') || key.includes('carro') || key.includes('estacion')) return 'car'
  if (key.includes('morad') || key.includes('alug') || key.includes('casa') || key.includes('condom') || key.includes('luz') || key.includes('agua')) return 'home'
  if (key.includes('saud') || key.includes('farm') || key.includes('medic') || key.includes('academia')) return 'heart'
  if (key.includes('educ') || key.includes('curso') || key.includes('livro') || key.includes('facul')) return 'book'
  if (key.includes('compra') || key.includes('vestuar') || key.includes('roupa') || key.includes('shop')) return 'bag'
  if (key.includes('lazer') || key.includes('viag') || key.includes('cinema') || key.includes('entreten')) return 'target'
  if (key.includes('salar') || key.includes('renda') || key.includes('freela') || key.includes('receit') || key.includes('bonus')) return 'wallet'
  if (key.includes('invest') || key.includes('acao') || key.includes('acoes') || key.includes('fii') || key.includes('renda fixa') || key.includes('cripto') || key.includes('tesouro') || key.includes('caixinha')) return 'trend'
  if (key.includes('fatura') || key.includes('cartao') || key.includes('credito')) return 'card'
  if (key.includes('transf') || key.includes('pix')) return 'arrows'
  if (key.includes('assinat') || key.includes('stream') || key.includes('internet')) return 'repeat'
  if (key.includes('segur')) return 'shield'
  if (key.includes('impost') || key.includes('taxa') || key.includes('conta')) return 'bank'
  return 'tag'
}
