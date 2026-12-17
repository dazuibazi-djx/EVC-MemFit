# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ENv00yTuQuIHiVjEy5mWBhXgZB

## Parameters

Parameter generation took **1.07s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32808",
    "method": "GET",
    "query-params": "test=XSS&q=XSS&search=XSS&id=XSS&name=XSS&input=XSS",
    "keyword": "XSS",
    "concurrent": 5,
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32808
concurrent: 5
delay-seconds: 0
https: auto
keyword: XSS
max-body-size: 4096
method: GET
query-params: test=XSS&q=XSS&search=XSS&id=XSS&name=XSS&input=XSS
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
