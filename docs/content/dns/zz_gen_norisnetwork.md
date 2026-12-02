---
title: "Noris Network"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: norisnetwork
dnsprovider:
  since:    "v5.9.0"
  code:     "norisnetwork"
  url:      "https://www.noris.de/en/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/norisnetwork/norisnetwork.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Noris Network](https://www.noris.de/en/).


<!--more-->

- Code: `norisnetwork`
- Since: v5.9.0


Here is an example bash command using the Noris Network provider:

```bash
NORISNETWORK_API_TOKEN="xxx" \
lego run --dns norisnetwork -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `NORISNETWORK_API_TOKEN` | API token |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `NORISNETWORK_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `NORISNETWORK_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `NORISNETWORK_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `NORISNETWORK_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information

- [API documentation](https://service-api.noris.net/v1/docs/)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/norisnetwork/norisnetwork.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
