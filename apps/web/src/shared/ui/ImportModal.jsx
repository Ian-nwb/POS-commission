import { useId, useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { Button } from './Button'
import { Modal } from './Overlay'
import { ErrorNote } from './Page'

/**
 * ImportModal uploads a CSV to path. The API answers { errors: [{line, message}], ... };
 * when errors is empty the import was saved and summary(result) describes it.
 */
export function ImportModal({ title, path, help, summary, onDone, onClose }) {
  const id = useId()
  const [file, setFile] = useState(null)
  const m = useMutation({
    mutationFn: () => {
      const body = new FormData()
      body.append('file', file)
      return api(path, { method: 'POST', body })
    },
    onSuccess: (res) => res.errors.length === 0 && onDone?.(res),
  })
  const res = m.data
  const saved = res && res.errors.length === 0

  return (
    <Modal
      open
      title={title}
      onClose={onClose}
      footer={
        saved ? (
          <Button variant="primary" onClick={onClose}>Done</Button>
        ) : (
          <>
            <Button onClick={onClose}>Cancel</Button>
            <Button variant="primary" disabled={!file} loading={m.isPending} onClick={() => m.mutate()}>Import file</Button>
          </>
        )
      }
    >
      {saved ? (
        <p className="text-sm">{summary(res)}</p>
      ) : (
        <div className="flex flex-col gap-3">
          <div className="text-sm text-ink-secondary">{help}</div>
          <div className="flex flex-col gap-1.5">
            <label htmlFor={id} className="text-[13px] font-medium text-ink-secondary">CSV file</label>
            <input
              id={id}
              type="file"
              accept=".csv,text/csv"
              onChange={(e) => {
                setFile(e.target.files?.[0] ?? null)
                m.reset()
              }}
              className="text-sm file:mr-3 file:h-8 file:rounded-sm file:border file:border-border-strong file:bg-surface file:px-3 file:text-sm file:text-ink"
            />
          </div>
          <ErrorNote error={m.error && (m.error.fields?.file ? new Error(m.error.fields.file) : m.error)} />
          {res && res.errors.length > 0 && (
            <div className="flex flex-col gap-2">
              <p className="text-sm text-danger">Nothing was imported. Fix these rows and upload the file again.</p>
              <div className="max-h-64 overflow-y-auto rounded-sm border border-border">
                <table className="w-full text-sm">
                  <thead className="bg-surface-muted text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
                    <tr>
                      <th className="h-8 w-16 px-3">Line</th>
                      <th className="px-3">Problem</th>
                    </tr>
                  </thead>
                  <tbody>
                    {res.errors.map((e, i) => (
                      <tr key={i} className="border-t border-border">
                        <td className="tabular h-8 px-3">{e.line}</td>
                        <td className="px-3">{e.message}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}
        </div>
      )}
    </Modal>
  )
}
