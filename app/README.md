# api docs

## GET /

### response

```
{
	"stock": [
		"name": string,
		"id": number,
		"amount": number
	],
	
	"pod_hostname": string, //pouze pro diagnozu autoscalingu
	"pod_ip": string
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
