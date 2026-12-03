FROM node:24-bookworm-slim AS node

FROM golang:1.27-bookworm

ARG UID=1000
ARG GID=1000

RUN apt-get update \
    && apt-get install -y --no-install-recommends xz-utils \
    && rm -rf /var/lib/apt/lists/*

COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
    && ln -s ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx

# WSL2 のバインドマウント上で生成物の所有者がホストユーザーと一致するよう、同じ UID/GID で動かす
RUN groupadd -g ${GID} app && useradd -m -u ${UID} -g ${GID} -s /bin/bash app \
    && mkdir -p /app /go && chown -R app:app /app /go
USER app

ENV LARAVEL_CLI_NO_MODIFY_PATH=1
RUN curl -fsSL https://laravel.com/install.sh | sh
ENV PATH=/home/app/.laravel/bin:${PATH}

WORKDIR /app

# 名前付きボリュームのマウント先を app 所有で先に作っておく(未作成だと root 所有でマウントされ書き込めない)
RUN mkdir -p /home/app/.cache/go-build /go/pkg/mod
