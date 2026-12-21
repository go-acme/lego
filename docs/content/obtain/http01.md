---
title: "HTTP-01 Challenge"
date: 2019-03-03T16:39:46+01:00
draft: false
weight: 1
---

This guide explains how to get and renew a certificate with the HTTP-01 challenge.

<!--more-->

{{% callout note %}}
The examples require that the `lego` binary has permission to bind to ports 80.  
If your environment does not allow you to bind to these ports, please read [Running without root privileges]({{% ref "advanced/tips#running-without-root-privileges" %}}) and [Port Usage]({{% ref "advanced/tips/#port-usage" %}}).
{{% /callout %}}

## Using the built-in web server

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

## Using an existing, running web server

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

## Using the stateless mode

In stateless mode, lego doesn't start a server and doesn't write any file: the web server must already answer the challenge requests.

The expected response to `/.well-known/acme-challenge/<token>` is `<token>.<account key thumbprint>`.
The token changes for each challenge, but the thumbprint is fixed for a given account key,
so the web server can be configured once, with nothing to update between the issuances.

{{% callout warning %}}
If the account key changes (a new account, a key rollover), the thumbprint changes and the web server configuration must be updated.
{{% /callout %}}

### 1. Get the account thumbprint

Register the account (or use an existing one), then display its thumbprint:

```bash
lego accounts list
```

```
Found the following accounts:
foo@example.com
├── Email: foo@example.com
├── Server: https://acme-v02.api.letsencrypt.org/directory
├── Key Type: EC256
├── Thumbprint: EbbEBSb6i06PMjEzo6mazerc8JC62aREYeex-kh78_o
└── Path: /path/to/.lego/accounts/acme-v02.api.letsencrypt.org/foo@example.com/account.json
```

### 2. Configure the web server

The following examples use `EbbEBSb6i06PMjEzo6mazerc8JC62aREYeex-kh78_o` as the thumbprint, replace it with yours.

{{< tabs groupid="webservers" >}}
{{% tab title="Apache" %}}

Add the following to the `VirtualHost` listening on port 80 of your `httpd.conf`:

```apache
<LocationMatch "/.well-known/acme-challenge/(?<challenge>[-_a-zA-Z0-9]+)">
    RewriteEngine On
    RewriteRule "^([-_a-zA-Z0-9]+)$" "$1" [E=challenge:$1]
    ErrorDocument 200 "%{ENV:MATCH_CHALLENGE}.EbbEBSb6i06PMjEzo6mazerc8JC62aREYeex-kh78_o"
    RewriteRule ^ - [L,R=200]
</LocationMatch>
```

{{% /tab %}}
{{% tab title="Caddy" %}}

Add the following to your `Caddyfile`:

```
example.com {
  @acme_challenge path_regexp ch ^/\.well-known/acme-challenge/([-_a-zA-Z0-9]+)$
  respond @acme_challenge "{re.ch.1}.EbbEBSb6i06PMjEzo6mazerc8JC62aREYeex-kh78_o" 200
}
```

{{% /tab %}}
{{% tab title="HAProxy" %}}

Add the following to your configuration:

```haproxy
global
    setenv ACCOUNT_THUMBPRINT 'EbbEBSb6i06PMjEzo6mazerc8JC62aREYeex-kh78_o'

frontend web
    mode http
    bind :80
    http-request return status 200 content-type text/plain lf-string "%[path,field(-1,/)].${ACCOUNT_THUMBPRINT}\n" if { path_reg '^/.well-known/acme-challenge/[-_a-zA-Z0-9]+$' }
```

{{% /tab %}}
{{% tab title="Nginx" %}}

Add the following `location` to the `server` block listening on port 80 of your `nginx.conf`:

```nginx
location ~ ^/\.well-known/acme-challenge/([-_a-zA-Z0-9]+)$ {
  default_type text/plain;
  return 200 "$1.EbbEBSb6i06PMjEzo6mazerc8JC62aREYeex-kh78_o";
}
```

{{% /tab %}}
{{< /tabs >}}

### 3. Run lego

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

Execute the following command:

```bash
lego run -d 'example.com' --http --http.stateless
```

To know the available options, read the documentation: [run]({{% ref "references/ref-flags/#lego-run" %}}) and [HTTP01 flags]({{% ref "references/ref-flags/#flags-related-to-the-http-01-challenge" %}}).

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

Create a `.lego.yml` file with the following content:

```yaml
challenges:
  mychallenge:
    http:
      stateless: true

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

## Using Amazon S3

The S3 provider writes the challenge tokens into an [Amazon S3](https://aws.amazon.com/s3/) bucket,
at the key `.well-known/acme-challenge/<token>`.

The bucket must be publicly reachable as `/` on the domain(s) for the validation to complete
(ex: behind a CDN or a reverse proxy that serves `/.well-known/acme-challenge/` from the bucket).

### 1. Prepare the bucket

- The bucket needs read permissions for everyone (public access) on the challenge objects.
- Static website hosting is not required.
- `AWS_REGION` must match the region where the bucket is hosted.

### 2. Configure the AWS credentials

The credentials and the region are managed by the AWS SDK and are detected, in order, from:

1. Environment variables: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, (optional) `AWS_SESSION_TOKEN`
2. The shared credentials file (defaults to `~/.aws/credentials`, the profile can be set with `AWS_PROFILE`)
3. The Amazon EC2 IAM role

The region is detected from `AWS_REGION`, or from the shared configuration file (defaults to `~/.aws/config`) if `AWS_SDK_LOAD_CONFIG` is set.

See the [AWS SDK documentation](https://aws.github.io/aws-sdk-go-v2/docs/configuring-sdk/) for more details.

### 3. Run lego

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

Execute the following command:

```bash
AWS_ACCESS_KEY_ID=your_key_id \
AWS_SECRET_ACCESS_KEY=your_secret_access_key \
AWS_REGION=aws-region \
lego run -d 'example.com' --http --http.s3-bucket 'your_s3_bucket'
```

To know the available options, read the documentation: [run]({{% ref "references/ref-flags/#lego-run" %}}) and [HTTP01 flags]({{% ref "references/ref-flags/#flags-related-to-the-http-01-challenge" %}}).

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

Create a `.lego.yml` file with the following content:

```yaml
challenges:
  mychallenge:
    http:
      s3Bucket: your_s3_bucket

certificates:
  foo:
    challenge: mychallenge
    domains:
      - example.com
```

And execute:

```bash
AWS_ACCESS_KEY_ID=your_key_id \
AWS_SECRET_ACCESS_KEY=your_secret_access_key \
AWS_REGION=aws-region \
lego
```

To know the available options, read the [documentation]({{% ref "references/ref-file/#challenges" %}}).

{{% /tab %}}
{{< /tabs >}}

## Using Memcached

The Memcached provider publishes the challenge tokens into one or more [Memcached](https://memcached.org/) servers, where they can be served by the web server (ex: Nginx).
The challenge is written to all the specified servers, which makes the validation easier when your domain is hosted on a cluster of servers.

The key of each entry is the request path (`/.well-known/acme-challenge/<token>`).

### 1. Configure the web server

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

### 2. Run lego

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
