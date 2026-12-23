---
title: "Memcached"
date: 2019-03-03T16:39:46+01:00
draft: false
weight: 5
---

This guide explains how to publish the HTTP-01 challenge tokens into Memcached servers.

<!--more-->

The Memcached provider publishes the challenge tokens into one or more [Memcached](https://memcached.org/) servers, where they can be served by the web server (ex: Nginx).
The challenge is written to all the specified servers, which makes the validation easier when your domain is hosted on a cluster of servers.

The key of each entry is the request path (`/.well-known/acme-challenge/<token>`).

## 1. Configure the web server

{{< tabs groupid="webservers" >}}
{{% tab title="Nginx" %}}

Add the following `location` to the `server` block listening on port 80 of your `nginx.conf`:

```nginx
location /.well-known/acme-challenge/ {
  set $memcached_key "$uri";
  memcached_pass 127.0.0.1:11211;
}
```

{{% /tab %}}
{{< /tabs >}}

## 2. Run lego

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

Execute the following command:

```bash
lego run -d 'example.com' --http --http.memcached-host 'localhost:11211'
```

The option can be repeated to write the challenge to several servers.

To know the available options, read the documentation: [run]({{% ref "references/ref-flags/#lego-run" %}}) and [HTTP01 flags]({{% ref "references/ref-flags/#flags-related-to-the-http-01-challenge" %}}).

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

Create a `.lego.yml` file with the following content:

```yaml
challenges:
  mychallenge:
    http:
      memcachedHosts:
        - localhost:11211

certificates:
  foo:
    challenge: mychallenge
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
