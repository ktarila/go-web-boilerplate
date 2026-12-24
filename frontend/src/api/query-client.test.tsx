import { QueryClientProvider, useMutation } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { toast } from '@/components/ui/toast'
import { ApiProblem } from './problem'
import { createQueryClient, fieldError } from './query-client'

vi.mock('@/components/ui/toast', () => ({ toast: vi.fn() }))

afterEach(() => {
  vi.clearAllMocks()
})

function Form({ error }: { error: Error }) {
  const save = useMutation({ mutationFn: () => Promise.reject(error) })
  return (
    <button
      onClick={() => {
        save.mutate()
      }}
    >
      Save {fieldError(save.error, 'title')}
    </button>
  )
}

const refuse = async (error: Error) => {
  render(
    <QueryClientProvider client={createQueryClient()}>
      <Form error={error} />
    </QueryClientProvider>,
  )
  await userEvent.click(screen.getByRole('button'))
}

const settle = () => new Promise((resolve) => setTimeout(resolve, 400))

it('says beside the field what the form shows, and nowhere else', async () => {
  await refuse(new ApiProblem('Check the form.', 422, { title: 'It is too long.' }))
  expect(await screen.findByText(/It is too long/)).toBeInTheDocument()
  await settle()
  expect(toast).not.toHaveBeenCalled()
})

it('announces what is wrong with a field the form does not have', async () => {
  await refuse(
    new ApiProblem('Check the form.', 422, { title: 'Too long.', roles: 'Unknown role.' }),
  )
  await waitFor(() => {
    expect(toast).toHaveBeenCalledExactlyOnceWith('Unknown role.', 'error')
  })
})

it('announces a refusal that is about no field', async () => {
  await refuse(new ApiProblem('It is closed.', 409))
  await waitFor(() => {
    expect(toast).toHaveBeenCalledExactlyOnceWith('It is closed.', 'error')
  })
})
