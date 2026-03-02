NS1 module for Caddy
====================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records on NS1 through [libdns-ns1](https://github.com/CloudPassenger/libdns-ns1).

## Caddy module name

```
dns.providers.ns1
```

## Config examples

To use this module for the ACME DNS challenge, [configure the ACME issuer in your Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/) like so:

```json
{
  "module": "acme",
  "challenges": {
    "dns": {
      "provider": {
        "name": "ns1",
        "api_key": "NS1_API_KEY",
        "timeout": "30s"
      }
    }
  }
}
```

or with the Caddyfile:

```
# globally
acme_dns ns1 {
    api_key {env.NS1_API_KEY}
    timeout 30s
}
```

```
# one site
tls {
    dns ns1 {
        api_key {env.NS1_API_KEY}
        timeout 30s
    }
}
```

You can replace `{env.NS1_API_KEY}` with an explicit API key value if you prefer.

## Authenticating

See the [libdns-ns1 README](https://github.com/CloudPassenger/libdns-ns1) for credential and permission details.

## Development

Use `task` to run unit tests and xcaddy integration checks.
