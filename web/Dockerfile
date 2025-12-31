FROM oven/bun:1.2.21-alpine

WORKDIR /app

COPY package*.json ./
RUN bun install

COPY . .

CMD ["run", "dev"]
