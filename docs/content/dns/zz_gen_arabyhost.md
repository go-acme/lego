---
title: "ArabyHost"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: arabyhost
dnsprovider:
  since:    "v5.11.0"
  code:     "arabyhost"
  url:      "https://arabyhost.com/en/"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/arabyhost/arabyhost.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [ArabyHost](https://arabyhost.com/en/).


<!--more-->

- Code: `arabyhost`
- Since: v5.11.0


Here is an example bash command using the ArabyHost provider:

```bash
ARABYHOST_API_KEY="xxxxxxxxxxxxxxxxxxxxx" \
lego run --dns arabyhost -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `ARABYHOST_API_KEY` | The API key from the Domain API page of the ArabyHost panel |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `ARABYHOST_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `ARABYHOST_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 30) |
| `ARABYHOST_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 1200) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information

- [API documentation](https://arabyhost.com/en/domain-reseller/docs/)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/arabyhost/arabyhost.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
