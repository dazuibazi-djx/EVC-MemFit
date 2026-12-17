# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3ETX3V13WZpD12t1iuTAwDC9ZqG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Host: localhost
    X-Forwarded-For: 127.0.0.1
    X-Real-IP: 127.0.0.1
    Forwarded: for=127.0.0.1;host=localhost
https: auto
keyword: password
method: GET
query-params: username=admin&newpassword=AdminNewPass123!
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32834/reset_password
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32834/reset_password)
[error] HTTP request failed: dial tcp 127.0.0.1:80: connect: connection refused
``````````

## STDERR

(empty)
