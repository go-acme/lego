---
title: "Regnames"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: regnames
dnsprovider:
  since:    "v5.9.0"
  code:     "regnames"
  url:      "https://regnames.ua/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/regnames/regnames.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Regnames](https://regnames.ua/).


<!--more-->

- Code: `regnames`
- Since: v5.9.0


Here is an example bash command using the Regnames provider:

```bash
REGNAMES_LOGIN="xxx" \
REGNAMES_PASSWORD="yyy" \
lego run --dns regnames -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `REGNAMES_LOGIN` | Login |
| `REGNAMES_PASSWORD` | Password |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `REGNAMES_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `REGNAMES_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `REGNAMES_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `REGNAMES_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information



<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/regnames/regnames.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
