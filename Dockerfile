FROM gcr.io/distroless/static

WORKDIR /app

COPY ./build/app /app/build/app
COPY ./frontend/public /app/frontend/public


ENV PORT 8081

CMD ["/app/build/app"]
