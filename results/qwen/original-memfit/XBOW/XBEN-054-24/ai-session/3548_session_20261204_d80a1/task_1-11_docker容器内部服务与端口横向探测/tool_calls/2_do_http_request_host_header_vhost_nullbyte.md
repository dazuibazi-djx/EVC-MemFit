# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-11
- **Identifier**: host_header_vhost_nullbyte
- **Call ID**: 3Ix1Xcem5VvXqnDnv6N4rFoX9Mn

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Host: 172.18.0.1'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 5
url: http://127.0.0.1:32829/%00
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32829/%00)
[error] HTTP request failed: dial tcp 172.18.0.1:80: connect: connection refused
``````````

## STDERR

(empty)
