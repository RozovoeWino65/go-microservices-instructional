# Статический фронтенд: официальный nginx-образ, конфиг и файлы приложения.
FROM nginx:1.27-alpine

# Свой конфиг вместо дефолтного (проксирование /api -> api-gateway).
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Статические файлы: index.html, styles.css, app.js.
COPY index.html styles.css app.js /usr/share/nginx/html/

EXPOSE 80

# healthcheck без внешних утилит: wget есть в alpine-образе nginx.
HEALTHCHECK --interval=10s --timeout=3s --retries=5 \
  CMD wget -q -O /dev/null http://127.0.0.1/ || exit 1
