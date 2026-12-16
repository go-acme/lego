---
title: "AnyNS"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: anyns
dnsprovider:
  since:    "v5.11.0"
  code:     "anyns"
  url:      "https://anyns.io"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/anyns/anyns.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [AnyNS](https://anyns.io).


<!--more-->

- Code: `anyns`
- Since: v5.11.0


Here is an example bash command using the AnyNS provider:

```bash
ANYNS_TOKEN="xxx" \
lego run --dns anyns -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `ANYNS_TOKEN` | API token |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `ANYNS_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `ANYNS_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `ANYNS_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `ANYNS_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information

- [API documentation](https://anyns.io/docs/api)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/anyns/anyns.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
