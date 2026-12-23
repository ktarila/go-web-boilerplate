import { render, screen } from '@testing-library/react'
import { TextField } from './Field'

it('ties the error to the box it belongs to', () => {
  render(<TextField label="Email" hint="Your work address" error="Enter an email address" />)
  const box = screen.getByLabelText('Email')
  expect(box).toBeInvalid()
  expect(box).toHaveAccessibleDescription('Enter an email address')
})
