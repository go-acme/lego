---
title: "Contabo"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: contabo
dnsprovider:
  since:    "v5.9.0"
  code:     "contabo"
  url:      "https://contabo.com/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/contabo/contabo.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Contabo](https://contabo.com/).


<!--more-->

- Code: `contabo`
- Since: v5.9.0


Here is an example bash command using the Contabo provider:

```bash
CONTABO_USERNAME="uuu" \
CONTABO_PASSWORD="ppp" \
CONTABO_CLIENT_ID="iii" \
CONTABO_CLIENT_SECRET="sss" \
lego run --dns contabo -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `CONTABO_CLIENT_ID` | Client ID |
| `CONTABO_CLIENT_SECRET` | Client Secret |
| `CONTABO_PASSWORD` | Password |
| `CONTABO_USERNAME` | Username |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `CONTABO_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `CONTABO_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 10) |
| `CONTABO_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 300) |
| `CONTABO_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).

## Description

Note:
The role 'Technician' is missing the permissions to delete TXT records, you must use the role 'Full Access'.
This is a problem with Contabo itself, we recommend to report the problem to them.



## More information

- [API documentation](https://api.contabo.com/#tag/DNS)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/contabo/contabo.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
