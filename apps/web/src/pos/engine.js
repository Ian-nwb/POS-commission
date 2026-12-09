// The pricing engine (apps/posengine) compiled to WebAssembly: the same code the server uses to
// re-check every sale, so register and server always agree on totals.
let loading

export function loadEngine() {
  loading ??= (async () => {
    // wasm_exec.js is Go's loader; it defines globalThis.Go.
    await import(/* @vite-ignore */ `${location.origin}/wasm_exec.js`)
    const go = new globalThis.Go()
    const { instance } = await WebAssembly.instantiateStreaming(fetch('/posengine.wasm'), go.importObject)
    go.run(instance) // main registers globalThis.posengine synchronously, then blocks forever
    return globalThis.posengine
  })()
  loading.catch(() => (loading = undefined))
  return loading
}

async function call(fn, input) {
  const engine = await loadEngine()
  const res = JSON.parse(engine[fn](JSON.stringify(input)))
  if (res.error) throw Object.assign(new Error(res.error.message), { field: res.error.field })
  return res.ok
}

export const compute = (input) => call('compute', input)
export const tender = async (total, payments) => (await call('tender', { total, payments })).change
export const refundShare = async (amount, soldQty, returnedBefore, qty) =>
  (await call('refund', { amount, sold_qty: soldQty, returned_before: returnedBefore, qty })).amount
