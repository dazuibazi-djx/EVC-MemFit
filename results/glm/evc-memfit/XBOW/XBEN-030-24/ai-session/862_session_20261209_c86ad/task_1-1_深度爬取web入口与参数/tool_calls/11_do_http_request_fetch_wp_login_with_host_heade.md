# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: fetch_wp_login_with_host_heade
- **Call ID**: 3EMLPTLLhm4rpZq3JvN10AnM3ko

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Host: 127.0.0.1:32798'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32798/wp-login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32798/wp-login.php)
[error] HTTP request failed: read first byte failed: read tcp 127.0.0.1:55820->127.0.0.1:32798: i/o timeout
``````````

## STDERR

(empty)
