import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './fonts/figtree.css' // ฟอนต์ Figtree (ไฟล์ฟอนต์ฝังอยู่ใน css, license ดู fonts/OFL.txt)
import './index.css'
import App from './App.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
