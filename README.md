# shipyard

**EN** — Ephemeral preview environments on Kubernetes. A GitHub pull request opens, shipyard receives a signed webhook, spins up an isolated namespace with the app, comments the preview link on the PR, and tears everything down when the PR closes. A TTL reaper cleans up orphans. Built with Go, Helm, kind, ArgoCD, Terraform, Prometheus and GitHub Actions. Designed to run in GitHub Codespaces without admin rights.

**RU** — Эфемерные preview-окружения на Kubernetes. При открытии pull request в GitHub shipyard принимает подписанный webhook, поднимает изолированный namespace с приложением, пишет в PR ссылку на превью и удаляет окружение при закрытии PR. Reaper по TTL чистит осиротевшие окружения. Стек: Go, Helm, kind, ArgoCD, Terraform, Prometheus, GitHub Actions. Работает в GitHub Codespaces без прав администратора.

## Status / Статус

| Milestone | State |
|---|---|
| M1 — webhook service, HMAC validation, CI lint/test | done / готово |
| M2 — provisioner, Helm chart, kind, e2e | planned / в планах |
| M3 — reaper, metrics, Grafana | planned / в планах |
| M4 — ArgoCD, Terraform | planned / в планах |
| M5 — docs, ADR, runbook, release | planned / в планах |

## Quickstart (M1)

```
make test
SHIPYARD_WEBHOOK_SECRET=change-me make run
```
