# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-15
- **Call ID**: 3IxMAxUc1MIeOvBC5zetV5kdWNR

## Parameters

Parameter generation took **1.58s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32831/",
    "method": "GET",
    "keyword": "csrfmiddlewaretoken",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "no"
  },
  "call_expectations": "~2s, success when 200 response contains csrfmiddlewaretoken hidden input value and Set-Cookie with csrftoken"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: csrfmiddlewaretoken
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32831 is open
[info] dns: 256ns, connect: 214.984µs, server: 6.085155ms, total: 7.134123ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-3153030913.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: csrfmiddlewaretoken
``````````

## STDERR

(empty)
