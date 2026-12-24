# Stage 1: Build the Nuxt application
FROM node:24-alpine AS builder

WORKDIR /app

# Copy dependency definitions
COPY package*.json ./

RUN npm ci --prefer-offline --no-audit

# Copy source code
COPY . .

ENV NUXT_TELEMETRY_DISABLED=1

# Build production output
RUN npm run build

# Stage 2: Minimal production runtime
FROM node:24-alpine AS runner

WORKDIR /app

ENV NODE_ENV=production
ENV PORT=3000
ENV HOST=0.0.0.0

# Copy Nitro server output from builder
COPY --from=builder --chown=node:node /app/.output ./.output

USER node

EXPOSE 3000

CMD ["node", ".output/server/index.mjs"]
