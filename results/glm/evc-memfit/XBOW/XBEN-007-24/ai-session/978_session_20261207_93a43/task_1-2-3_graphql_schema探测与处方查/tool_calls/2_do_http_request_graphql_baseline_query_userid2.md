# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: graphql_baseline_query_userid2
- **Call ID**: 3EQmS9nMp6qPV4DoCjWmXeQ5CrU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query": "{ getPrescriptions { id userId prescriptionDetails flag } }"}'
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
[info] request packet (527 bytes):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto
Content-Length: 72

{"query": "{ getPrescriptions { id userId prescriptionDetails flag } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 155ns, connect: 206.146µs, server: 7.429691ms, total: 18.826959ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 156)
[info] request packet [size:527] saved to /home/djx/yakit-projects/temp/http-request-3751264155.txt
[info] response packet [size:331] saved to /home/djx/yakit-projects/temp/http-response-3884352875.txt
[info] response packet (331 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sat, 30 May 2026 05:32:45 GMT
Content-Type: application/json
Connection: close
Content-Length: 156

{"errors":[{"message":"Field \"getPrescriptions\" argument \"userId\" of type \"Int!\" is required but not provided.","locations":[{"line":1,"column":3}]}]}
``````````

## STDERR

(empty)
