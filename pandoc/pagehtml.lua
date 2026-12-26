--[[
A Pandoc writer for PageHTML 1, the core: https://pagehtml.org

  pandoc book.md -t pagehtml.lua -o book.page.html

One file comes out, with its images and fonts inside and no script. What the core cannot
hold is written as text, and Pandoc says so. README.md has the settings.
]]

PANDOC_VERSION:must_be_at_least '3.7.1'

local stringify, ptype = pandoc.utils.stringify, pandoc.utils.type
local NBSP = '\u{a0}'

--- What one document gathers on its way. Made anew by each call of Writer.
local S

local function warn(what)
  if S.warned[what] then return end
  S.warned[what] = true
  pandoc.log.warn('PageHTML: ' .. what)
end

-- Text ----------------------------------------------------------------------------------

local ESCAPES = { ['&'] = '&amp;', ['<'] = '&lt;', ['>'] = '&gt;', ['"'] = '&quot;' }
local function escape(s)
  -- Control characters are parse errors in HTML.
  return (s:gsub('[%z\1-\8\11\12\14-\31\127]', ''):gsub('\r\n?', '\n'):gsub('[&<>"]', ESCAPES))
end

--- Characters that a font need not have: controls, marks of direction, joiners, variation selectors.
local function unseen(cp)
  return cp < 0x20 or (cp >= 0x7f and cp < 0xa0) or cp == 0xad or (cp >= 0x200b and cp <= 0x200f) or (cp >= 0x2028 and cp <= 0x202e)
    or (cp >= 0x2060 and cp <= 0x206f) or (cp >= 0xfe00 and cp <= 0xfe0f) or cp == 0xfeff
end

--- Remember which characters are drawn, and in what look, for the fonts.
local function drawn(s)
  local key = (S.look.code and 'c' or '') .. (S.look.bold and 'b' or '') .. (S.look.italic and 'i' or '')
  local set = S.used[key]
  if not set then set = {}; S.used[key] = set end
  for _, cp in utf8.codes(s, true) do
    if not unseen(cp) then set[cp] = true elseif cp == 0xad then set[0x2d] = true end
  end
end

local function text(s) drawn(s); return escape(s) end

--- Do something in another look, and come back.
local function within(look, on, f)
  if not on then return f() end
  local was = S.look[look]
  S.look[look] = true
  local out = f()
  S.look[look] = was
  return out
end

