import { useMutation } from '@tanstack/react-query'
import { api, body, type Schema } from '@/api/client'
import { toast } from '@/components/ui/toast'

type Page = Schema['Page']

/**
 * What can be done to a page from its editor. Each gives back the page as
 * the server now has it, to `loaded`; deleting calls `deleted` instead.
 */
export function usePageActions(
  id: string,
  { loaded, deleted }: { loaded: (p: Page) => void; deleted: () => void },
) {
  const params = { path: { id } }
  const done = (said: string) => (p: Page) => {
    loaded(p)
    toast(said)
  }
  return {
    save: useMutation({
      mutationFn: (changes: Schema['PageChanges']) =>
        body(api.PUT('/api/v1/cms/pages/{id}', { params, body: changes })),
      onSuccess: loaded,
    }),
    publish: useMutation({
      mutationFn: () => body(api.POST('/api/v1/cms/pages/{id}/publish', { params })),
      onSuccess: done('Published. It is on the website now.'),
    }),
    unpublish: useMutation({
      mutationFn: () => body(api.POST('/api/v1/cms/pages/{id}/unpublish', { params })),
      onSuccess: done('Taken off the website.'),
    }),
    discard: useMutation({
      mutationFn: () => body(api.POST('/api/v1/cms/pages/{id}/discard', { params })),
      onSuccess: done('Changes thrown away.'),
    }),
    remove: useMutation({
      mutationFn: () => api.DELETE('/api/v1/cms/pages/{id}', { params }),
      onSuccess: () => {
        toast('Page deleted.')
        deleted()
      },
    }),
  }
}
