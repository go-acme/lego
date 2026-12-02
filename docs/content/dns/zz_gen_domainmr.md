---
title: "Domain.MR"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: domainmr
dnsprovider:
  since:    "v5.9.0"
  code:     "domainmr"
  url:      "https://domain.mr/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/domainmr/domainmr.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Domain.MR](https://domain.mr/).


<!--more-->

- Code: `domainmr`
- Since: v5.9.0


Here is an example bash command using the Domain.MR provider:

```bash
DOMAINMR_LOGIN="xxx" \
DOMAINMR_PASSWORD="yyy" \
lego run --dns domainmr -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `DOMAINMR_LOGIN` | Login |
| `DOMAINMR_PASSWORD` | Password |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `DOMAINMR_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `DOMAINMR_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `DOMAINMR_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `DOMAINMR_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information



<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/domainmr/domainmr.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
