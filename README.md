```
devops-eshop/
├── .github/
│   └── workflows/
│       └── deploy.yml          # Podman build -> push do GHCR -> SSH deploy na VPS
├── app/
│   ├── main.go                 # Jednoduchý Go e-shop + Prometheus endpoint /metrics
│   ├── go.mod
│   └── Containerfile           # Multi-stage build (scratch/alpine image ~15 MB)
├── k8s/
│   ├── postgres.yaml           # StatefulSet/Deployment + Service pro PostgreSQL
│   ├── app-deployment.yaml     # Deployment e-shopu + nastavené CPU/RAM limity (nutné pro HPA!)
│   ├── app-service.yaml        # ClusterIP + Ingress (Traefik)
│   ├── hpa.yaml                # HorizontalPodAutoscaler (min: 1, max: 8, targetCPU: 50%)
│   └── monitoring-values.yaml  # Konfigurace pro lehký Prometheus + Grafana (nízká spotřeba RAM)
├── sql/                        # Adresář s bash scripty, které inicializují tabulky v databázi
├── loadtest/
│   └── blackfriday.js          # k6 scénář (klidný provoz -> špička -> návrat)
└── README.md                   # Architektura, návod ke spuštění a screenshoty z Grafany

```
