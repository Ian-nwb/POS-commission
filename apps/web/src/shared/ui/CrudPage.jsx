import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { api } from '@/shared/api/client'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortRows } from '@/shared/ui/DataTable'
import { Drawer } from '@/shared/ui/Overlay'
import { ErrorNote, PageHeader, Toolbar } from '@/shared/ui/Page'

/**
 * CrudPage lists a small settings collection and edits it in a drawer.
 * Form receives { value, set, errors, isNew, ...formProps } and renders the fields.
 */
export function CrudPage({ queryKey, invalidateKey = queryKey, path, listQuery, description, columns, empty, noun, canManage, initial, toBody, Form, formProps, toolbarRight, defaultSort }) {
  const list = useQuery({ queryKey, queryFn: () => api(path, { query: listQuery }) })
  const [editing, setEditing] = useState(null)
  const [sort, setSort] = useState(defaultSort)

  return (
    <>
      <PageHeader
        description={description}
        actions={canManage && <Button variant="primary" icon={Plus} onClick={() => setEditing('new')}>New {noun}</Button>}
      />
      {toolbarRight && <Toolbar right={toolbarRight} />}
      <DataTable
        columns={columns}
        rows={sortRows(list.data?.data, sort)}
        loading={list.isLoading}
        error={list.error}
        empty={empty}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        onRowClick={canManage ? setEditing : undefined}
      />
      {editing && (
        <EditDrawer
          key={editing.id ?? 'new'}
          record={editing === 'new' ? null : editing}
          {...{ invalidateKey, path, noun, initial, toBody, Form, formProps }}
          onClose={() => setEditing(null)}
        />
      )}
    </>
  )
}

function EditDrawer({ record, invalidateKey, path, noun, initial, toBody, Form, formProps, onClose }) {
  const isNew = !record
  const qc = useQueryClient()
  const [value, setValue] = useState(() => initial(record))
  const set = (patch) => setValue((v) => ({ ...v, ...patch }))
  const save = useMutation({
    mutationFn: () => api(isNew ? path : `${path}/${record.id}`, { method: isNew ? 'POST' : 'PUT', body: toBody(value, isNew) }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: invalidateKey })
      onClose()
    },
  })
  const errors = save.error?.fields ?? {}
  const unmapped = save.error && Object.keys(errors).every((k) => !(k in value)) ? save.error : null

  return (
    <Drawer
      open
      title={isNew ? `New ${noun}` : `Edit ${noun}`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" loading={save.isPending} onClick={() => save.mutate()}>
            {isNew ? `Create ${noun}` : 'Save changes'}
          </Button>
        </>
      }
    >
      <form
        onSubmit={(e) => {
          e.preventDefault()
          save.mutate()
        }}
        className="flex flex-col gap-4"
      >
        <ErrorNote error={unmapped} />
        <Form value={value} set={set} errors={errors} isNew={isNew} {...formProps} />
        <button type="submit" hidden />
      </form>
    </Drawer>
  )
}
