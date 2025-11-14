FROM golang:1.24.4

WORKDIR /app

# Копируем зависимости отдельно для кэширования слоя
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники
COPY . .

# Запускаем (только для dev!)
CMD ["go", "run", "main.go"]