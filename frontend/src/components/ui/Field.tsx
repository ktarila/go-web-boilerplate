import {
  useId,
  useState,
  type ComponentProps,
  type InputHTMLAttributes,
  type ReactNode,
  type TextareaHTMLAttributes,
} from 'react'
import type { LucideIcon } from 'lucide-react'
import { cn } from '@/lib/cn'
import { Combobox } from './Combobox'

const CONTROL =
  'block h-11 w-full min-w-0 rounded-field border border-line-strong bg-surface px-3 text-base text-fg transition-colors placeholder:text-fg-3 hover:border-fg-3 focus-visible:border-accent focus-visible:outline-2 focus-visible:-outline-offset-1 focus-visible:outline-accent aria-invalid:border-danger sm:h-9.5 sm:text-sm [&[type=search]]:pl-9'

interface FieldProps {
  label: string
  hint?: string | undefined
  error?: string | undefined
  /** In a list's filters: beside the box, or only read out. */
  labelAt?: 'above' | 'beside' | 'hidden' | undefined
}

interface ControlProps {
  id: string
  className: string
  'aria-invalid': true | undefined
  'aria-describedby': string | undefined
}

/** A label, a control, and the hint or error read out with it. */
function Field({
  label,
  hint,
  error,
  labelAt = 'above',
  control,
}: FieldProps & { control: (props: ControlProps) => ReactNode }) {
  const id = useId()
  const note = error ?? hint
  return (
    <div
      className={cn(
        'flex min-w-0 gap-1.5',
        labelAt === 'beside' ? 'items-center gap-2' : 'flex-col',
      )}
    >
      <label
        htmlFor={id}
        className={
          labelAt === 'hidden'
            ? 'sr-only'
            : cn(
                'shrink-0 text-[13px] font-semibold text-fg-2',
                labelAt === 'beside' && 'max-sm:w-10',
              )
        }
      >
        {label}
      </label>
      {control({
        id,
        className: CONTROL,
        'aria-invalid': error ? true : undefined,
        'aria-describedby': note ? `${id}-note` : undefined,
      })}
      {note && (
        <p id={`${id}-note`} className={cn('text-xs', error ? 'text-danger-text' : 'text-fg-3')}>
          {note}
        </p>
      )}
    </div>
  )
}

/** A box to type in. A password's can be shown. */
export function TextField({
  label,
  hint,
  error,
  labelAt,
  icon: Icon,
  ...input
}: FieldProps & { icon?: LucideIcon } & Omit<
    InputHTMLAttributes<HTMLInputElement>,
    'id' | 'className'
  >) {
  const [shown, setShown] = useState(false)
  const secret = input.type === 'password'
  return (
    <Field
      label={label}
      hint={hint}
      error={error}
      labelAt={labelAt}
      control={(c) => (
        <div className="relative min-w-0 flex-1">
          {Icon && (
            <Icon
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-fg-3"
              aria-hidden
            />
          )}
          <input
            {...input}
            {...c}
            {...(secret && shown && { type: 'text' })}
            className={cn(c.className, Icon && 'pl-9.5', secret && 'pr-16')}
          />
          {secret && (
            <button
              type="button"
              aria-pressed={shown}
              title="Show what is typed"
              onClick={() => {
                setShown(!shown)
              }}
              className="absolute inset-y-1 right-1 rounded-field px-2.5 text-xs font-semibold text-accent-text hover:bg-accent-soft"
            >
              {shown ? 'Hide' : 'Show'}
            </button>
          )}
        </div>
      )}
    />
  )
}

/** Several lines to type in. */
export function TextAreaField({
  label,
  hint,
  error,
  ...input
}: Omit<FieldProps, 'labelAt'> &
  Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, 'id' | 'className'>) {
  return (
    <Field
      label={label}
      hint={hint}
      error={error}
      control={(c) => (
        <textarea
          rows={3}
          {...input}
          {...c}
          className={cn(c.className, 'h-auto resize-y py-2.5 leading-normal sm:h-auto')}
        />
      )}
    />
  )
}

export function SelectField({
  label,
  hint,
  error,
  labelAt,
  ...choice
}: FieldProps &
  Pick<
    ComponentProps<typeof Combobox>,
    'options' | 'value' | 'onChange' | 'selected' | 'onSearch' | 'busy'
  >) {
  return (
    <Field
      label={label}
      hint={hint}
      error={error}
      labelAt={labelAt}
      control={(c) => <Combobox label={label} {...choice} {...c} />}
    />
  )
}

/** On or off, at once or when the form is saved. */
export function SwitchField({
  label,
  hint,
  error,
  ...input
}: Omit<FieldProps, 'labelAt'> &
  Omit<InputHTMLAttributes<HTMLInputElement>, 'id' | 'className' | 'type'>) {
  const id = useId()
  const note = error ?? hint
  return (
    <div className="flex w-full min-w-0 items-center justify-between gap-6">
      <div className="min-w-0">
        <label htmlFor={id} className="font-medium">
          {label}
        </label>
        {note && (
          <p
            id={`${id}-note`}
            className={cn('text-[13px]', error ? 'text-danger-text' : 'text-fg-3')}
          >
            {note}
          </p>
        )}
      </div>
      <input
        type="checkbox"
        role="switch"
        id={id}
        aria-invalid={error ? true : undefined}
        aria-describedby={note ? `${id}-note` : undefined}
        className="relative h-6 w-11 shrink-0 cursor-pointer appearance-none rounded-field bg-fg-3 transition-colors before:absolute before:top-0.5 before:left-0.5 before:size-5 before:rounded-[2px] before:bg-surface before:transition-transform checked:bg-accent checked:before:translate-x-5"
        {...input}
      />
    </div>
  )
}
