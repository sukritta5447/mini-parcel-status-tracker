# ---------- Stage 1: build ----------
# ใช้ image ที่มี Go ครบสำหรับ compile เท่านั้น
FROM golang:1.26-alpine AS build
WORKDIR /src

# copy go.mod/go.sum ก่อน แล้วโหลด dependency
# เหตุผล: Docker cache layer นี้ไว้ ถ้าแก้แค่โค้ดแต่ไม่แก้ dependency จะ build เร็วขึ้นมาก
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 ทำให้ได้ binary ที่ไม่พึ่ง C library รันบน alpine ได้เลย
RUN CGO_ENABLED=0 go build -o /bin/server .

# ---------- Stage 2: run ----------
# image สุดท้ายเล็กมาก มีแค่ binary ไม่มี Go compiler (ปลอดภัยและเบากว่า)
FROM alpine:3.22
COPY --from=build /bin/server /bin/server
# รันด้วย user ธรรมดา ไม่ใช่ root
USER nobody
CMD ["/bin/server"]
