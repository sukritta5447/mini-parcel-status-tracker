import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

// https://vite.dev/config/
export default defineConfig(({ command, mode }) => {
  // ตอนรัน `npm run dev` บนเครื่อง ให้ส่ง /api/* ต่อไปที่ backend
  // (ใน Docker ไม่ได้ใช้ส่วนนี้ nginx เป็นคนส่งต่อแทน ดู nginx.conf.template)
  if (command !== 'serve') {
    return { plugins: [react()] }
  }

  // อ่าน BACKEND_PORT จากไฟล์ .env ที่ root ของ repo (ไฟล์เดียวกับที่ docker compose ใช้)
  const env = loadEnv(mode, '..', '')
  if (!env.BACKEND_PORT) {
    throw new Error('BACKEND_PORT is missing. Copy .env.example to .env at the repo root.')
  }

  return {
    plugins: [react()],
    server: {
      proxy: {
        '/api': {
          target: `http://localhost:${env.BACKEND_PORT}`,
          // ตัด /api ออกก่อนส่งให้ backend เช่น /api/health -> /health
          rewrite: (path) => path.replace(/^\/api/, ''),
        },
      },
    },
  }
})
