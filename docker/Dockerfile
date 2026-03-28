FROM go:latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN chmod +x /app/climate-visualization

CMD ["./climate-visualization"]