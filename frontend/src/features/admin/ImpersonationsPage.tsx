import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Eye } from 'lucide-react'
import { api, body } from '@/api/client'
import { Action } from '@/components/ui/Action'
import { Avatar } from '@/components/ui/Avatar'
import { When } from '@/components/ui/When'
import { ListCard } from '@/components/ui/Card'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { StatusPill } from '@/components/ui/StatusPill'
import { Table } from '@/components/ui/Table'
import { given, useFilters } from '@/components/ui/filters'

export function ImpersonationsPage() {
  const { page, size, sort } = useFilters()
  const list = useQuery({
    queryKey: ['sessions', page, size, sort],
    queryFn: () =>
      body(
        api.GET('/api/v1/admin/impersonations', {
          params: { query: given({ page, size, sort: sort as 'admin' }) },
        }),
      ),
    placeholderData: keepPreviousData,
  })
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Impersonations"
        description="Each time an administrator acted as someone else."
      />
      <ListCard>
        <Loaded query={list}>
          {(found) => (
            <>
              <Table
                label="Impersonations"
                rows={found.items}
                page={found}
                rowKey={(i) => i.id}
                actions={(i) => (
                  <Action
                    icon={Eye}
                    label="View user"
                    tone="blue"
                    on={i.person}
                    to={`/admin/users/${i.personId}`}
                  />
                )}
                empty="Nobody has acted as anyone else"
                columns={[
                  {
                    head: 'Administrator',
                    sort: 'admin',
                    cell: (i) => (
                      <span className="flex items-center gap-3 font-semibold">
                        <Avatar name={i.admin} />
                        {i.admin}
                      </span>
                    ),
                  },
                  {
                    head: 'Acted as',
                    sort: 'person',
                    cell: (i) => i.person,
                  },
                  { head: 'Started', sort: 'started', cell: (i) => <When at={i.startedAt} /> },
                  {
                    head: 'Ended',
                    sort: 'ended',
                    cell: (i) =>
                      i.endedAt ? (
                        <When at={i.endedAt} />
                      ) : (
                        <StatusPill tone="info">Now</StatusPill>
                      ),
                  },
                ]}
              />
            </>
          )}
        </Loaded>
      </ListCard>
    </div>
  )
}
