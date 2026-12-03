# 阶段一：借 Go 编译器把源码烤成一个可执行文件
FROM golang:alpine AS build
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/app .

# 阶段二：只带成品和运行时要读的文件，编译器整个丢掉
FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=build /src/config ./config
COPY --from=build /src/web ./web
COPY --from=build /src/picture ./picture
EXPOSE 8080
CMD ["./app"]

#部署前$env:MYSQL_ROOT_PASSWORD="..."，$env:AI_API_KEY="..."