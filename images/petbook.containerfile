FROM node:22-alpine as build

WORKDIR /app

COPY frontends/petbook/package.json frontends/petbook/package-lock.json* ./
RUN npm ci

COPY frontends/petbook/ ./
RUN npm run build


FROM nginx:stable-alpine as prod

COPY --from=build /app/dist /usr/share/nginx/html

# SPA fallback: serve index.html for all routes
RUN printf 'server {\n  listen 8080;\n  root /usr/share/nginx/html;\n  location / {\n    try_files $uri $uri/ /index.html;\n  }\n}\n' > /etc/nginx/conf.d/default.conf

EXPOSE 8080
CMD ["nginx", "-g", "daemon off;"]
