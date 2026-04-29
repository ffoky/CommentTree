const API = '/comments'

const AVATAR_COLORSw = ['#e8341c','#4a90d9','#27ae60','#8e44ad','#e67e22','#16a085','#c0392b','#2980b9']

const state = {
    sort: 'created_at_desc',
    limit: 20,
    offset: 0,
    total: 0,
    searchMode: false,
    searchQuery: '',
}

async function apiFetch(path, options = {}) {
    const res = await fetch(path, {
        headers: { 'Content-Type': 'application/json' },
        ...options,
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`)
    return data
}

function formatTime(iso) {
    const d = new Date(iso)
    const diff = Math.floor((Date.now() - d) / 1000)
    if (diff < 60) return 'только что'
    if (diff < 3600) return `${Math.floor(diff / 60)} мин. назад`
    if (diff < 86400) return `${Math.floor(diff / 3600)} ч. назад`
    if (diff < 86400 * 30) return `${Math.floor(diff / 86400)} дн. назад`
    return d.toLocaleDateString('ru', { day: 'numeric', month: 'long', year: 'numeric' })
}

function avatarColor(name) {
    let h = 0
    for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) >>> 0
    return AVATAR_COLORS[h % AVATAR_COLORS.length]
}

function fakeKarma(name) {
    let h = 0
    for (let i = 0; i < name.length; i++) h = (h * 17 + name.charCodeAt(i)) >>> 0
    return Math.floor(h % 400) + 10
}

function fakeVotes(id) {
    return Math.floor((id * 7 + 3) % 30) - 5
}

function escapeHtml(s) {
    return String(s)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
}

function highlight(text, query) {
    if (!query) return escapeHtml(text)
    const re = new RegExp(`(${query.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')})`, 'gi')
    return escapeHtml(text).replace(re, '<mark>$1</mark>')
}

function buildNode(comment, query = '') {
    const depth = Math.min(comment.depth, 3)
    const initials = comment.author.slice(0, 2).toUpperCase()
    const color = avatarColor(comment.author)
    const karma = fakeKarma(comment.author)
    const votes = fakeVotes(comment.id)
    const voteStr = votes > 0 ? `+${votes}` : `${votes}`

    const node = document.createElement('div')
    node.className = 'comment-node'
    node.dataset.depth = depth
    node.dataset.id = comment.id

    node.innerHTML = `
    <div class="comment-body">
      <div class="comment-head">
        <div class="avatar" style="background:${color}">${initials}</div>
        <div>
          <span class="comment-author">${escapeHtml(comment.author)}</span>
          <span class="comment-karma">+${karma}</span>
        </div>
        <span class="comment-time">${formatTime(comment.created_at)}</span>
        <span class="comment-path">${escapeHtml(comment.path)}</span>
      </div>
      <div class="comment-text">${highlight(comment.content, query)}</div>
      <div class="comment-actions">
        <button class="act-btn reply-btn">↩ ответить</button>
        <button class="act-btn">пожаловаться</button>
        <button class="act-btn delete">удалить</button>
        <div class="votes">
          <button class="vote-btn">▲</button>
          <span class="vote-score">${voteStr}</span>
          <button class="vote-btn">▼</button>
        </div>
      </div>
    </div>
    <div class="reply-form">
      <input type="text" placeholder="ваш логин" maxlength="100" class="reply-author">
      <textarea placeholder="текст комментария..." rows="3" maxlength="10000" class="reply-content"></textarea>
      <div class="reply-actions">
        <button class="btn-primary reply-submit">отправить</button>
        <button class="reply-cancel">отмена</button>
      </div>
    </div>
  `

    node.querySelector('.reply-btn').addEventListener('click', () => {
        const form = node.querySelector('.reply-form')
        form.classList.toggle('open')
        if (form.classList.contains('open')) node.querySelector('.reply-author').focus()
    })

    node.querySelector('.reply-cancel').addEventListener('click', () => {
        node.querySelector('.reply-form').classList.remove('open')
    })

    node.querySelector('.reply-submit').addEventListener('click', async () => {
        const author = node.querySelector('.reply-author').value.trim()
        const content = node.querySelector('.reply-content').value.trim()
        if (!author || !content) return showToast('заполните все поля', true)
        try {
            await apiFetch(API, {
                method: 'POST',
                body: JSON.stringify({ parent_id: comment.id, author, content }),
            })
            node.querySelector('.reply-form').classList.remove('open')
            showToast('комментарий добавлен')
            await loadComments()
        } catch (e) {
            showToast(e.message, true)
        }
    })

    node.querySelector('.act-btn.delete').addEventListener('click', async () => {
        if (!confirm('Удалить комментарий и все ответы?')) return
        try {
            await apiFetch(`${API}/${comment.id}`, { method: 'DELETE' })
            showToast('удалено')
            await loadComments()
        } catch (e) {
            showToast(e.message, true)
        }
    })

    return node
}

async function loadComments() {
    const container = document.getElementById('tree-container')
    container.innerHTML = ''

    if (state.searchMode) {
        await runSearch(state.searchQuery)
        return
    }

    const params = new URLSearchParams({
        limit: state.limit,
        offset: state.offset,
        sort: state.sort,
    })

    try {
        const data = await apiFetch(`${API}?${params}`)
        state.total = data.total

        const n = data.total
        document.getElementById('header-meta').textContent =
            `${n} ${pluralize(n, 'комментарий', 'комментария', 'комментариев')}`

        renderPagination()

        if (!data.comments || !data.comments.length) {
            container.innerHTML = '<div class="empty-state">пока нет комментариев</div>'
            return
        }

        for (const c of data.comments) container.appendChild(buildNode(c))
    } catch (e) {
        showToast(e.message, true)
    }
}

async function runSearch(query) {
    const container = document.getElementById('tree-container')
    document.getElementById('pagination').innerHTML = ''

    try {
        const data = await apiFetch(`${API}/search?q=${encodeURIComponent(query)}&limit=50`)

        const banner = document.createElement('div')
        banner.className = 'search-banner'
        banner.textContent = `поиск: «${query}» — найдено ${data.comments.length}`
        container.appendChild(banner)

        if (!data.comments.length) {
            container.insertAdjacentHTML('beforeend', '<div class="empty-state">ничего не найдено</div>')
            return
        }

        for (const c of data.comments) container.appendChild(buildNode(c, query))
    } catch (e) {
        showToast(e.message, true)
    }
}

function renderPagination() {
    const el = document.getElementById('pagination')
    el.innerHTML = ''
    if (state.total <= state.limit) return

    const page = Math.floor(state.offset / state.limit) + 1
    const pages = Math.ceil(state.total / state.limit)

    const prev = document.createElement('button')
    prev.className = 'page-btn'
    prev.textContent = '←'
    prev.disabled = state.offset === 0
    prev.addEventListener('click', () => { state.offset -= state.limit; loadComments() })

    const info = document.createElement('span')
    info.textContent = `${page} / ${pages}`

    const next = document.createElement('button')
    next.className = 'page-btn'
    next.textContent = '→'
    next.disabled = state.offset + state.limit >= state.total
    next.addEventListener('click', () => { state.offset += state.limit; loadComments() })

    el.append(prev, info, next)
}

function pluralize(n, one, few, many) {
    const mod10 = n % 10, mod100 = n % 100
    if (mod10 === 1 && mod100 !== 11) return one
    if ([2,3,4].includes(mod10) && ![12,13,14].includes(mod100)) return few
    return many
}

function showToast(msg, isError = false) {
    const t = document.getElementById('toast')
    t.textContent = msg
    t.className = 'toast' + (isError ? ' error' : '')
    clearTimeout(t._timer)
    t._timer = setTimeout(() => t.classList.add('hidden'), 2800)
}

document.getElementById('search-btn').addEventListener('click', () => {
    const q = document.getElementById('search-input').value.trim()
    if (!q) return
    state.searchMode = true
    state.searchQuery = q
    state.offset = 0
    document.getElementById('search-clear').classList.remove('hidden')
    loadComments()
})

document.getElementById('search-input').addEventListener('keydown', e => {
    if (e.key === 'Enter') document.getElementById('search-btn').click()
})

document.getElementById('search-clear').addEventListener('click', () => {
    state.searchMode = false
    state.searchQuery = ''
    state.offset = 0
    document.getElementById('search-input').value = ''
    document.getElementById('search-clear').classList.add('hidden')
    loadComments()
})

document.querySelectorAll('.nav-btn[data-sort]').forEach(btn => {
    btn.addEventListener('click', () => {
        document.querySelectorAll('.nav-btn[data-sort]').forEach(b => b.classList.remove('active'))
        btn.classList.add('active')
        state.sort = btn.dataset.sort
        state.offset = 0
        loadComments()
    })
})

document.getElementById('root-submit').addEventListener('click', async () => {
    const author = document.getElementById('root-author').value.trim()
    const content = document.getElementById('root-content').value.trim()
    if (!author || !content) return showToast('заполните все поля', true)
    try {
        await apiFetch(API, {
            method: 'POST',
            body: JSON.stringify({ author, content }),
        })
        document.getElementById('root-author').value = ''
        document.getElementById('root-content').value = ''
        state.offset = 0
        showToast('комментарий опубликован')
        await loadComments()
    } catch (e) {
        showToast(e.message, true)
    }
})

loadComments()