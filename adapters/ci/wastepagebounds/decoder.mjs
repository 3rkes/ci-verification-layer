const partial = code => ({ status: 'partial', code })

// Count member separators before JSON.parse can collapse duplicate keys.
function inspectObject(text) {
  let members = 0
  let depth = 0
  let quoted = false
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]
    if (quoted && ch === '\\') i++
    else if (ch === '"') quoted = !quoted
    else if (!quoted && ch === ':' && depth === 1) members++
    else if (!quoted && ch === '{') depth++
    else if (!quoted && ch === '}' && --depth === 0) return { end: i + 1, members }
  }
  return { end: -1, members }
}

function parsePage(bytes) {
  let page
  try {
    const text = new TextDecoder('utf-8', { fatal: true }).decode(bytes)
    const { end, members } = inspectObject(text)
    if (end > 0 && members > 1) return partial('WRONG_SCHEMA')
    if (end > 0 && text.slice(end).trim()) {
      JSON.parse(text.slice(0, end))
      JSON.parse(text.slice(end))
      return partial('TRAILING_VALUE')
    }
    page = JSON.parse(text)
  } catch {
    return partial('INVALID_BODY')
  }
  if (!page || Object.keys(page).length !== 1 || !Array.isArray(page.ids) ||
      !page.ids.every(id => Number.isSafeInteger(id) && id > 0)) {
    return partial('WRONG_SCHEMA')
  }
  return { status: 'observed', ids: page.ids }
}

// Each synchronous read fills the supplied view and returns its byte count (0 = EOF).
function decode(source, limit) {
  try {
    const bytes = new Uint8Array(limit + 1)
    let count = 0
    while (count < bytes.length) {
      const view = bytes.subarray(count)
      const n = source.read(view)
      if (!Number.isInteger(n) || n < 0 || n > view.length) return partial('READ_FAILED')
      if (n === 0) return parsePage(bytes.subarray(0, count))
      count += n
    }
    return partial('OVER_LIMIT')
  } finally {
    source.close()
  }
}

export function observePages(sources, limit) {
  const pages = []
  if (!Number.isInteger(limit) || limit < 1 || limit > 4096) {
    return { ...partial('INVALID_LIMIT'), pages }
  }
  for (const source of sources) {
    if (!source) return { ...partial('MISSING_PAGE'), pages }
    let result
    try {
      result = decode(source, limit)
    } catch {
      result = partial('SOURCE_FAILED')
    }
    if (result.status === 'partial') return { ...result, pages }
    pages.push(result.ids)
  }
  if (!pages.length) return { ...partial('MISSING_PAGE'), pages }
  return { status: 'observed', pages }
}
