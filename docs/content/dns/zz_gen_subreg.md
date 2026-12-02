---
title: "Subreg"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: subreg
dnsprovider:
  since:    "v5.9.0"
  code:     "subreg"
  url:      "https://subreg.cz/en/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/subreg/subreg.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Subreg](https://subreg.cz/en/).


<!--more-->

- Code: `subreg`
- Since: v5.9.0


Here is an example bash command using the Subreg provider:

```bash
SUBREG_TOKEN="xxx" \
lego run --dns subreg -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `SUBREG_LOGIN` | Login (mutuality exclusive with token) |
| `SUBREG_PASSWORD` | Password (mutuality exclusive with token) |
| `SUBREG_TOKEN` | Token (recommended) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `SUBREG_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `SUBREG_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `SUBREG_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `SUBREG_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information



<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/subreg/subreg.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
