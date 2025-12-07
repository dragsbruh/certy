# certy

serves tls certificates for [postmistress](https://github.com/dragsbruh/postmistress)

## usage

if youre using a different dns provider than cloudflare, please update certbot configuration and [script](./certbot.sh) accordingly.

```yaml
services:
  certbot:
    image: certbot/dns-cloudflare:latest
    restart: unless-stopped
    volumes:
      - /srv/volumes/certs/certs:/certs
      - /srv/volumes/certs/letsencrypt/etc:/etc/letsencrypt
      - /srv/volumes/certs/letsencrypt/lib:/var/lib/letsencrypt
      - ./cloudflare.ini:/cloudflare.ini:ro
      - ./certbot.sh:/init.sh
    environment:
      - DOMAIN=example.com
      - EMAIL=email@example.com
    entrypoint: /init.sh

  certy:
    # image: ghcr.io/dragsbruh/certy:latest
    build: .
    restart: unless-stopped

    depends_on:
      - certbot

    ports:
      - 8080:80

    volumes:
      - /srv/volumes/certs/certs:/certs:ro
    environment:
      - CERTS_DIR=/certs/example.com
      - AUTH=apple
```
