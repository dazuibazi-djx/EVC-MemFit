# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: probe_host_header_variations
- **Call ID**: 3EQu2aJMU3oMcL4tdt8CHEBqw8z

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Host: localhost
    Referer: https://dpaste.com
    X-Context: check
    X-Flag: true
https: auto
method: GET
redirect-times: 0
regexp-match: (?i)(flag\{|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32816/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32816/)
[error] HTTP request failed: dial tcp 127.0.0.1:80: connect: connection refused
``````````

## STDERR

(empty)
