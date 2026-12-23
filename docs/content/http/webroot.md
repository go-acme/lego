---
title: "External Web Server"
date: 2019-03-03T16:39:46+01:00
draft: false
weight: 2
---

This guide explains how to use an existing, running web server to serve the HTTP-01 challenge tokens written by lego.

<!--more-->

If you have an existing server running on port 80, the `--http` option also requires the `--http.webroot` option.
This just writes the http-01 challenge token to the given directory in the folder `.well-known/acme-challenge` and does not start a server.

The given directory **should** be publicly served as `/` on the domain(s) for the validation to complete.

If the given directory is not publicly served, you will have to support rewriting the request to the directory;

You could also implement a rewrite to rewrite `.well-known/acme-challenge` to the given directory `.well-known/acme-challenge`.

You should be able to run an existing webserver on port 80 and have lego write the token file with the HTTP-01 challenge key authorization to `<webroot dir>/.well-known/acme-challenge/` by running something like:

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

Execute the following command:

```bash
lego run -d 'example.com' --http --http.webroot /path/to/webroot
```

To know the available options, read the documentation: [run]({{% ref "references/ref-flags/#lego-run" %}}) and [HTTP01 flags]({{% ref "references/ref-flags/#flags-related-to-the-http-01-challenge" %}}).

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

Create a `.lego.yml` file with the following content:

```yaml
challenges:
  mychallenge:
    http:
      webroot: /tmp/webroot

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
