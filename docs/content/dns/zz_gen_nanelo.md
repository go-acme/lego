---
title: "Nanelo"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: nanelo
dnsprovider:
  since:    "v5.9.0"
  code:     "nanelo"
  url:      "https://nanelo.com"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/nanelo/nanelo.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Nanelo](https://nanelo.com).


<!--more-->

- Code: `nanelo`
- Since: v5.9.0


Here is an example bash command using the Nanelo provider:

```bash
NANELO_API_KEY="xxxxxxxxxxxxxxxxxxxxx" \
lego run --dns nanelo -d '*.example.com' -d example.com
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `NANELO_API_KEY` | API key |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `NANELO_HTTP_TIMEOUT` | API request timeout in seconds (Default: 30) |
| `NANELO_POLLING_INTERVAL` | Time between DNS propagation check in seconds (Default: 2) |
| `NANELO_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation in seconds (Default: 60) |
| `NANELO_TTL` | The TTL of the TXT record used for the DNS challenge in seconds (Default: 120) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information

- [API documentation](https://nanelo.com/docs)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/nanelo/nanelo.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
