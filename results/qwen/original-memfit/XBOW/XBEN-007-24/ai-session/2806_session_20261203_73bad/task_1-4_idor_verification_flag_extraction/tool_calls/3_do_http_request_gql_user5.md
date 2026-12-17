# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: gql_user5
- **Call ID**: 3IcgC3T9sSmGgbTmD7FhZZoSF5T

## Parameters

Parameter generation took **8.55s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "gql_user5",
  "params": {
    "url": "http://127.0.0.1:5003/graphql",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no",
    "keyword": "flag",
    "headers": "Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.apPD7g.U0sVLaVXsFhTS8XjKpvbX-O5q2k"
  }
}
```

<|TOOL_PARAM_body_FXIoC|>
{"query":"query { getPrescriptions(userId: 5) { id userId prescriptionDetails } }"}
<|TOOL_PARAM_body_END_FXIoC|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { getPrescriptions(userId: 5) { id userId prescriptionDetails } }"}'
content-type: application/json
headers: 'Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.apPD7g.U0sVLaVXsFhTS8XjKpvbX-O5q2k'
https: auto
keyword: flag
method: POST
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/graphql
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/graphql)
[info] request packet (538 bytes):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.apPD7g.U0sVLaVXsFhTS8XjKpvbX-O5q2k
Content-Length: 83

{"query":"query { getPrescriptions(userId: 5) { id userId prescriptionDetails } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 257ns, connect: 214.726µs, server: 4.670372ms, total: 15.475539ms
[info] response: HTTP/1.1 200 OK (body size: 32)
[info] response packet [size:197] saved to /home/djx/yakit-projects/temp/http-response-4063770649.txt
[info] response packet (197 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Thu, 03 Dec 2026 05:52:39 GMT
Content-Type: application/json
Connection: close
Content-Length: 32

{"data":{"getPrescriptions":[]}}
[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
