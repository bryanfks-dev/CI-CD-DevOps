FROM go:1.24

WORKDIR /app

# Copy necessary files
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy the rest of the files
COPY . .

EXPOSE 3333

CMD ["go", "run", "cmd/main.go"]