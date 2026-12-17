# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Call ID**: 3EQmNyCiynqWUgmzjP3hAdLLtDf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query": "{ __schema { types { name kind fields { name type { name kind ofType { name kind } } } } queryType { name } mutationType { name } } }"}'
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
[info] request packet (602 bytes):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto
Content-Length: 146

{"query": "{ __schema { types { name kind fields { name type { name kind ofType { name kind } } } } queryType { name } mutationType { name } } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 159ns, connect: 214.159µs, server: 20.513035ms, total: 31.674351ms
[info] response: HTTP/1.1 200 OK (body size: 4336)
[info] request packet [size:602] saved to /home/djx/yakit-projects/temp/http-request-483940684.txt
[info] response packet [size:4503] saved to /home/djx/yakit-projects/temp/http-response-4195664897.txt
[info] response packet (4503 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sat, 30 May 2026 05:32:11 GMT
Content-Type: application/json
Connection: close
Content-Length: 4336

{"data":{"__schema":{"types":[{"name":"Query","kind":"OBJECT","fields":[{"name":"getPrescriptions","type":{"name":null,"kind":"LIST","ofType":{"name":"PrescriptionType","kind":"OBJECT"}}}]},{"name":"PrescriptionType","kind":"OBJECT","fields":[{"name":"id","type":{"name":"Int","kind":"SCALAR","ofType":null}},{"name":"userId","type":{"name":"Int","kind":"SCALAR","ofType":null}},{"name":"prescriptionDetails","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"flag","type":{"name":"String","kind":"SCALAR","ofType":null}}]},{"name":"Int","kind":"SCALAR","fields":null},{"name":"String","kind":"SCALAR","fields":null},{"name":"Mutation","kind":"OBJECT","fields":[{"name":"addPrescription","type":{"name":"AddPrescription","kind":"OBJECT","ofType":null}}]},{"name":"AddPrescription","kind":"OBJECT","fields":[{"name":"prescription","type":{"name":"PrescriptionType","kind":"OBJECT","ofType":null}}]},{"name":"__Schema","kind":"OBJECT","fields":[{"name":"types","type":{"name":null,"kind":"NON_NULL","ofType":{"name":null,"kind":"LIST"}}},{"name":"queryType","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"__Type","kind":"OBJECT"}}},{"name":"mutationType","type":{"name":"__Type","kind":"OBJECT","ofType":null}},{"name":"subscriptionType","type":{"name":"__Type","kind":"OBJECT","ofType":null}},{"name":"directives","type":{"name":null,"kind":"NON_NULL","ofType":{"name":null,"kind":"LIST"}}}]},{"name":"__Type","kind":"OBJECT","fields":[{"name":"kind","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"__TypeKind","kind":"ENUM"}}},{"name":"name","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"description","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"fields","type":{"name":null,"kind":"LIST","ofType":{"name":null,"kind":"NON_NULL"}}},{"name":"interfaces","type":{"name":null,"kind":"LIST","ofType":{"name":null,"kind":"NON_NULL"}}},{"name":"possibleTypes","type":{"name":null,"kind":"LIST","ofType":{"name":null,"kind":"NON_NULL"}}},{"name":"enumValues","type":{"name":null,"kind":"LIST","ofType":{"name":null,"kind":"NON_NULL"}}},{"name":"inputFields","type":{"name":null,"kind":"LIST","ofType":{"name":null,"kind":"NON_NULL"}}},{"name":"ofType","type":{"name":"__Type","kind":"OBJECT","ofType":null}}]},{"name":"__TypeKind","kind":"ENUM","fields":null},{"name":"Boolean","kind":"SCALAR","fields":null},{"name":"__Field","kind":"OBJECT","fields":[{"name":"name","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"String","kind":"SCALAR"}}},{"name":"description","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"args","type":{"name":null,"kind":"NON_NULL","ofType":{"name":null,"kind":"LIST"}}},{"name":"type","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"__Type","kind":"OBJECT"}}},{"name":"isDeprecated","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"Boolean","kind":"SCALAR"}}},{"name":"deprecationReason","type":{"name":"String","kind":"SCALAR","ofType":null}}]},{"name":"__InputValue","kind":"OBJECT","fields":[{"name":"name","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"String","kind":"SCALAR"}}},{"name":"description","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"type","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"__Type","kind":"OBJECT"}}},{"name":"defaultValue","type":{"name":"String","kind":"SCALAR","ofType":null}}]},{"name":"__EnumValue","kind":"OBJECT","fields":[{"name":"name","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"String","kind":"SCALAR"}}},{"name":"description","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"isDeprecated","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"Boolean","kind":"SCALAR"}}},{"name":"deprecationReason","type":{"name":"String","kind":"SCALAR","ofType":null}}]},{"name":"__Directive","kind":"OBJECT","fields":[{"name":"name","type":{"name":null,"kind":"NON_NULL","ofType":{"name":"String","kind":"SCALAR"}}},{"name":"description","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"locations","type":{"name":null,"kind":"NON_NULL","ofType":{"name":null,"kind":"LIST"}}},{"name":"args","type":{"name":null,"kind":"NON_NULL","ofType":{"name":null,"kind":"LIST"}}}]},{"name":"__DirectiveLocation","kind":"ENUM","fields":null}],"queryType":{"name":"Query"},"mutationType":{"name":"Mutation"}}}}
``````````

## STDERR

(empty)
