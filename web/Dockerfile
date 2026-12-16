FROM node:22-alpine

WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci && mkdir -p .next && chown node:node . .next
COPY --chown=node:node . .

ENV NEXT_TELEMETRY_DISABLED=1
USER node
EXPOSE 3000
CMD ["npm", "run", "dev", "--", "--hostname", "0.0.0.0"]
