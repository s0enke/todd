FROM debian:bookworm
RUN apt-get update && apt-get install -y --no-install-recommends z3 && rm -rf /var/lib/apt/lists/*
ENTRYPOINT ["z3"]
