# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Call ID**: 3JXC25NpciVxy2wAaSR11QIDPCz

## Parameters

Parameter generation took **3.22s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32781/profile/1",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "no",
    "timeout": 10,
    "https": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32781/profile/1
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32781/profile/1)
[error] HTTP request failed: dial tcp 127.0.0.1:32781: connect: connection refused
``````````

## STDERR

(empty)
