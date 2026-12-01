#!/bin/bash




while true; do
curl 'http://shop.10.228.153.77.nip.io/buy' \
  -X POST \
  -H 'User-Agent: Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0' \
  -H 'Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8' \
  -H 'Accept-Language: en-US,en;q=0.9' \
  -H 'Accept-Encoding: gzip, deflate, br, zstd' \
  -H 'Connection: keep-alive' \
  -H 'Cookie: dsh-auth-WOW5JksSRcXBsbmJJYiPpoM_axL2EBaqbiw0KsC4Hvk=v1.eyJ2ZXJzaW9uIjoxLCJhdXRob3JpdHkiOiIxMjcuMC4wLjE6MzA3OSIsImlzc3VlZEF0IjoxNzk1NzA2MDE5Mjk4LCJleHBpcmVzQXQiOjE3OTgyOTgwMTkyOTh9.r3QUsP1ixnEzwteEe_lVkc93haeV5pL620Ofg4um_pE' \
  -H 'Upgrade-Insecure-Requests: 1' \
  -H 'Sec-Fetch-Dest: document' \
  -H 'Sec-Fetch-Mode: navigate' \
  -H 'Sec-Fetch-Site: cross-site' \
  -H 'Sec-Fetch-User: ?1' \
  -H 'Priority: u=0, i' \
  -H 'Origin: null' \
  -H 'Pragma: no-cache' \
  -H 'Cache-Control: no-cache' \
  --data-raw '{"products":[{"id":2, "amount": 1}]}'

curl 'http://shop.10.228.153.77.nip.io/' \
  -H 'User-Agent: Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0' \
  -H 'Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8' \
  -H 'Accept-Language: en-US,en;q=0.9' \
  -H 'Accept-Encoding: gzip, deflate, br, zstd' \
  -H 'Connection: keep-alive' \
  -H 'Cookie: dsh-auth-WOW5JksSRcXBsbmJJYiPpoM_axL2EBaqbiw0KsC4Hvk=v1.eyJ2ZXJzaW9uIjoxLCJhdXRob3JpdHkiOiIxMjcuMC4wLjE6MzA3OSIsImlzc3VlZEF0IjoxNzk1NzA2MDE5Mjk4LCJleHBpcmVzQXQiOjE3OTgyOTgwMTkyOTh9.r3QUsP1ixnEzwteEe_lVkc93haeV5pL620Ofg4um_pE' \
  -H 'Upgrade-Insecure-Requests: 1' \
  -H 'Sec-Fetch-Dest: document' \
  -H 'Sec-Fetch-Mode: navigate' \
  -H 'Sec-Fetch-Site: cross-site' \
  -H 'Sec-Fetch-User: ?1' \
  -H 'Priority: u=0, i' \
  -H 'Content-Length: 37' \
  -H 'Pragma: no-cache' \
  -H 'Cache-Control: no-cache'
done
