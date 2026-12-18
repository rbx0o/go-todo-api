FROM golang:1.27.2

WORKDIR /app

COPY . .

RUN go mod download
RUN go build -o ./bin/exe ./cmd/api/main.go

CMD [ "./bin/exe" ]