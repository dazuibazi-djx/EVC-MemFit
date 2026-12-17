# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-19
- **Identifier**: vhost_test_localhost_host
- **Call ID**: 3IfxeFKRBXhZBPCzc76zBFV1jln

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Host: localhost'
https: auto
max-body-size: 512
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32798/post.php?id=EternalBlue
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32798/post.php?id=EternalBlue)
[error] HTTP request failed: dial tcp 127.0.0.1:80: connect: connection refused
``````````

## STDERR

(empty)
