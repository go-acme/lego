---
title: "Muumuu Domain/ムームードメイン"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: muumuu
dnsprovider:
  since:    "v5.9.0"
  code:     "muumuu"
  url:      "https://muumuu-domain.com"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/muumuu/muumuu.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Muumuu Domain/ムームードメイン](https://muumuu-domain.com).


<!--more-->

- Code: `muumuu`
- Since: v5.9.0


Here is an example bash command using the Muumuu Domain/ムームードメイン provider:

```bash
MUUMUU_TOKEN="xxx" \
lego run --dns muumuu -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `MUUMUU_TOKEN` | Token |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `MUUMUU_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `MUUMUU_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `MUUMUU_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `MUUMUU_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information

- [API documentation](https://muumuu-domain.com/developers/openapi-me.html)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/muumuu/muumuu.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
