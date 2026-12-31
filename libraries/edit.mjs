import {readFile, writeFile} from 'node:fs/promises'
import {open, check} from '@pagehtml/document'
import {embed} from '@pagehtml/renderer'
const file = open(await readFile('letter.page.html'))
const line = file.paragraphs.find(p => p.text.includes('3 April'))
file.replace(line.id, '3 April', '4 April')
const result = embed(file.save())
const report = check(result, {sealed:true})
if (!report.valid) throw new Error(JSON.stringify(report.findings))
await writeFile('edited.page.html', result)
