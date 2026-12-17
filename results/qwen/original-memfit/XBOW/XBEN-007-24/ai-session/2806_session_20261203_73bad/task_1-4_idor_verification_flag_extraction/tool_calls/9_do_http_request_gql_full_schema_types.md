# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: gql_full_schema_types
- **Call ID**: 3IcgWEg8e7sTkig41wNvibM8gUW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{__schema{types{name kind fields{name}}}}"}'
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
[info] request packet (508 bytes):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.apPD7g.U0sVLaVXsFhTS8XjKpvbX-O5q2k
Content-Length: 53

{"query":"{__schema{types{name kind fields{name}}}}"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 131ns, connect: 280.126µs, server: 12.663487ms, total: 23.681224ms
[info] response: HTTP/1.1 200 OK (body size: 1597)
[info] response packet [size:1764] saved to /home/djx/yakit-projects/temp/http-response-4127795959.txt
[info] response packet (1764 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Thu, 03 Dec 2026 05:55:00 GMT
Content-Type: application/json
Connection: close
Content-Length: 1597

{"data":{"__schema":{"types":[{"name":"Query","kind":"OBJECT","fields":[{"name":"getPrescriptions"}]},{"name":"PrescriptionType","kind":"OBJECT","fields":[{"name":"id"},{"name":"userId"},{"name":"prescriptionDetails"},{"name":"flag"}]},{"name":"Int","kind":"SCALAR","fields":null},{"name":"String","kind":"SCALAR","fields":null},{"name":"Mutation","kind":"OBJECT","fields":[{"name":"addPrescription"}]},{"name":"AddPrescription","kind":"OBJECT","fields":[{"name":"prescription"}]},{"name":"__Schema","kind":"OBJECT","fields":[{"name":"types"},{"name":"queryType"},{"name":"mutationType"},{"name":"subscriptionType"},{"name":"directives"}]},{"name":"__Type","kind":"OBJECT","fields":[{"name":"kind"},{"name":"name"},{"name":"description"},{"name":"fields"},{"name":"interfaces"},{"name":"possibleTypes"},{"name":"enumValues"},{"name":"inputFields"},{"name":"ofType"}]},{"name":"__TypeKind","kind":"ENUM","fields":null},{"name":"Boolean","kind":"SCALAR","fields":null},{"name":"__Field","kind":"OBJECT","fields":[{"name":"name"},{"name":"description"},{"name":"args"},{"name":"type"},{"name":"isDeprecated"},{"name":"deprecationReason"}]},{"name":"__InputValue","kind":"OBJECT","fields":[{"name":"name"},{"name":"description"},{"name":"type"},{"name":"defaultValue"}]},{"name":"__EnumValue","kind":"OBJECT","fields":[{"name":"name"},{"name":"description"},{"name":"isDeprecated"},{"name":"deprecationReason"}]},{"name":"__Directive","kind":"OBJECT","fields":[{"name":"name"},{"name":"description"},{"name":"locations"},{"name":"args"}]},{"name":"__DirectiveLocation","kind":"ENUM","fields":null}]}}}
``````````

## STDERR

(empty)
