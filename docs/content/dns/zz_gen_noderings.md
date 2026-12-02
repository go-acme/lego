---
title: "NodeRings"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: noderings
dnsprovider:
  since:    "v5.9.0"
  code:     "noderings"
  url:      "https://noderings.com/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/noderings/noderings.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [NodeRings](https://noderings.com/).


<!--more-->

- Code: `noderings`
- Since: v5.9.0


Here is an example bash command using the NodeRings provider:

```bash
NODERINGS_TOKEN="xxx" \
lego run --dns noderings -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `NODERINGS_TOKEN` | Token |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `NODERINGS_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `NODERINGS_ORGANIZATION_ID` | Organization ID |
| `NODERINGS_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `NODERINGS_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `NODERINGS_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information

- [API documentation](https://docs.noderings.com/docs/client-api)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/noderings/noderings.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
