# ---------- Stage 1: build ----------
FROM golang:1.26-alpine AS build
WORKDIR /src

# copy go.mod/go.sum ก่อน เพื่อให้ Docker cache ขั้นโหลด dependency ไว้ (แก้แค่โค้ดจะ build เร็วขึ้น)
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0: binary ไม่พึ่ง C library รันบน alpine ได้เลย
RUN CGO_ENABLED=0 go build -o /bin/server .

# ---------- Stage 2: run ----------
# image สุดท้ายมีแค่ binary ไม่มี Go compiler (เล็กและปลอดภัยกว่า)
FROM alpine:3.22
COPY --from=build /bin/server /bin/server
USER nobody
CMD ["/bin/server"]
