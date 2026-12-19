# ---------- Stage 1: build ----------
FROM node:22-alpine AS build
WORKDIR /app

# copy package files ก่อน เพื่อให้ Docker cache ขั้น npm ci ไว้ (build รอบหน้าเร็วขึ้น)
COPY package.json package-lock.json ./
RUN npm ci

COPY . .
# tsc เช็ค type ก่อน แล้ว vite build เป็นไฟล์ static ไว้ใน /app/dist
RUN npm run build

# ---------- Stage 2: serve ----------
# image สุดท้ายมีแค่ nginx + ไฟล์ static ไม่มี node_modules
FROM nginx:1.29-alpine
COPY --from=build /app/dist /usr/share/nginx/html
# ไฟล์ใน /etc/nginx/templates จะถูกแทนค่า env แล้วกลายเป็น config จริงตอนเริ่ม
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
