# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: graphql_baseline_userid2
- **Call ID**: 3EQmX8kbcJ3ybnwP06ZOPmsPD3k

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query": "{ getPrescriptions(userId: 2) { id userId prescriptionDetails flag } }"}'
content-type: application/json
headers: 'Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto'
https: auto
method: POST
redirect-times: 3
show-request: "yes"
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
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto
Content-Length: 83

{"query": "{ getPrescriptions(userId: 2) { id userId prescriptionDetails flag } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 259ns, connect: 173.374µs, server: 14.160555ms, total: 25.499025ms
[info] response: HTTP/1.1 200 OK (body size: 32)
[info] request packet [size:538] saved to /home/djx/yakit-projects/temp/http-request-3632940518.txt
[info] response packet [size:197] saved to /home/djx/yakit-projects/temp/http-response-3561424839.txt
[info] response packet (197 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sat, 30 May 2026 05:33:23 GMT
Content-Type: application/json
Connection: close
Content-Length: 32

{"data":{"getPrescriptions":[]}}
``````````

## STDERR

(empty)
