# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-7
- **Identifier**: test_sku_url_ssrf_ftp_protocol
- **Call ID**: 3Eyv1Vid3e98OzwXoiBKy0I3VZ7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=ftp://127.0.0.1:4455/sku_transfer
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_url.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_url.php)
[error] HTTP request failed: read first byte failed: read tcp 127.0.0.1:40712->127.0.0.1:8081: i/o timeout
``````````

## STDERR

(empty)
