1. build the Dockerfile

```
cd app
podman build -f Dockerfile -t devops-shop:prod .
```

2. run without k3s

```
podman run -d --name devops-shop -e DB_URL=... --network=host devops-shop:prod
```

DB_URL is set to `postgres://development:development@localhost:5432/devopseshop` by default
omit `--network=host` if accessing localhost isn't required

3. kill

```
podman kill devops-shop
```

4. load docker image to k3s

```
podman save -o image.tar devops-shop:prod
sudo /usr/local/bin/k3s ctr images import image.tar
rm image.tar
```

5. run k3s deployment

```
cd k3s
kubectl apply -f deploy.yaml
```

6. stop k3s deployment

```
cd k3s
kubectl delete -f deploy.yaml
```

---

k3s commands

```
kubectl get pods
```
