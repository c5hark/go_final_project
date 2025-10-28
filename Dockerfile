FROM ubuntu:latest

RUN apt-get update && apt-get install -y golang ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY . .

RUN go build -o server main.go

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
ENV TODO_PASSWORD=crypto

EXPOSE 7540

CMD ["./server"]