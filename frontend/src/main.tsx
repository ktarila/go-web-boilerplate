import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import '@fontsource-variable/instrument-sans'
import './styles/theme.css'
import { App } from './App'

const root = document.getElementById('root')
if (!root) throw new Error('#root is missing from index.html')
createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
)

// The Dev toolbar is not in what is built for production.
if (import.meta.env.DEV) {
  void import('./dev').then(({ start }) => {
    start()
  })
}
