// All examples are built locally. Selecting a curated one is the only way this
// script requests a file. The file chosen by a visitor never leaves the page.
(() => {
  // One request says that the page was opened: which page, and the site the reader came from. No cookie goes
  // with it. The pages that open a reader's file have no address to send to. See /privacy/.
  const count = document.currentScript.dataset.count
  if (count && location.origin === 'https://pagehtml.org') {
    let from = new URLSearchParams(location.search).get('utm_source') || ''
    try { if (!from) from = new URL(document.referrer).host } catch { /* no referrer: direct */ }
    if (from === location.host) from = 'inside'
    fetch(count + '?' + new URLSearchParams({p: location.pathname, r: from}), {credentials: 'omit', referrerPolicy: 'no-referrer', keepalive: true}).catch(() => {})
  }
  const $ = id => document.getElementById(id)
  const root = new URL('.', document.currentScript.src)
  const he = document.documentElement.lang === 'he'
  const t = (english, hebrew) => he ? hebrew : english
  const btn = (text, click) => {
    const b = document.createElement('button')
    b.type = 'button'
    b.textContent = text
    b.addEventListener('click', click)
    return b
  }
  for (const menu of document.querySelectorAll('.menu, .lang')) {
    document.addEventListener('keydown', e => {
      if (e.key === 'Escape' && menu.open) {
        menu.open = false
        menu.querySelector('summary').focus()
      }
    })
    document.addEventListener('click', e => { if (!menu.contains(e.target)) menu.open = false })
  }

  if ($('change')) {
    let expanded = true
    const links = [$('open'), $('save')], original = links[0].href, sheets = [...$('sheets').children], long = [...$('long').children]
    $('change').onclick = () => {
      expanded = !expanded
      $('change').textContent = expanded ? t('Remove a paragraph','הסרת פסקה') : t('Put the paragraph back','החזרת הפסקה')
      $('change').setAttribute('aria-pressed', String(!expanded))
      for (const list of [sheets, long]) list.forEach((el, i) => {el.hidden = expanded === (i === 0)})
      $('state').textContent = expanded
        ? t('The text is on two pages again. The footnote is on the second page, with the sentence it belongs to.','הטקסט שוב בשני עמודים. הערת השוליים בעמוד השני, יחד עם המשפט שהיא שייכת אליו.')
        : t('The text is on one page now, and the footnote is at the bottom of the page.','הטקסט עכשיו בעמוד אחד, והערת השוליים בתחתית העמוד.')
      for (const a of links) a.href = expanded ? original : original.replace('/expanded', '/sky')
    }
  }

  // A page has a physical width. Scale its viewport, including the viewer toolbar,
  // only when the page and its margins are wider than the available space.
  function fit(frame) {
    if (!frame.dataset.width) return
    const old = frame.closest('.viewer')
    const wrapper = old || document.createElement('div')
    if (!old) {
      wrapper.className = 'viewer'
      frame.before(wrapper)
      const bar = document.createElement('div'), pane = document.createElement('div')
      pane.className = 'pane'
      pane.dir = 'ltr'
      bar.className = 'zoom'
      const normal = btn(t('Fit page','עמוד שלם'), () => {wrapper.dataset.zoom = '1'; resize()})
      const larger = btn(t('Zoom in','הגדלה'), () => {wrapper.dataset.zoom = String(Math.min(3, Number(wrapper.dataset.zoom || 1) + .5)); resize()})
      bar.append(normal,larger)
      if (document.fullscreenEnabled) {
        const full = btn(t('Full screen','מסך מלא'), () => document.fullscreenElement ? document.exitFullscreen() : wrapper.requestFullscreen())
        wrapper.onfullscreenchange = () => {
          full.textContent = document.fullscreenElement ? t('Exit full screen','יציאה ממסך מלא') : t('Full screen','מסך מלא')
          resize()
        }
        bar.append(full)
      }
      wrapper.append(bar,pane)
      pane.append(frame)
      // Resize outside the observer's delivery cycle (WebKit also reports height changes).
      let scheduled = 0
      function schedule() {
        cancelAnimationFrame(scheduled)
        scheduled = requestAnimationFrame(resize)
      }
      new ResizeObserver(schedule).observe(wrapper)
      window.addEventListener('resize', schedule)
    }
    wrapper.dataset.zoom = '1'
    function resize() {
      const pane = wrapper.querySelector('.pane'), doc = pane.querySelector('.demo')
      if (!doc || !pane.clientWidth) return
      const w = pane.clientWidth, maxH = Math.max(320, innerHeight - (document.fullscreenElement ? 68 : 125))
      const natural = Math.max(600, Math.ceil(Number(doc.dataset.width)) + 58)
      const height = Math.ceil(Number(doc.dataset.height)) + 92
      const scale = Math.min(1, w/natural, maxH/height)
      const zoom = Number(wrapper.dataset.zoom) || 1
      const ratio = scale*zoom
      doc.style.width = Math.ceil(w / scale)+'px'
      doc.style.height = height+'px'
      doc.style.transform = 'scale('+ratio+')'
      pane.style.height = Math.ceil(scale*height)+'px'
      pane.style.overflow = zoom > 1 ? 'auto' : 'hidden'
      if (zoom === 1) pane.scrollTo(0,0)
      wrapper.querySelectorAll('.zoom button')[1].disabled = zoom >= 3
    }
    requestAnimationFrame(resize)
  }
  document.querySelectorAll('.demo').forEach(fit)
  document.addEventListener('fit-page', e => fit(e.target))

  const known = ['letter','article','report','on-old-maps','commentary','magazine','novel','languages']
  const sample = id => import(new URL('samples/'+id+'.js', root).href).then(m=>m.default)
  const id = new URLSearchParams(location.search).get('example')
  if (known.includes(id) && $('file')) {
    const file = $('file')
    let touched = false
    file.addEventListener('change', () => {touched = true})
    document.addEventListener('drop', () => {touched = true})
    $('sample')?.addEventListener('click', () => {touched = true})
    window.addEventListener('DOMContentLoaded', async () => {
      try {
        const code = await sample(id)
        if (touched) return
        const dt = new DataTransfer()
        dt.items.add(new File([code],id+'.page.html',{type:'text/html'}))
        file.files = dt.files
        file.dispatchEvent(new Event('change'))
      } catch {
        const log = $('busy') || $('said')
        log.textContent = t('Could not load the sample. Choose a file instead.','לא ניתן לטעון את הדוגמה. בחרו קובץ משלכם.')
      }
    })
  }
  for (const b of document.querySelectorAll('button.copy')) {
    b.onclick = async () => {
      if (!known.includes(b.dataset.example)) return
      try {
        const text = sample(b.dataset.example)
        if (window.ClipboardItem && navigator.clipboard?.write) {
          await navigator.clipboard.write([new ClipboardItem({'text/plain':text.then(s=>new Blob([s],{type:'text/plain'}))})])
        } else await navigator.clipboard.writeText(await text)
        b.textContent = t('Full HTML copied','הקוד המלא הועתק')
      } catch {b.textContent = t('Copy unavailable. Download the HTML above.','העתקה אינה זמינה. הורידו את הקובץ בעזרת הקישור למעלה.')}
    }
  }
  for (const pre of document.querySelectorAll('pre[data-copy]')) {
    const box = document.createElement('div'), copy = btn(t('Copy','העתקה'), async () => {
      try {
        await navigator.clipboard.writeText(pre.textContent)
        copy.textContent = t('Copied','הועתק')
      } catch {copy.textContent = t('Select and copy','סמנו והעתיקו')}
      setTimeout(() => {copy.textContent = t('Copy','העתקה')}, 2000)
    })
    box.className = 'copied'
    pre.before(box)
    box.append(pre, copy)
  }
  if ($('compare')) {
    const pick = $('compare'), table = document.querySelector('main table')
    pick.parentElement.hidden = false
    if (innerWidth < 720) pick.value = '2'
    pick.onchange = () => {
      for (const row of table.rows) for (const cell of row.cells) {
        cell.hidden = !!Number(pick.value) && cell.cellIndex>1 && cell.cellIndex!==Number(pick.value)
      }
    }
    pick.onchange()
  }
  const sections = document.querySelector('.sections')
  if (sections) {
    const links = [...sections.querySelectorAll('a')], heads = links.map(a => $(decodeURIComponent(a.hash.slice(1))))
    let now
    const mark = () => {
      let i = heads.findLastIndex(h => h.getBoundingClientRect().top < 140)
      if (i < 0) i = 0
      if (links[i] === now) return
      now?.removeAttribute('aria-current')
      sections.querySelectorAll('.open').forEach(li => li.classList.remove('open'))
      now = links[i]
      now.setAttribute('aria-current', 'true')
      sections.querySelectorAll(':scope > li').forEach(li => li.classList.toggle('open', li.contains(now)))
      const box = sections.closest('.side'), at = now.offsetTop
      if (at < box.scrollTop + 40 || at > box.scrollTop + box.clientHeight - 80) box.scrollTop = at - box.clientHeight / 2
    }
    sections.classList.add('folded')
    addEventListener('scroll', mark, {passive: true})
    mark()
  }
  if ($('query')) {
    const query = $('query'), role = $('role'), results = $('results')
    const rules = Array.from(document.querySelectorAll('p.rule'))
    function search() {
      const term = query.value.trim().toLowerCase()
      $('clear').hidden = results.hidden = !term && !role.value
      if (results.hidden) return
      const found = rules.filter(r=>(!role.value||r.dataset.roles.split(' ').includes(role.value)) && r.textContent.toLowerCase().includes(term))
      results.firstElementChild.textContent = t(found.length + (found.length===1?' rule':' rules'), found.length===1 ? 'כלל אחד' : found.length + ' כללים')
      if (document.activeElement === query || document.activeElement === role) {
        const top = results.getBoundingClientRect().top
        if (top < 0 || top > innerHeight-150) document.querySelector('.tools').scrollIntoView({block:'start'})
      }
      results.lastElementChild.replaceChildren(...found.map(r=>{
        const a = document.createElement('a')
        a.href = '#'+r.id
        a.textContent = r.id
        a.onclick = () => {results.hidden = true}
        return a
      }))
    }
    // The list of the roles on the page of the specification leads here with a role that is chosen.
    const asked = new URLSearchParams(location.search).get('role')
    if ([...role.options].some(o => o.value === asked)) role.value = asked
    query.onfocus = search
    query.oninput = search
    role.onchange = search
    $('clear').onclick = () => {query.value=role.value='';search();query.focus()}
    search()
  }
})()
