---
title: "TLDS.Africa"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: tldsafrica
dnsprovider:
  since:    "v5.9.0"
  code:     "tldsafrica"
  url:      "https://tlds.africa/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/tldsafrica/tldsafrica.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [TLDS.Africa](https://tlds.africa/).


<!--more-->

- Code: `tldsafrica`
- Since: v5.9.0


Here is an example bash command using the TLDS.Africa provider:

```bash
TLDSAFRICA_LOGIN="xxx" \
TLDSAFRICA_PASSWORD="yyy" \
lego run --dns tldsafrica -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `TLDSAFRICA_LOGIN` | Login |
| `TLDSAFRICA_PASSWORD` | Password |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `TLDSAFRICA_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `TLDSAFRICA_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `TLDSAFRICA_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `TLDSAFRICA_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information



<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/tldsafrica/tldsafrica.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