--- The core has no `pre`, so spaces that count are written as spaces that do not collapse.
local function code_text(s)
  return within('code', true, function()
    s = s:gsub('\t', '    '):gsub('%s+$', '')
    s = s:gsub('^ +', function(x) return NBSP:rep(#x) end):gsub('  +', function(x) return NBSP:rep(#x - 1) .. ' ' end)
    return text(s)
  end)
end

-- Attributes ----------------------------------------------------------------------------

local LENGTH_UNITS = { px = true, pt = true, pc = true, mm = true, cm = true, ['in'] = true, q = true, em = true, rem = true }
--- A length as CSS writes it, or nil. A number alone is in `unit`, when one is given.
local function length(s, unit)
  local n, u = tostring(s):lower():match('^%s*(%d*%.?%d+)%s*(%a*)%s*$')
  if not n then return nil end
  if u == '' then u = tonumber(n) == 0 and '' or unit end
  if u == '' then return '0' end
  return u and LENGTH_UNITS[u] and n .. u or nil
end

local RTL = { ar = true, arc = true, ckb = true, dv = true, fa = true, he = true, iw = true, ps = true, sd = true, syr = true, ug = true, ur = true, yi = true }
local function direction_of(lang) return RTL[(lang:lower():match('^%a+') or '')] and 'rtl' or 'ltr' end

--- An `id` once in the file, and without white space. A second one is dropped, as a browser would pass it over.
local function id_of(id)
  if not id or id == '' then return '' end
  if id:find('%s') then warn('the id "' .. id .. '" has a space in it, and is left out'); return '' end
  if S.ids[id] then warn('the id "' .. id .. '" is there twice, and only the first is kept'); return '' end
  S.ids[id] = true
  return ' id="' .. escape(id) .. '"'
end

--- The attributes of the core that an element of Pandoc has. `more`: classes that the writer adds.
local function attributes(el, more, dir)
  local classes, a = {}, el.attributes or {}
  for _, c in ipairs(more or {}) do classes[#classes + 1] = c end
  for _, c in ipairs(el.classes or {}) do if not c:find('%s') and c ~= '' then classes[#classes + 1] = c end end
  local lang = a.lang or a['xml:lang']
  dir = dir or ((a.dir == 'rtl' or a.dir == 'ltr') and a.dir) or (lang and direction_of(lang) ~= S.dir and direction_of(lang)) or nil
  if a.style and el.tag ~= 'Image' then warn('a style attribute is left out, since it may say what the core has not: ' .. a.style) end
  return id_of(el.identifier) .. (#classes > 0 and ' class="' .. escape(table.concat(classes, ' ')) .. '"' or '')
    .. (lang and lang ~= '' and ' lang="' .. escape(lang) .. '"' or '') .. (dir and ' dir="' .. dir .. '"' or '')
end

-- Images --------------------------------------------------------------------------------

local function image(el)
  local alt = el.attributes.alt or stringify(el.caption)
  local found, mime, data = pcall(pandoc.mediabag.fetch, el.src)
  if not found or not data then
    warn('the image ' .. el.src .. ' was not found, and its description is in its place')
  else
    -- By what the file is, and not by its name.
    mime = data:sub(1, 8) == '\137PNG\r\n\26\n' and 'image/png' or data:sub(1, 3) == '\255\216\255' and 'image/jpeg' or nil
    if not mime then warn('the image ' .. (el.src:match('^data:') and 'in the text' or el.src) .. ' is not PNG or JPEG, the images of the core, and its description is in its place') end
  end
  if not found or not data or not mime then return '<span' .. attributes(el) .. '>[' .. text(alt ~= '' and alt or 'image') .. ']</span>' end
  local style = {}
  for _, side in ipairs { 'width', 'height' } do
    local v = el.attributes[side]
    if v then
      local size = tostring(v):match('^%s*(%d*%.?%d+%%)%s*$') or length(v, 'px')
      if size then style[#style + 1] = side .. ': ' .. size else warn('the ' .. side .. ' of an image is not a length: ' .. v) end
    end
  end
  return '<img' .. attributes(el) .. ' src="' .. pandoc.mediabag.make_data_uri(mime, data) .. '" alt="' .. escape(alt) .. '"'
    .. (#style > 0 and ' style="' .. table.concat(style, '; ') .. '"' or '') .. '>'
end

-- Inside a line -------------------------------------------------------------------------

local blocks, inlines
local Inline = {}

local function wrap(tag, look)
  return function(el) return '<' .. tag .. '>' .. within(look, look, function() return inlines(el.content) end) .. '</' .. tag .. '>' end
end
Inline.Emph, Inline.Strong = wrap('em', 'italic'), wrap('strong', 'bold')
Inline.Underline, Inline.Strikeout = wrap('u'), wrap('s')
Inline.Superscript, Inline.Subscript = wrap('sup'), wrap('sub')

function Inline.Str(el) return text(el.text) end
function Inline.Space() drawn(' '); return ' ' end
function Inline.SoftBreak() drawn(' '); return '\n' end
function Inline.LineBreak() return '<br>\n' end
function Inline.Cite(el) return inlines(el.content) end
function Inline.Image(el) return image(el) end

function Inline.Quoted(el)
  local one = el.quotetype == 'SingleQuote'
  return text(one and '‘' or '“') .. inlines(el.content) .. text(one and '’' or '”')
end

function Inline.SmallCaps(el)
  warn('small capitals are not in the core, and are written as ordinary letters')
  return inlines(el.content)
end

function Inline.Code(el) return '<span' .. attributes(el, { 'code' }, S.dir == 'rtl' and 'ltr' or nil) .. '>' .. code_text(el.text:gsub('\n', ' ')) .. '</span>' end

function Inline.Math(el)
  warn('equations are not in the core, and are written as text')
  local said = pandoc.write(pandoc.Pandoc { pandoc.Plain { el } }, 'plain', { wrap_text = 'none' }):gsub('%s+$', '')
  return '<span class="math"' .. (S.dir == 'rtl' and ' dir="ltr"' or '') .. '>' .. text(said) .. '</span>'
end

function Inline.Span(el)
  local tag = el.classes:includes 'mark' and 'mark' or 'span'
  local open = attributes(el)
  local inside = inlines(el.content)
  if tag == 'span' and open == '' then return inside end
  return '<' .. tag .. open .. '>' .. inside .. '</' .. tag .. '>'
end

function Inline.RawInline(el)
  if el.format == 'pagehtml' then return el.text end
  if el.format:match '^html' then
    if el.text:match '^<!%-%-' then return '' end
    if el.text:lower():match '^<br%s*/?>$' then return '<br>\n' end
  end
  warn('raw ' .. el.format .. ' in a line is left out: ' .. el.text:sub(1, 60))
  return ''
end

--- Is this an address that the core allows? As HTML reads it: without tabs and ends of lines.
local function allowed(address)
  local a = address:gsub('[\t\r\n]', ''):gsub('^[%z\1-\32]+', ''):lower()
  return not (a:match '^javascript:' or a:match '^vbscript:' or a:match '^data:')
end

local function unescaped(s) return (s:gsub('%%(%x%x)', function(h) return string.char(tonumber(h, 16)) end)) end

function Inline.Link(el)
  -- HTML has no link inside a link, so a note that is called in one is called after it.
  if S.in_link then return inlines(el.content) end
  S.in_link = {}
  local inside, calls = inlines(el.content), nil
  calls, S.in_link = table.concat(S.in_link), nil
  local to = el.target:match '^#(.+)$'
  if el.classes:includes 'pageref' then
    if to and S.targets[unescaped(to)] then
      S.references = true
      drawn('?0123456789')
      return '<a' .. attributes(el) .. ' href="#' .. escape(to) .. '" style="content: target-counter(attr(href url), page)">?</a>' .. calls
    end
    warn('a reference to the page of ' .. el.target .. ', which is not in the document, is written as text')
    return (inside ~= '' and inside or text('?')) .. calls
  end
  if el.target == '' or not allowed(el.target) then
    if el.target ~= '' then warn('a link that runs a script or holds a file is written as text') end
    return inside .. calls
  end
  if to and not S.targets[unescaped(to)] then warn('a link to ' .. el.target .. ', which is not in the document') end
  if inside == '' then return '<span' .. attributes(el) .. '></span>' .. calls end
  return '<a' .. attributes(el) .. ' href="' .. escape(el.target) .. '">' .. inside .. '</a>' .. calls
end

function Inline.Note(el)
  S.notes = S.notes + 1
  local n = tostring(S.notes)
  local id = 'fn' .. n
  while S.targets[id] do id = id .. '-note' end
  S.pending[#S.pending + 1] = { n = n, id = id, content = el.content }
  local call = '<a href="#' .. id .. '" role="doc-noteref"><sup>' .. text(n) .. '</sup></a>'
  if S.in_link then S.in_link[#S.in_link + 1] = call; return '' end
  return call
end

function inlines(list)
  local out = {}
  for i, el in ipairs(list) do
    local f = Inline[el.t]
    if f then out[i] = f(el) else warn('an unknown kind of text: ' .. el.t); out[i] = text(stringify(el)) end
  end
  return table.concat(out)
end

-- Blocks --------------------------------------------------------------------------------

--- The notes that were called since the last time, each as an `aside`. A note may call another, which follows it.
local function notes()
  local out = {}
  while #S.pending > 0 do
    local waiting = S.pending
    S.pending = {}
    for _, note in ipairs(waiting) do
      local look = S.look
      S.look = {}
      local sign = '<sup>' .. text(note.n) .. '</sup>' .. text(' ')
      local first, rest = note.content[1], note.content
      local body = ''
      if first and (first.t == 'Para' or first.t == 'Plain') then
        body = '<p>' .. sign .. inlines(first.content) .. '</p>'
        rest = pandoc.Blocks {}
        for i = 2, #note.content do rest[#rest + 1] = note.content[i] end
      else
        body = '<p>' .. sign .. '</p>'
      end
      -- What the note calls is written after it, and not inside it.
      local inner = S.pending
      S.pending = {}
      S.in_note = (S.in_note or 0) + 1
      local more = blocks(rest)
      S.in_note = S.in_note - 1
      for _, x in ipairs(S.pending) do inner[#inner + 1] = x end
      S.pending = inner
      out[#out + 1] = '<aside role="doc-footnote" id="' .. note.id .. '">' .. body .. (more ~= '' and '\n' .. more or '') .. '</aside>'
      S.look = look
    end
  end
  return #out > 0 and '\n' .. table.concat(out, '\n') or ''
end
--- Notes stand after the block that calls them; those of a note, after the note.
local function flushed() return (S.in_note or 0) > 0 and '' or notes() end

local Block = {}

function Block.Para(el)
  local inside = inlines(el.content)
  return (inside == '' and '' or '<p>' .. inside .. '</p>') .. flushed()
end

function Block.Header(el)
  local level = math.min(el.level, 6)
  local number = ''
  if S.numbered and not el.classes:includes 'unnumbered' then
    for i = 1, el.level do S.count[i] = S.count[i] or 0 end
    S.count[el.level] = S.count[el.level] + 1
    for i = #S.count, el.level + 1, -1 do S.count[i] = nil end
    number = table.concat(S.count, '.') .. ' '
  end
  local open = attributes(el)
  return '<h' .. level .. open .. '>' .. within('bold', true, function() return text(number) .. inlines(el.content) end) .. '</h' .. level .. '>' .. flushed()
end

function Block.CodeBlock(el)
  local lines = {}
  for line in (el.text .. '\n'):gmatch '(.-)\n' do lines[#lines + 1] = code_text(line) end
  -- A last line with nothing in it needs a `br` of its own, or it takes no place.
  return '<p' .. attributes(el, { 'code' }, 'ltr') .. '>' .. table.concat(lines, '<br>\n') .. (lines[#lines] == '' and '<br>' or '') .. '</p>'
end

function Block.LineBlock(el)
  local lines = {}
  for i, l in ipairs(el.content) do lines[i] = inlines(l) end
  return '<p>' .. table.concat(lines, '<br>\n') .. '</p>' .. flushed()
end

function Block.BlockQuote(el) return '<blockquote>\n' .. blocks(el.content) .. '\n</blockquote>' end
function Block.HorizontalRule() return '<p class="break">' .. text('* * *') .. '</p>' end

function Block.Div(el)
  if el.classes:includes 'page-break' and #el.content == 0 then return '<div class="page-break"></div>' end
  local open = attributes(el)
  local inside = blocks(el.content)
  if inside == '' and open == '' then return '' end
  return '<div' .. open .. '>\n' .. inside .. '\n</div>'
end

function Block.BulletList(el)
  drawn('• ')
  local items = {}
  for i, item in ipairs(el.content) do items[i] = '<li>' .. blocks(item, true) .. '</li>' end
  return '<ul>\n' .. table.concat(items, '\n') .. '\n</ul>'
end

local STYLES = { LowerRoman = 'lower-roman', UpperRoman = 'upper-roman', LowerAlpha = 'lower-alpha', UpperAlpha = 'upper-alpha' }
local SIGNS = { ['lower-roman'] = 'ivxlcdm', ['upper-roman'] = 'IVXLCDM', ['lower-alpha'] = 'abcdefghijklmnopqrstuvwxyz', ['upper-alpha'] = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ' }
function Block.OrderedList(el)
  local style = STYLES[el.style]
  if el.delimiter == 'OneParen' or el.delimiter == 'TwoParens' then warn('the number of a list is followed by a full stop, and not by a bracket') end
  drawn((SIGNS[style] or '0123456789') .. '. ')
  local items = {}
  for i, item in ipairs(el.content) do items[i] = '<li>' .. blocks(item, true) .. '</li>' end
  return '<ol' .. (el.start ~= 1 and ' start="' .. el.start .. '"' or '') .. (style and ' style="list-style-type: ' .. style .. '"' or '') .. '>\n' .. table.concat(items, '\n') .. '\n</ol>'
end

function Block.DefinitionList(el)
  local out = {}
  for _, item in ipairs(el.content) do
    out[#out + 1] = '<p class="term">' .. within('bold', true, function() return inlines(item[1]) end) .. '</p>' .. flushed()
    for _, d in ipairs(item[2]) do out[#out + 1] = '<div class="definition">\n' .. blocks(d) .. '\n</div>' end
  end
  return table.concat(out, '\n')
end

function Block.Figure(el)
  local open = attributes(el)
  local inside = blocks(el.content, true)
  local caption = el.caption.long and #el.caption.long > 0 and '\n<figcaption>' .. blocks(el.caption.long, true, true) .. '</figcaption>' or ''
  return '<figure' .. open .. '>' .. inside .. caption .. '</figure>' .. flushed()
end

local ALIGN = { AlignLeft = 'left', AlignRight = 'right', AlignCenter = 'center' }
function Block.Table(el)
  local out = { '<table' .. attributes(el) }
  -- Widths: shares of the line. With none, the columns are as wide as what is in them.
  local sum, all = 0, true
  for _, c in ipairs(el.colspecs) do if type(c[2]) == 'number' and c[2] > 0 then sum = sum + c[2] else all = false end end
  if sum > 0 then
    local whole = all and math.min(sum, 1) or 1
    out[1] = out[1] .. (' style="table-layout: fixed; width: %.4g%%"'):format(whole * 100)
  end
  out[1] = out[1] .. '>'
  local over = math.max(sum, all and 0 or 1)
  -- The caption goes first. Its notes go after the table, with none of a cell before them.
  local mine = {}
  if el.caption.long and #el.caption.long > 0 then
    out[#out + 1] = '<caption>' .. blocks(el.caption.long, true, true) .. '</caption>'
    mine, S.pending = S.pending, {}
  end
  if sum > 0 then
    local cols = {}
    for i, c in ipairs(el.colspecs) do cols[i] = type(c[2]) == 'number' and c[2] > 0 and ('<col style="width: %.4g%%">'):format(c[2] / over * 100) or '<col>' end
    out[#out + 1] = '<colgroup>' .. table.concat(cols) .. '</colgroup>'
  end
  -- `taken`: how many more rows each column is held by a cell from above.
  local function rows(list, head, heads)
    local lines, taken = {}, {}
    for _, row in ipairs(list) do
      local cells, col = {}, 1
      for _, cell in ipairs(row.cells) do
        while (taken[col] or 0) > 0 do taken[col] = taken[col] - 1; col = col + 1 end
        local th = head or col <= (heads or 0)
        local tag, align = th and 'th' or 'td', ALIGN[cell.alignment] or ALIGN[(el.colspecs[col] or {})[1]]
        for k = col, col + cell.col_span - 1 do taken[k] = cell.row_span - 1 end
        col = col + cell.col_span
        cells[#cells + 1] = '<' .. tag .. (cell.col_span > 1 and ' colspan="' .. cell.col_span .. '"' or '') .. (cell.row_span > 1 and ' rowspan="' .. cell.row_span .. '"' or '')
          .. (align and ' style="text-align: ' .. align .. '"' or '') .. '>' .. within('bold', th, function() return blocks(cell.contents, true) end) .. '</' .. tag .. '>'
      end
      while (taken[col] or 0) > 0 do taken[col] = taken[col] - 1; col = col + 1 end
      lines[#lines + 1] = '<tr>' .. table.concat(cells) .. '</tr>'
    end
    return table.concat(lines, '\n')
  end
  if #el.head.rows > 0 then out[#out + 1] = '<thead>\n' .. rows(el.head.rows, true) .. '\n</thead>' end
  for _, body in ipairs(el.bodies) do
    local head, inside = rows(body.head, true), rows(body.body, false, body.row_head_columns)
    if head .. inside ~= '' then out[#out + 1] = '<tbody>\n' .. head .. (head ~= '' and inside ~= '' and '\n' or '') .. inside .. '\n</tbody>' end
  end
  if #el.foot.rows > 0 then out[#out + 1] = '<tfoot>\n' .. rows(el.foot.rows, false) .. '\n</tfoot>' end
  for i = #mine, 1, -1 do table.insert(S.pending, 1, mine[i]) end
  return table.concat(out, '\n') .. '\n</table>' .. flushed()
end

function Block.RawBlock(el)
  if el.format == 'pagehtml' then return el.text end
  if (el.format == 'tex' or el.format == 'latex') and el.text:match '^%s*\\%a+%s*$' and ({ newpage = true, clearpage = true, cleardoublepage = true, pagebreak = true })[el.text:match '\\(%a+)'] then return '<div class="page-break"></div>' end
  if el.format:match '^html' then
    local plain = el.text:gsub('<!%-%-.-%-%->', '')
    if not plain:find '%S' then return '' end
    -- Whole HTML is read as a document is, so that only what the core has comes out of it.
    local ok, doc = pcall(pandoc.read, plain, 'html')
    if ok and stringify(doc) ~= '' then return blocks(doc.blocks) end
  end
  warn('raw ' .. el.format .. ' is left out: ' .. el.text:gsub('%s+', ' '):sub(1, 60))
  return ''
end

--- `tight`: in an item, a cell or a caption, where text stands with no paragraph around it. `held`: its notes wait for the caller.
function blocks(list, tight, held)
  local out, plain = {}, false
  if held then S.in_note = (S.in_note or 0) + 1 end
  for _, el in ipairs(list) do
    local s
    if el.t == 'Plain' then
      -- Two texts with no paragraph between them would become one.
      s = (tight and not plain) and inlines(el.content) .. flushed() or Block.Para(el)
      plain = true
    else
      plain = false
      local f = Block[el.t]
      if f then s = f(el) else warn('an unknown kind of block: ' .. el.t); s = '<p>' .. text(stringify(el)) .. '</p>' end
    end
    if s ~= '' then out[#out + 1] = s end
  end
  if held then S.in_note = S.in_note - 1 end
  return table.concat(out, '\n')
end

-- Fonts ---------------------------------------------------------------------------------

--- What a TrueType file says of itself: what it covers, its weight and style, and whether it may be embedded. Or nil and why not.
local function read_font(data)
  local tag = data:sub(1, 4)
  if tag == 'wOFF' or tag == 'wOF2' then return nil, 'is a font for the web, and this writer reads only TrueType (.ttf)' end
  if tag ~= '\0\1\0\0' and tag ~= 'true' then return nil, 'is not a TrueType font (.ttf)' end
  local tables = {}
  for i = 0, (string.unpack('>I2', data, 5)) - 1 do
    local name, _, at = string.unpack('>c4I4I4', data, 13 + 16 * i)
    tables[name] = at + 1
  end
  if tables.fvar then return nil, 'is a variable font. Give a file for each weight' end
  local os2, cmap = tables['OS/2'], tables.cmap
  if not os2 or not cmap then return nil, 'does not say whether it may be embedded' end
  local version, _, weight, _, fstype = string.unpack('>I2i2I2I2I2', data, os2)
  if version < 2 then fstype = fstype & 0xf end
  local uses = fstype & 0xe
  if fstype & ~0x30e ~= 0 then return nil, 'does not say clearly whether it may be embedded' end
  if version >= 3 and uses & (uses - 1) ~= 0 then return nil, 'contradicts itself on whether it may be embedded' end
  if fstype & 0x200 ~= 0 or (uses ~= 0 and uses & 8 == 0) then return nil, 'may not be embedded in a document that can be edited, by what it says itself' end
  local selection = string.unpack('>I2', data, os2 + 62)
  local covers, best = {}, nil
  for i = 0, (string.unpack('>I2', data, cmap + 2)) - 1 do
    local platform, encoding, offset = string.unpack('>I2I2I4', data, cmap + 4 + 8 * i)
    local at = cmap + offset
    local format = string.unpack('>I2', data, at)
    if (platform == 0 or (platform == 3 and (encoding == 1 or encoding == 10))) and (format == 12 or (format == 4 and not (best and best.format == 12))) then best = { at = at, format = format } end
  end
  if not best then return nil, 'has no table of Unicode characters' end
  if best.format == 12 then
    for i = 0, (string.unpack('>I4', data, best.at + 12)) - 1 do
      local from, to, glyph = string.unpack('>I4I4I4', data, best.at + 16 + 12 * i)
      for c = from, math.min(to, 0x10ffff) do if glyph + c - from ~= 0 then covers[c] = true end end
    end
  else
    local n = string.unpack('>I2', data, best.at + 6) // 2
    local ends = best.at + 14
    local starts = ends + 2 * n + 2
    local deltas, offsets = starts + 2 * n, starts + 4 * n
    for i = 0, n - 1 do
      local to, from = string.unpack('>I2', data, ends + 2 * i), string.unpack('>I2', data, starts + 2 * i)
      local delta, place = string.unpack('>I2', data, deltas + 2 * i), offsets + 2 * i
      local offset = string.unpack('>I2', data, place)
      for c = from, math.min(to, 0xfffe) do
        local glyph = c
        if offset ~= 0 then
          local p = place + offset + 2 * (c - from)
          glyph = p + 1 <= #data and string.unpack('>I2', data, p) or 0
        end
        if (offset == 0 or glyph ~= 0) and (glyph + delta) & 0xffff ~= 0 then covers[c] = true end
      end
    end
  end
  return { covers = covers, weight = math.max(100, math.min(900, (weight + 50) // 100 * 100)), italic = selection & 0x201 ~= 0 }
end

local function has(face, cp)
  local c = face.covers
  return c[cp] or (cp == 0x2011 and c[0x2010]) or (((cp >= 0x2000 and cp <= 0x200a) or cp == 0x202f or cp == 0x205f) and c[0x20])
end

--- The faces that a paginator takes in a family for a look, by the rule font-choice of the core.
local function chosen(faces, bold, italic)
  local style = {}
  for _, f in ipairs(faces) do if f.italic == italic then style[#style + 1] = f end end
  if #style == 0 then style = faces end
  local want, best = bold and 700 or 400, nil
  for _, f in ipairs(style) do
    local d, was = math.abs(f.weight - want), best and math.abs(best - want)
    if not best or d < was or (d == was and (want <= 500) == (f.weight < best)) then best = f.weight end
  end
  local out = {}
  for _, f in ipairs(style) do if f.weight == best then out[#out + 1] = f end end
  return out
end

--- The `@font-face` rules, or nothing at all: in a file with a font, the fonts have to cover every character.
local function fonts(list)
  local families = { Body = {}, Code = {} }
  for _, item in ipairs(list) do
    local file, use = stringify(ptype(item) == 'table' and item.file or item), ptype(item) == 'table' and item.use and stringify(item.use) or 'text'
    local found, _, data = pcall(pandoc.mediabag.fetch, file)
    local ok, face, why = true, nil, 'was not found'
    if found and data then ok, face, why = pcall(read_font, data); if not ok then face, why = nil, 'could not be read' end end
    if not face then warn('no font is put in the file: ' .. file .. ' ' .. why); return nil end
    face.data = data
    local family = families[use == 'code' and 'Code' or 'Body']
    family[#family + 1] = face
  end
  if #families.Body == 0 then warn('no font is put in the file: there is one for code, and none for the text'); return nil end
  local missing, count = {}, 0
  for key, set in pairs(S.used) do
    local bold, italic = key:find 'b' ~= nil, key:find 'i' ~= nil
    local faces = {}
    if key:find 'c' and #families.Code > 0 then for _, f in ipairs(chosen(families.Code, bold, italic)) do faces[#faces + 1] = f end end
    for _, f in ipairs(chosen(families.Body, bold, italic)) do faces[#faces + 1] = f end
    for cp in pairs(set) do
      local there = false
      for _, f in ipairs(faces) do if has(f, cp) then there = true; break end end
      if not there and not missing[cp] then missing[cp] = true; count = count + 1 end
    end
  end
  if count > 0 then
    local all, said = {}, {}
    for cp in pairs(missing) do all[#all + 1] = cp end
    table.sort(all)
    for i = 1, math.min(#all, 20) do said[i] = ('U+%04X'):format(all[i]) end
    warn('no font is put in the file: ' .. count .. ' characters are in none of the fonts given, in the weight and style they are written in: ' .. table.concat(said, ' ') .. (#all > 20 and ' …' or ''))
    return nil
  end
  local css = {}
  for _, name in ipairs { 'Body', 'Code' } do
    for _, f in ipairs(families[name]) do
      css[#css + 1] = '@font-face { font-family: ' .. name .. '; font-weight: ' .. f.weight .. '; font-style: ' .. (f.italic and 'italic' or 'normal') .. '; src: url(' .. pandoc.mediabag.make_data_uri('font/ttf', f.data) .. ') format("truetype"); }'
    end
  end
  return table.concat(css, '\n'), #families.Code > 0
end

-- The file ------------------------------------------------------------------------------

local SIZES = { a3 = 'A3', a4 = 'A4', a5 = 'A5', a6 = 'A6', b5 = 'B5', letter = 'letter' }

local function contents(list, depth, title)
  local out = {}
  local n = 0
  list:walk {
    Header = function(h)
      if h.level > depth or h.classes:includes 'unlisted' then return end
      n = n + 1
      local words = h.content:walk { Note = function() return {} end, Link = function(l) return l.content end, Span = function(s) return s.content end, Image = function(i) return i.caption end }
      out[#out + 1] = '<p class="toc" style="margin-inline-start: ' .. (h.level - 1) * 1.5 .. 'em"><a href="#' .. escape(h.identifier) .. '">' .. text((S.toc_numbers[n] or '')) .. inlines(words) .. '</a>' .. text(', ')
        .. '<a href="#' .. escape(h.identifier) .. '" style="content: target-counter(attr(href url), page)">' .. text('?') .. '</a></p>'
    end,
  }
  if #out == 0 then return '' end
  S.references = true
  drawn('0123456789')
  return '<nav>\n' .. (title and '<p class="toc-title">' .. within('bold', true, function() return text(title) end) .. '</p>\n' or '') .. table.concat(out, '\n') .. '\n</nav>\n'
end

function Writer(doc, opts)
  S = { warned = {}, used = {}, look = {}, ids = {}, targets = {}, pending = {}, notes = 0, count = {}, toc_numbers = {}, numbered = opts.number_sections, dir = 'ltr' }
  local meta, vars = doc.meta, opts.variables
  --- A setting: from -V, or from the document.
  local function set(name)
    local v = vars[name]
    if v == nil then v = meta[name] end
    if v == nil or v == false then return nil end
    if v == true then return 'true' end
    v = ptype(v) == 'Doc' and pandoc.layout.render(v) or stringify(v)
    return v ~= '' and v or nil
  end

  local lang = set 'lang'
  if not lang then warn('the document does not say its language, so it is written as unknown. Give one: -M lang=en'); lang = 'und' end
  local dir = set 'dir'
  S.dir = (dir == 'rtl' or dir == 'ltr') and dir or direction_of(lang)

  -- Names of places, before anything is written, so that a link knows whether its place is there.
  local function name(el) if el.identifier and el.identifier ~= '' and not el.identifier:find '%s' then S.targets[el.identifier] = true end end
  doc.blocks:walk { Block = name, Inline = name }
  local h = 0
  doc.blocks = doc.blocks:walk { Header = function(el)
    if el.identifier ~= '' then return end
    repeat h = h + 1 until not S.targets['section-' .. h]
    el.identifier = 'section-' .. h
    S.targets[el.identifier] = true
    return el
  end }

  -- The numbers of headings, for the contents, which stand before them.
  if opts.number_sections then
    local count = {}
    doc.blocks:walk { Header = function(el)
      local said = ''
      if not el.classes:includes 'unnumbered' then
        for i = 1, el.level do count[i] = count[i] or 0 end
        count[el.level] = count[el.level] + 1
        for i = #count, el.level + 1, -1 do count[i] = nil end
        said = table.concat(count, '.') .. ' '
      end
      if el.level <= opts.toc_depth and not el.classes:includes 'unlisted' then S.toc_numbers[#S.toc_numbers + 1] = said end
    end }
  end

  -- The title of the document.
  local front = {}
  local function line(tag, class, value)
    if value == nil then return end
    if ptype(value) == 'List' then for _, v in ipairs(value) do line(tag, class, v) end; return end
    if ptype(value) == 'table' then value = value.name or stringify(value) end
    if ptype(value) == 'Blocks' then value = pandoc.utils.blocks_to_inlines(value) end
    local inside = within('bold', tag == 'h1', function() return ptype(value) == 'Inlines' and inlines(value) or text(stringify(value)) end)
    if inside ~= '' then front[#front + 1] = '<' .. tag .. ' class="' .. class .. '">' .. inside .. '</' .. tag .. '>' .. flushed() end
  end
  line('h1', 'title', meta.title); line('p', 'subtitle', meta.subtitle); line('p', 'author', meta.author); line('p', 'date', meta.date)
  if meta.abstract then
    local a = meta.abstract
    front[#front + 1] = '<div class="abstract">\n' .. (ptype(a) == 'Blocks' and blocks(a) or '<p>' .. (ptype(a) == 'Inlines' and inlines(a) or text(stringify(a))) .. '</p>' .. flushed()) .. '\n</div>'
  end

  local toc = opts.table_of_contents and contents(doc.blocks, opts.toc_depth, set 'toc-title') or ''
  local body = blocks(doc.blocks)

  -- The page.
  local paper = (set 'papersize' or 'a4'):lower():gsub('paper$', '')
  local size = SIZES[paper]
  if not size then
    local w, t = paper:match '^(%S+)%s+(%S+)$'
    size = w and length(w) and length(t) and length(w) .. ' ' .. length(t)
    if not size then warn('the core has no paper named ' .. paper .. ', and the page is A4. Two lengths may be given: -M papersize="120mm 190mm"'); size = 'A4' end
  end
  local margins = {}
  for part in (set 'margin' or '20mm'):gmatch '%S+' do margins[#margins + 1] = length(part) or false end
  local whole = #margins >= 1 and #margins <= 4
  for _, m in ipairs(margins) do if not m then whole = false end end
  if not whole then warn('the margin of the page is not one to four lengths, and is 20mm'); margins = { '20mm' } end
  local page = '@page { size: ' .. size .. '; margin: ' .. table.concat(margins, ' ') .. ';'
  for _, side in ipairs { 'top', 'right', 'bottom', 'left' } do
    local v = set('margin-' .. side)
    if v then if length(v) then page = page .. ' margin-' .. side .. ': ' .. length(v) .. ';' else warn('margin-' .. side .. ' is not a length: ' .. v) end end
  end
  local numbers = meta['page-numbers'] ~= false and set 'page-numbers' ~= 'false'
  if numbers then drawn('0123456789'); page = page .. ' @bottom-center { content: counter(page); }' end
  page = page .. ' }'

  local fontsize, stretch = set 'fontsize', set 'linestretch'
  if fontsize and not length(fontsize, 'pt') then warn('fontsize is not a length: ' .. fontsize); fontsize = nil end
  if stretch and not (tonumber(stretch) and tonumber(stretch) > 0) then warn('linestretch is not a number: ' .. stretch); stretch = nil end

  local faces, code_font
  if meta.fonts then faces, code_font = fonts(ptype(meta.fonts) == 'List' and meta.fonts or { meta.fonts })
  else warn('the file has no fonts in it, so its lines may end in other places on another computer. README.md says how to give them') end

  local css = { faces or false,
    'html { ' .. (faces and 'font-family: Body; ' or '') .. 'font-size: ' .. (length(fontsize or '11pt', 'pt')) .. '; line-height: ' .. (stretch or '1.4') .. '; font-kerning: none; }',
    'body { margin: 0; }',
    'img { max-width: 100%; }',
    page,
    'h1, h2, h3, h4, h5, h6 { line-height: 1.25; margin: 1.2em 0 0.5em; break-after: avoid; }',
    opts.top_level_division == 'top-level-chapter' and 'h1 { break-before: page; }\nh1.title { break-before: auto; }' or false,
    'p { margin: 0 0 0.6em; }',
    'strong { font-weight: 700; }',
    'sup, sub { font-size: 0.7em; line-height: 0; }',
    'a[role="doc-noteref"] { unicode-bidi: isolate; }',
    'blockquote { margin: 0.6em 2em; }',
    'ul, ol { margin: 0 0 0.6em; }',
    'figure { margin: 1em 0; text-align: center; break-inside: avoid; }',
    'figcaption, caption { font-size: 0.9em; margin: 0.4em 0; }',
    'table { border-collapse: collapse; margin: 0.6em auto 1em; }',
    'th, td { padding: 0.25em 0.6em; border-bottom: 0.5pt solid #999; text-align: start; vertical-align: top; }',
    'aside { font-size: 0.85em; }',
    '.title, .subtitle, .author, .date { text-align: center; }',
    '.title { font-size: 1.9em; }',
    '.subtitle { font-size: 1.25em; }',
    '.abstract { margin: 1.5em 2em; }',
    '.code { ' .. (faces and (code_font and 'font-family: Code, Body; ' or '') or 'font-family: monospace; ') .. 'font-size: 0.85em; }',
    'p.code { background-color: #f3f3f3; padding: 0.6em 0.8em; margin: 0 0 1em; }',
    '.math { font-style: italic; }',
    '.break { text-align: center; margin: 1em 0; }',
    '.term { font-weight: 700; margin: 0; break-after: avoid; }',
    '.definition { margin-inline-start: 2em; }',
    '.toc-title { font-weight: 700; font-size: 1.3em; }',
    '.toc { margin: 0 0 0.2em; }',
    '.page-break { break-before: page; }',
  }
  local out = {}
  for _, rule in ipairs(css) do if rule then out[#out + 1] = rule end end
  local sheets = vars.css or meta.css
  if sheets then
    for _, sheet in ipairs((ptype(sheets) == 'List' or ptype(sheets) == 'table') and sheets or { sheets }) do
      local file = ptype(sheet) == 'Doc' and pandoc.layout.render(sheet) or stringify(sheet)
      local found, _, data = pcall(pandoc.mediabag.fetch, file)
      if not found or not data then warn('the style sheet ' .. file .. ' was not found')
      elseif data:lower():find('</style', 1, true) then warn('the style sheet ' .. file .. ' has an end of a style element in it, and is left out')
      else out[#out + 1] = (data:gsub('\r\n?', '\n'):gsub('%s+$', '')); warn('the style sheet ' .. file .. ' is put in as it is. The core has a closed list of CSS, so check the file') end
    end
  end
  for _, name in ipairs { 'header-includes', 'include-before', 'include-after' } do if vars[name] or meta[name] then warn(name .. ' is left out') end end
  if S.references then warn('the numbers of pages in references are written as "?", since Pandoc does not make pages. A program that does will show them') end

  local title = set 'title-meta' or set 'pagetitle' or (meta.title and stringify(meta.title))
  if not title or title == '' then
    for _, b in ipairs(doc.blocks) do if b.t == 'Header' then title = stringify(b.content); break end end
  end
  if not title or title == '' then warn('the document has no title. Give one: -M title="…"') end

  return '<!DOCTYPE html>\n<html lang="' .. escape(lang) .. '"' .. (S.dir == 'rtl' and ' dir="rtl"' or '') .. '>\n<head>\n<meta charset="utf-8">\n<meta name="pagehtml" content="1">\n'
    .. (title and title ~= '' and '<title>' .. escape(title) .. '</title>\n' or '') .. '<style>\n' .. table.concat(out, '\n') .. '\n</style>\n</head>\n<body>\n'
    .. (#front > 0 and table.concat(front, '\n') .. '\n' or '') .. toc .. body .. '\n</body>\n</html>\n'
end

--- The file is always whole, so -s changes nothing.
function Template() return '$body$' end
