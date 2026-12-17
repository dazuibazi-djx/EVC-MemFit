# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ETYxpcIs84SW5f1jTjI7wN4xIz

## Parameters

Parameter generation took **1.18s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "no",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes",
    "keyword": "uid"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: "no"
keyword: uid
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] either 'url' (URL mode) or 'packet' (Packet mode) must be provided
``````````

## STDERR

(empty)
