FROM node:24-alpine AS dependencies
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@10.6.3 --activate
COPY pnpm-workspace.yaml pnpm-lock.yaml ./
COPY apps/web/package.json apps/web/package.json
RUN pnpm install --frozen-lockfile
COPY apps/web apps/web

FROM dependencies AS development
WORKDIR /app/apps/web
EXPOSE 3000
CMD ["pnpm","dev","--hostname","0.0.0.0"]

FROM dependencies AS build
ARG API_URL=http://api:8080
ENV API_URL=$API_URL
RUN pnpm --dir apps/web build

FROM node:24-alpine AS production
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@10.6.3 --activate
COPY --from=build /app /app
WORKDIR /app/apps/web
ENV NODE_ENV=production
EXPOSE 3000
CMD ["pnpm","start","--hostname","0.0.0.0"]
