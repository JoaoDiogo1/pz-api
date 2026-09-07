# pz-api

API de automação para servidor dedicado de Project Zomboid (Build 42) hospedado na AWS EC2.

## Objetivo

Substituir o ciclo manual de ligar, desligar e administrar o servidor — hoje feito
via AWS CLI e SSH — por uma aplicação web com autenticação e controle de acesso.

## Stack

- Go (`net/http`, `database/sql`)
- SQLite
- AWS SDK for Go v2 (EC2, SSM, CloudWatch Logs, S3)
- Docker
- Terraform (apenas recursos criados por este projeto)

## Estado

Em desenvolvimento. Fase 0 — fundação de segurança.

## Estrutura

    infra/policies/   políticas IAM em JSON

## Requisitos

- Go 1.22+
- AWS CLI v2 configurada
