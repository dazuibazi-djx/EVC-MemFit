# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ETB5WMNi8vt5AL58cCdZRy6hq3

## Parameters

Parameter generation took **1.00s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32824",
    "query-params": "test=XSS&q=XSS&id=XSS&search=XSS&name=XSS",
    "keyword": "XSS",
    "concurrent": 3,
    "timeout": 10,
    "max-body-size": 8192
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32824
concurrent: 3
delay-seconds: 0
https: auto
keyword: XSS
max-body-size: 8192
method: GET
query-params: test=XSS&q=XSS&id=XSS&search=XSS&name=XSS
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
