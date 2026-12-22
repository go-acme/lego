---
title: "SpaceWeb"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: spaceweb
dnsprovider:
  since:    "v5.11.0"
  code:     "spaceweb"
  url:      "https://sweb.ru/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/spaceweb/spaceweb.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [SpaceWeb](https://sweb.ru/).


<!--more-->

- Code: `spaceweb`
- Since: v5.11.0


Here is an example bash command using the SpaceWeb provider:

```bash
SPACEWEB_LOGIN="xxx" \
SPACEWEB_PASSWORD="yyy" \
lego run --dns spaceweb -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `SPACEWEB_LOGIN` | Account login |
| `SPACEWEB_PASSWORD` | Account password |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `SPACEWEB_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `SPACEWEB_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 30) |
| `SPACEWEB_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 600) |
| `SPACEWEB_TOTP_SECRET` | TOTP secret (required only if the two-factor authentication is enabled) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).

## Two-factor authentication

If the two-factor authentication (TOTP) is enabled on the account, the TOTP secret (`SPACEWEB_TOTP_SECRET`) is required.

The secret can be found in the control panel: "Profile" → "Security" → "Show key" (next to the enabled TOTP).



## More information

- [API documentation](https://apidoc.sweb.ru/domains/dns)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/spaceweb/spaceweb.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
