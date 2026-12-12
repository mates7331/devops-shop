# api docs

## GET /

### response

```
{
	"pod_hostname": string
	"pod_ip": string

	"products": [
		"name": string,
		"id": number,
		"amount": number
	],
}
```

## POST /buy

### request

```
{
	"products": [
		"id": number,
		"amount": number
	]
}
```

### response

```
{
	"error": string //optional
}
```

## GET /metrics

grafana
