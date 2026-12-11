## architektura

```
devops-eshop/
├── app/
│   ├── main.go                 # Jednoduchý Go backend + Prometheus endpoint /metrics
│   ├── db.go                 
│   ├── go.mod
│   ├── Dockerfile              # Multi-stage build (scratch/alpine image ~15 MB)
│   └── README.md               # API dokumentace
├── k3s/
│   ├── postgres.yaml           # StatefulSet/Deployment + Service pro PostgreSQL
│   ├── deploy.yaml             # Deployment e-shopu + nastavené CPU/RAM limity
│   ├── svc.yaml                # Load balancer - ClusterIP + Ingress (Traefik)
│   └── hpa.yaml                # HorizontalPodAutoscaler (min: 1, max: 8, targetCPU: 50%)
├── sql/                        # Adresář s bash scripty, které inicializují tabulky v databázi
├── loadtest/
│   └── test.js                 # Script, který otestuje Autoscaler
└── README.md                   # Architektura
```

## instrukce ke spuštění

je nutné mít předem nainstallované k3s

```
cd app
podman build -f Dockerfile -t devops-shop:prod .
podman save -o image.tar devops-shop:prod
sudo /usr/local/bin/k3s ctr images import image.tar
rm image.tar
```

```
cd k3s
kubectl apply -f postgres.yaml
kubectl apply -f deployment.yaml
kubectl apply -f svc.yaml
kubectl apply -f hpa.yaml
```
