# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3EQY7AGBNpdS22QMJEegt2UCpYR

## Parameters

Parameter generation took **7.60s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32814",
    "method": "POST",
    "content-type": "application/json",
    "concurrent": 9,
    "timeout": 10,
    "regexp-match": "(token|session|jwt|access_token|cookie)",
    "include-code": "200,201"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32814
concurrent: 9
content-type: application/json
delay-seconds: 0
https: auto
include-code: 200,201
max-body-size: 4096
method: POST
redirect-times: 3
regexp-match: (token|session|jwt|access_token|cookie)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] no valid paths provided
``````````

## STDERR

(empty)
