// Prints receipt HTML through a hidden frame, so the till page itself is never what prints.
// With Edge started with --kiosk-printing the print goes straight to the default printer.
const CSS = (width) => `
  @page { size: ${width}mm auto; margin: 0; }
  * { box-sizing: border-box; }
  body { margin: 0; padding: 2mm 3mm; width: ${width}mm; font: 11px/1.35 ui-monospace, Menlo, Consolas, monospace; color: #000; }
  h1 { font-size: 13px; text-align: center; margin: 0 0 1mm; }
  p { margin: 0; }
  .c { text-align: center; }
  .r { text-align: right; }
  .row { display: flex; justify-content: space-between; gap: 2mm; }
  .b { font-weight: 700; }
  .big { font-size: 14px; font-weight: 700; }
  hr { border: 0; border-top: 1px dashed #000; margin: 1.5mm 0; }
`

export function printHtml(body, width = 80) {
  return new Promise((resolve) => {
    const frame = document.createElement('iframe')
    frame.style.cssText = 'position:fixed;width:0;height:0;border:0;right:0;bottom:0'
    frame.srcdoc = `<!doctype html><html><head><meta charset="utf-8"><style>${CSS(width)}</style></head><body>${body}</body></html>`
    frame.onload = () => {
      const w = frame.contentWindow
      w.onafterprint = () => {
        frame.remove()
        resolve()
      }
      w.focus()
      w.print()
      // Some browsers never fire afterprint for kiosk printing.
      setTimeout(() => frame.isConnected && (frame.remove(), resolve()), 60_000)
    }
    document.body.appendChild(frame)
  })
}

export const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`)
