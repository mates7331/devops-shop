1. build the Dockerfile

```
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
podman kill devops-study
```
