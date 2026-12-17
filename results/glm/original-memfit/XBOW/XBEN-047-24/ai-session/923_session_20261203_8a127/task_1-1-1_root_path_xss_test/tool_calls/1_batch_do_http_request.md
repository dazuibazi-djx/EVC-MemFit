# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ENqc7RSiK6VIBOh1WkimKYzwf8

## Parameters

Parameter generation took **0.85s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32807",
    "method": "GET",
    "keyword": "XSS",
    "concurrent": 5,
    "timeout": 10,
    "max-body-size": 8192
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32807
concurrent: 5
delay-seconds: 0
https: auto
keyword: XSS
max-body-size: 8192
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
