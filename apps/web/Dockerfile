FROM node:20-alpine AS build
WORKDIR /app

COPY package.json turbo.json tsconfig.base.json ./
COPY packages ./packages
COPY apps/web ./apps/web

WORKDIR /app
RUN npm install

ARG VITE_GATEWAY_URL
ENV VITE_GATEWAY_URL=$VITE_GATEWAY_URL

RUN npm run build --workspace @ironreach/protocol
RUN npm run build --workspace @ironreach/game-core
RUN npm run build --workspace @ironreach/web

FROM nginx:1.27-alpine
COPY apps/web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/apps/web/dist /usr/share/nginx/html
EXPOSE 80
