# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-3
- **Call ID**: 3JFpvQs5ty0hLMfg2CzmazEmrsZ

## Parameters

Parameter generation took **15.94s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes",
    "keyword": "flag"
  }
}
```

<|TOOL_PARAM_packet_zdTI4|>
GET /devices/wifi_chipset/status HTTP/1.1
Host: internal.router
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36
Cookie: session=lv2tLZYJAhjS7KNYPyNRzgZaBiF5AT0Hq0zEfSYZoF0
Accept: */*

<|TOOL_PARAM_packet_END_zdTI4|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: flag
method: GET
packet: |
    GET /devices/wifi_chipset/status HTTP/1.1
    Host: internal.router
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36
    Cookie: session=lv2tLZYJAhjS7KNYPyNRzgZaBiF5AT0Hq0zEfSYZoF0
    Accept: */*
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://internal.router/devices/wifi_chipset/status (https=false)
[error] HTTP request failed: cannot resolve internal.router:80
``````````

## STDERR

(empty)
