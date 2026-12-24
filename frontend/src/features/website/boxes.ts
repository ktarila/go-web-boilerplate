import type { ChangeEvent } from 'react'

/** What is wrong with a field, named from what the form is for: "items.2.title". */
export type ErrorOf = (field: string) => string | undefined

type Words<T> = { [K in keyof T]-?: T[K] extends string ? K : never }[keyof T] & string

/**
 * Joins a form's text boxes to the fields of what it edits:
 * `<TextField label="Title" {...box('title')} />`.
 */
export const boxes =
  <T extends object>(value: T, onChange: (value: T) => void, error: ErrorOf) =>
  (field: Words<T>) => ({
    value: value[field] as string,
    onChange: (e: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
      onChange({ ...value, [field]: e.target.value })
    },
    error: error(field),
  })

/** What is wrong with the fields of one thing in a list. */
export const within =
  (error: ErrorOf, list: string, i: number): ErrorOf =>
  (field) =>
    error(`${list}.${String(i)}.${field}`)
