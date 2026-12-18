# MiLi-Core (Native Zero-Copy SNI-Spoofing Engine)

Native MiLiOS Xray-core build featuring Linux/Android unprivileged kernel zero-copy `sendfile()` SNI-Spoofing with a built-in **279-domain Smart Rotating Decoy Pool**.

## Syntax

```json
"sockopt": { "dialMode": "mili.auto.smart" }
```

Format:
```
mili.[strict.][dns.][hello|swap|hex|get|post|embed.][auto|1..255|ipopt|md5.]<smart|cf|ir|global|domain|hex>
```

## Built-in Rotating Decoy Pools (279 Verified Domains)

- `mili.auto.smart` — Zero-copy SNI-Spoofing (Linux/Android, auto `n-2` TTL) rotating per connection across all **279** whitelisted domains.
- `mili.auto.cf` — Rotates across **118** Cloudflare-hosted whitelisted domains (ideal for Cloudflare CDN / Worker IPs such as `188.114.99.0`).
- `mili.auto.ir` — Rotates across **89** Iranian domestic whitelisted domains.
- `mili.auto.global` — Rotates across **72** global CDN & tech domains.
- `mili.dns.cf` — Resolves the decoy domain's own IP for strict `(IP, SNI)` pair whitelists.
- `mili.swap.auto.smart` — Full ClientHello SNI swap.
- `mili.embed.auto.smart` — Experimental cross-platform TLS-extension embed mode.
