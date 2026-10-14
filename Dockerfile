# Imagem da pz-api em três etapas: o Node compila o painel, o Go compila a API
# (com o painel embutido) e só os binários vão para a imagem final, mínima.

# ---- 1. Painel (React + Vite) ----------------------------------------------
FROM node:24.21.0-alpine AS painel
WORKDIR /src/frontend
# Primeiro só as listas de dependências: enquanto elas não mudarem, o Docker
# reaproveita o npm ci do cache e o build fica rápido.
COPY frontend/package.json frontend/package-lock.json ./
# --ignore-scripts: nenhum pacote roda script na instalação (o build não precisa).
RUN npm ci --ignore-scripts
COPY frontend/ ./
# O Vite grava em ../internal/web/dist, ou seja, em /src/internal/web/dist.
RUN npm run build

# ---- 2. API (Go) -------------------------------------------------------------
FROM golang:1.26.5-alpine AS api
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=painel /src/internal/web/dist ./internal/web/dist
# CGO_ENABLED=0: binário estático (o SQLite é o modernc, Go puro).
# timetzdata: embute os fusos horários (PZ_LOG_FUSO) no próprio binário.
# -trimpath e -s -w: tiram caminhos locais e símbolos de depuração (binário menor).
RUN CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /saida/pz-api ./cmd/pz-api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /saida/pzadmin ./cmd/pzadmin \
 && mkdir /saida/dados

# ---- 3. Imagem final -----------------------------------------------------------
# distroless/static: sem shell nem gerenciador de pacotes; só certificados,
# fusos e um usuário sem privilégios (nonroot, uid 65532).
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /saida/pz-api /saida/pzadmin /
# A pasta do banco pertence ao nonroot; sem isso, o SQLite não consegue gravar.
COPY --from=api --chown=65532:65532 /saida/dados /dados
ENV PZ_DB_PATH=/dados/pz-api.db
VOLUME /dados
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/pz-api"]
