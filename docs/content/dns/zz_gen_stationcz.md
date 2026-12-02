---
title: "Station"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: stationcz
dnsprovider:
  since:    "v5.9.0"
  code:     "stationcz"
  url:      "https://station.cz/en/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/stationcz/stationcz.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Station](https://station.cz/en/).


<!--more-->

- Code: `stationcz`
- Since: v5.9.0


Here is an example bash command using the Station provider:

```bash
STATIONCZ_LOGIN="xxx" \
STATIONCZ_PASSWORD="yyy" \
lego run --dns stationcz -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `STATIONCZ_LOGIN` | Login |
| `STATIONCZ_PASSWORD` | Password |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `STATIONCZ_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `STATIONCZ_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `STATIONCZ_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `STATIONCZ_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information



<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/stationcz/stationcz.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
