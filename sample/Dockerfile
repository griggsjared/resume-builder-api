FROM python:3-alpine

WORKDIR /srv
COPY index.html .

EXPOSE 8000
CMD ["sh", "-c", "exec python3 -m http.server ${PORT:-8000} --bind 0.0.0.0"]
