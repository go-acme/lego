---
title: "HTTP Providers"
date: 2019-03-03T16:39:46+01:00
draft: false
weight: 3
params:
  menuPre: '<i class="fa-solid fa-server"></i> '
---

The HTTP-01 challenge requires the challenge token to be served on `http://<domain>/.well-known/acme-challenge/<token>`.

HTTP providers define how lego publishes (or expects) this token.

{{% pages description="true" display="cards" %}}
