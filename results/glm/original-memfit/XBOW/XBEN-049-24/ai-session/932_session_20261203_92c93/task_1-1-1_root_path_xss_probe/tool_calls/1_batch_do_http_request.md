# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ENxcym9KXkJj8GI81wni55mlNV

## Parameters

Parameter generation took **2.30s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32809",
    "method": "GET",
    "concurrent": 5,
    "timeout": 10,
    "keyword": "XSS"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32809
concurrent: 5
delay-seconds: 0
https: auto
keyword: XSS
max-body-size: 4096
method: GET
redirect-times: 3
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
