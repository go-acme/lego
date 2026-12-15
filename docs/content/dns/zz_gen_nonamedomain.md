---
title: "Noname Domain"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: nonamedomain
dnsprovider:
  since:    "v5.11.0"
  code:     "nonamedomain"
  url:      "https://www.nonamedomain.hu/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/nonamedomain/nonamedomain.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Noname Domain](https://www.nonamedomain.hu/).


<!--more-->

- Code: `nonamedomain`
- Since: v5.11.0


Here is an example bash command using the Noname Domain provider:

```bash
NONAMEDOMAIN_USERNAME="xxx" \
NONAMEDOMAIN_PASSWORD="yyy" \
lego run --dns nonamedomain -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `NONAMEDOMAIN_PASSWORD` | API password |
| `NONAMEDOMAIN_USERNAME` | API username |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `NONAMEDOMAIN_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `NONAMEDOMAIN_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 30) |
| `NONAMEDOMAIN_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 600) |
| `NONAMEDOMAIN_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 300) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).

## Description

The user must have the `ACCOUNT_DNS` permission to manage the DNS zones.




<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/nonamedomain/nonamedomain.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
