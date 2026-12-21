FROM python:3-alpine

WORKDIR /srv
COPY server.py .

EXPOSE 8000
CMD ["sh", "-c", "exec python3 server.py"]
