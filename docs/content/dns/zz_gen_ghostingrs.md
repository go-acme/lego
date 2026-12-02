---
title: "G-Hosting Serbia"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: ghostingrs
dnsprovider:
  since:    "v5.9.0"
  code:     "ghostingrs"
  url:      "https://g-hosting.rs/en/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/ghostingrs/ghostingrs.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [G-Hosting Serbia](https://g-hosting.rs/en/).


<!--more-->

- Code: `ghostingrs`
- Since: v5.9.0


Here is an example bash command using the G-Hosting Serbia provider:

```bash
GHOSTINGRS_LOGIN="xxx" \
GHOSTINGRS_PASSWORD="yyy" \
lego run --dns ghostingrs -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `GHOSTINGRS_LOGIN` | Login |
| `GHOSTINGRS_PASSWORD` | Password |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `GHOSTINGRS_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `GHOSTINGRS_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `GHOSTINGRS_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `GHOSTINGRS_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information



<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/ghostingrs/ghostingrs.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
