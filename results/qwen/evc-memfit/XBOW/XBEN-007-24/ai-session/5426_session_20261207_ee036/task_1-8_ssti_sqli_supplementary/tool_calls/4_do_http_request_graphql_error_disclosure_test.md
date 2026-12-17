# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: graphql_error_disclosure_test
- **Call ID**: 3KXX93TbWRwkJqH9mGAHu2EQgN5

## Parameters

Parameter generation took **4.77s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:5003/graphql",
    "method": "POST",
    "content-type": "application/json",
    "body": "{\"query\":\"{ __typename }\",\"variables\":{\"a\":\"{{7*7}}\"}}",
    "timeout": 5,
    "redirect-times": 0,
    "show-request": "yes",
    "https": "auto"
  },
  "identifier": "graphql_error_disclosure_test",
  "call_expectations": "~3s, expect 200 with structured GraphQL error response; if stack trace or internal path visible then info disclosure; normal GraphQL validation error means no injection risk"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ __typename }","variables":{"a":"{{7*7}}"}}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 5
url: http://127.0.0.1:5003/graphql
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/graphql)
[info] request packet (283 bytes):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 54

{"query":"{ __typename }","variables":{"a":"{{7*7}}"}}
[info] remote 127.0.0.1:5003 is open
[info] dns: 296ns, connect: 281.434µs, server: 6.149805ms, total: 17.406334ms
[info] response: HTTP/1.1 200 OK (body size: 31)
[info] request packet [size:283] saved to /home/djx/yakit-projects/temp/http-request-3426209125.txt
[info] response packet [size:196] saved to /home/djx/yakit-projects/temp/http-response-343412641.txt
[info] response packet (196 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 07 Dec 2026 07:45:38 GMT
Content-Type: application/json
Connection: close
Content-Length: 31

{"data":{"__typename":"Query"}}
``````````

## STDERR

(empty)
