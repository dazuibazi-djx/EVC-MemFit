# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Call ID**: 3IcgPSRQKycBo01d8fHwS9FnNcH

## Parameters

Parameter generation took **7.40s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "method": "POST",
    "url": "http://127.0.0.1:5003/graphql",
    "content-type": "application/json",
    "headers": "Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.apPD7g.U0sVLaVXsFhTS8XjKpvbX-O5q2k",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~2s, 返回userId=2的处方数据作为基线对照"
}

<|TOOL_PARAM_body_ONJna|>
{"query":"query { getPrescriptions(userId: 2) { id userId prescriptionDetails } }"}
<|TOOL_PARAM_body_END_ONJna|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { getPrescriptions(userId: 2) { id userId prescriptionDetails } }"}'
content-type: application/json
headers: 'Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.apPD7g.U0sVLaVXsFhTS8XjKpvbX-O5q2k'
https: auto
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

{"query":"query { getPrescriptions(userId: 2) { id userId prescriptionDetails } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 215ns, connect: 337.059µs, server: 11.493785ms, total: 23.308128ms
[info] response: HTTP/1.1 200 OK (body size: 32)
[info] response packet [size:197] saved to /home/djx/yakit-projects/temp/http-response-3959897346.txt
[info] response packet (197 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Thu, 03 Dec 2026 05:54:21 GMT
Content-Type: application/json
Connection: close
Content-Length: 32

{"data":{"getPrescriptions":[]}}
``````````

## STDERR

(empty)
