// Generates the Windows application icon. Run in the desktop directory:
//
//   node icon/icon.mjs
//
// Each size is drawn as SVG, rendered by headless Microsoft Edge, packed into
// icon/icon.ico and compiled by MinGW windres into rsrc_windows_amd64.syso,
// which go build links automatically. EDGE_PATH and WINDRES override the tools.
import { execFileSync } from 'node:child_process'
import { copyFileSync, existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const icoPath = path.join(here, 'icon.ico')
const sysoPath = path.join(here, '..', 'rsrc_windows_amd64.syso')
const SIZES = [16, 20, 24, 32, 40, 48, 64, 256]

// tile: margin and corner radius. db: centre x, ellipse radii a/b, top face centre t,
// lower arcs of the two bands m/u, gap g. page: box, folded corner f, corner radius r,
// cut-out k around the page, line width lw, lines as [x1, x2, y].
// The master is a 256 px canvas on a 4 px grid, so the 64 px copy stays sharp.
const master = {
  tile: { pad: 16, r: 60 },
  db: { cx: 102, a: 54, b: 20, t: 72, m: 124, u: 176, g: 8 },
  page: { x: 132, y: 108, w: 76, h: 96, f: 24, r: 8, k: 8, lw: 8, cap: 'round',
          lines: [[148, 192, 144], [148, 180, 164], [148, 188, 184]] },
}

// Smaller sizes are fitted to the pixel grid by hand. Up to 32 px the page is left out.
const fitted = {
  16: { tile: { pad: 1, r: 3.5 }, db: { cx: 8, a: 4, b: 2, t: 5, m: 8, u: 11, g: 1 } },
  20: { tile: { pad: 1, r: 5 }, db: { cx: 10, a: 5, b: 2, t: 6, m: 10, u: 14, g: 1 } },
  24: { tile: { pad: 1, r: 6 }, db: { cx: 12, a: 6, b: 2, t: 6, m: 12, u: 18, g: 1 } },
  // At 100 % scaling Wails gives the window only this image, and Windows halves it
  // for the title bar without smoothing, so the gaps are 2 px wide.
  32: { tile: { pad: 2, r: 7.5 }, db: { cx: 16, a: 8, b: 3, t: 9, m: 16, u: 23, g: 2 } },
  40: { tile: { pad: 2, r: 9.5 }, db: { cx: 15.5, a: 8.5, b: 3, t: 11, m: 19, u: 28, g: 1 },
        page: { x: 21, y: 17, w: 12, h: 15, f: 4, r: 1, k: 1, lw: 2, cap: 'round',
                lines: [[24, 30, 24], [24, 28, 28]] } },
  48: { tile: { pad: 3, r: 11 }, db: { cx: 19, a: 10, b: 3.5, t: 13.5, m: 23.5, u: 33.5, g: 2 },
        page: { x: 25, y: 20, w: 14, h: 18, f: 4, r: 1.5, k: 2, lw: 2, cap: 'round',
                lines: [[28, 36, 26], [28, 34, 30], [28, 35, 34]] } },
}

function artwork(size) {
  if (fitted[size]) return { size, ...fitted[size] }
  const k = size / 256
  const scale = o => Object.fromEntries(Object.entries(o).map(([key, v]) =>
    [key, Array.isArray(v) ? v.map(l => l.map(x => x * k)) : typeof v === 'number' ? v * k : v]))
  return { size, tile: scale(master.tile), db: scale(master.db), page: scale(master.page) }
}

const n = v => +v.toFixed(3)

// One band of the database: vertical sides closed by two lower half-ellipses.
function band({ cx, a, b }, y0, y1) {
  return `M${n(cx - a)} ${n(y0)}V${n(y1)}A${n(a)} ${n(b)} 0 0 0 ${n(cx + a)} ${n(y1)}` +
    `V${n(y0)}A${n(a)} ${n(b)} 0 0 1 ${n(cx - a)} ${n(y0)}Z`
}

function pagePath({ x, y, w, h, f, r }) {
  return `M${n(x + r)} ${n(y)}H${n(x + w - f)}L${n(x + w)} ${n(y + f)}V${n(y + h - r)}` +
    `A${n(r)} ${n(r)} 0 0 1 ${n(x + w - r)} ${n(y + h)}H${n(x + r)}A${n(r)} ${n(r)} 0 0 1 ${n(x)} ${n(y + h - r)}` +
    `V${n(y + r)}A${n(r)} ${n(r)} 0 0 1 ${n(x + r)} ${n(y)}Z`
}

function svg({ size, tile, db, page }) {
  const t0 = tile.pad, ts = size - 2 * tile.pad
  // Header brand mark in style.css: linear-gradient(140deg, #4087fc, #1d49bc).
  const g = [t0 + 0.047 * ts, t0 - 0.04 * ts, t0 + 0.953 * ts, t0 + 1.04 * ts].map(n)
  const out = [
    `<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 ${size} ${size}">`,
    `<defs><linearGradient id="bg" gradientUnits="userSpaceOnUse" x1="${g[0]}" y1="${g[1]}" x2="${g[2]}" y2="${g[3]}">` +
      `<stop offset="0" stop-color="#4087fc"/><stop offset="1" stop-color="#1d49bc"/></linearGradient>`,
  ]
  if (page) {
    out.push(`<mask id="cut" maskUnits="userSpaceOnUse" x="0" y="0" width="${size}" height="${size}">` +
      `<rect width="${size}" height="${size}" fill="#fff"/>` +
      `<path d="${pagePath(page)}" stroke="#000" stroke-width="${n(2 * page.k)}" stroke-linejoin="round"/></mask>`)
  }
  out.push(`</defs>`,
    `<rect x="${n(t0)}" y="${n(t0)}" width="${n(ts)}" height="${n(ts)}" rx="${n(tile.r)}" fill="url(#bg)"/>`,
    `<g fill="#fff"${page ? ' mask="url(#cut)"' : ''}>` +
      `<ellipse cx="${n(db.cx)}" cy="${n(db.t)}" rx="${n(db.a)}" ry="${n(db.b)}"/>` +
      `<path d="${band(db, db.t + db.g, db.m)}"/><path d="${band(db, db.m + db.g, db.u)}"/></g>`)
  if (page) {
    const { x, y, w, f } = page
    const rr = Math.min(page.r, f / 3)
    out.push(`<path d="${pagePath(page)}" fill="#fff"/>`,
      `<path d="M${n(x + w - f)} ${n(y)}V${n(y + f - rr)}A${n(rr)} ${n(rr)} 0 0 0 ${n(x + w - f + rr)} ${n(y + f)}H${n(x + w)}Z" fill="#b9cdf6"/>`,
      `<path d="${page.lines.map(([x1, x2, ly]) => `M${n(x1)} ${n(ly)}H${n(x2)}`).join('')}" ` +
        `stroke="#2359cc" stroke-width="${n(page.lw)}" stroke-linecap="${page.cap}" fill="none"/>`)
  }
  out.push(`</svg>`, ``)
  return out.join('\n')
}

function findEdge() {
  const found = [process.env.EDGE_PATH,
    'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',
    'C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe'].filter(Boolean).find(p => existsSync(p))
  if (!found) throw new Error('Microsoft Edge not found. Set EDGE_PATH to msedge.exe or chrome.exe.')
  return found
}

// windres finds its own gcc preprocessor only when started by full path;
// otherwise it runs whichever gcc comes first on PATH.
function findWindres() {
  const name = process.env.WINDRES || 'windres'
  if (path.isAbsolute(name)) return name
  const file = name.toLowerCase().endsWith('.exe') ? name : `${name}.exe`
  for (const dir of (process.env.PATH || '').split(path.delimiter)) {
    const p = path.join(dir.replace(/"/g, ''), file)
    if (dir && existsSync(p)) return p
  }
  throw new Error(`${file} not found on PATH. Install MinGW binutils or set WINDRES.`)
}

function render(edge, work, size) {
  const src = path.join(work, `icon-${size}.svg`), png = path.join(work, `icon-${size}.png`)
  writeFileSync(src, svg(artwork(size)))
  execFileSync(edge, ['--headless', '--disable-gpu', '--no-first-run', '--hide-scrollbars',
    '--force-device-scale-factor=1', '--force-color-profile=srgb', '--default-background-color=00000000',
    `--window-size=${size},${size}`, `--user-data-dir=${path.join(work, 'profile')}`,
    `--screenshot=${png}`, pathToFileURL(src).href], { stdio: 'ignore' })
  const data = readFileSync(png)
  // IHDR: width, height, bit depth 8, colour type 6 (RGBA).
  if (data.readUInt32BE(16) !== size || data.readUInt32BE(20) !== size || data[24] !== 8 || data[25] !== 6) {
    throw new Error(`unexpected screenshot format for ${size} px`)
  }
  return data
}

// ICO with PNG-compressed images, supported since Windows Vista.
function ico(images) {
  const head = Buffer.alloc(6 + 16 * images.length)
  head.writeUInt16LE(1, 2)
  head.writeUInt16LE(images.length, 4)
  let offset = head.length
  images.forEach(({ size, data }, i) => {
    const e = 6 + 16 * i
    head[e] = head[e + 1] = size & 0xff // 256 is written as 0
    head.writeUInt16LE(1, e + 4)
    head.writeUInt16LE(32, e + 6)
    head.writeUInt32LE(data.length, e + 8)
    head.writeUInt32LE(offset, e + 12)
    offset += data.length
  })
  return Buffer.concat([head, ...images.map(i => i.data)])
}

const edge = findEdge(), windres = findWindres()
const work = mkdtempSync(path.join(tmpdir(), 'fms-icon-'))
try {
  writeFileSync(icoPath, ico(SIZES.map(size => ({ size, data: render(edge, work, size) }))))
  console.log(`wrote ${icoPath}`)
  // Wails loads the window icon from resource ID 3 (winc.AppIconID).
  copyFileSync(icoPath, path.join(work, 'icon.ico'))
  writeFileSync(path.join(work, 'icon.rc'), '3 ICON "icon.ico"\n')
  execFileSync(windres, ['-i', 'icon.rc', '-O', 'coff', '-F', 'pe-x86-64', '-o', 'icon.syso'],
    { cwd: work, stdio: 'inherit' })
  copyFileSync(path.join(work, 'icon.syso'), sysoPath)
  console.log(`wrote ${sysoPath}`)
} finally {
  rmSync(work, { recursive: true, force: true, maxRetries: 5 })
}
