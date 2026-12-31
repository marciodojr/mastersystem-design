// Fragments preserve filters across detail pages, including in an extracted file:// preview.
const filters = document.querySelector('#filters')
const cards = document.querySelectorAll('.tile-card')
const query = document.querySelector('#query')
const theme = document.querySelector('#theme')
const clearFilters = document.querySelector('#clear')
const returnLinks = document.querySelectorAll('.tile-link, .back, header a[href="tilesets.html"]')

if (location.protocol === 'file:') {
  for (const link of document.querySelectorAll('a[data-local]')) {
    link.href = 'data:image/png;base64,' + link.dataset.local
  }
}

function showResults() {
  const words = query.value.toLowerCase().trim().split(/\s+/)
  let count = 0
  for (const card of cards) {
    const text = card.dataset.search.toLowerCase()
    card.hidden = (theme.value && theme.value !== card.dataset.theme) ||
      !words.every(word => text.includes(word))
    if (!card.hidden) count++
  }
  document.querySelector('#matches').textContent = count + (count === 1 ? ' Tile Set' : ' Tile Sets')
  document.querySelector('#no-matches').hidden = count !== 0
  clearFilters.hidden = !query.value && !theme.value
}

function updateLinks(fragment) {
  for (const link of returnLinks) {
    link.hash = fragment
  }
}

function restoreFilters() {
  if (location.hash === '#import' || location.hash === '#top') {
    if (filters) filters.hidden = false
    return
  }
  const params = new URLSearchParams(location.hash.slice(1))
  if (filters) {
    query.value = params.get('q') || ''
    theme.value = params.get('theme') || ''
    if (theme.selectedIndex < 0) theme.selectedIndex = 0
    showResults()
    filters.hidden = false
  }
  updateLinks(location.hash)
}

function filter() {
  const params = new URLSearchParams()
  if (query.value) params.set('q', query.value)
  if (theme.value) params.set('theme', theme.value)
  showResults()
  updateLinks(params.toString())
  const url = new URL(location.href)
  url.hash = params.toString()
  history.replaceState(null, '', url)
}

if (filters) {
  query.addEventListener('input', filter)
  theme.addEventListener('change', filter)
  clearFilters.addEventListener('click', () => {
    query.value = theme.value = ''
    filter()
    query.focus()
  })
}
restoreFilters()
window.addEventListener('pageshow', restoreFilters)
window.addEventListener('hashchange', restoreFilters)
