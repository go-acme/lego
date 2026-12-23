---
title: "HTTP-01 Challenge"
date: 2019-03-03T16:39:46+01:00
draft: false
weight: 1
---

This guide explains how to get and renew a certificate with the HTTP-01 challenge.

<!--more-->

## Using the built-in web server

{{% callout note %}}
The examples require that the `lego` binary has permission to bind to ports 80.  
If your environment does not allow you to bind to these ports, please read [Running without root privileges]({{% ref "advanced/tips#running-without-root-privileges" %}}) and [Port Usage]({{% ref "advanced/tips/#port-usage" %}}).
{{% /callout %}}

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

Execute the following command:

```bash
lego run -d 'example.com' --http
```

To know the available options, read the documentation: [run]({{% ref "references/ref-flags/#lego-run" %}}) and [HTTP01 flags]({{% ref "references/ref-flags/#flags-related-to-the-http-01-challenge" %}}).

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

Create a `.lego.yml` file with the following content:

```yaml
certificates:
  foo:
    challenge: http-01
    domains:
      - example.com
```

And execute:

```bash
lego
```

To know the available options, read the [documentation]({{% ref "references/ref-file/#challenges" %}}).

{{% /tab %}}
{{< /tabs >}}

## Other ways to serve the challenge

To use an external web server, the stateless mode, Amazon S3, or Memcached, see [HTTP Providers]({{% ref "http" %}}).
The built-in web server is also described in [Built-in Web Server]({{% ref "http/builtin" %}}).
