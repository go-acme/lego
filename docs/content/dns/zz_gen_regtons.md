---
title: "Regtons"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: regtons
dnsprovider:
  since:    "v5.9.0"
  code:     "regtons"
  url:      "https://regtons.com/en/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/regtons/regtons.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Regtons](https://regtons.com/en/).


<!--more-->

- Code: `regtons`
- Since: v5.9.0


Here is an example bash command using the Regtons provider:

```bash
REGTONS_TOKEN="xxx" \
lego run --dns regtons -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `REGTONS_LOGIN` | Login (mutuality exclusive with token) |
| `REGTONS_PASSWORD` | Password (mutuality exclusive with token) |
| `REGTONS_TOKEN` | Token (recommended) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `REGTONS_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `REGTONS_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `REGTONS_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `REGTONS_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information



<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/regtons/regtons.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
