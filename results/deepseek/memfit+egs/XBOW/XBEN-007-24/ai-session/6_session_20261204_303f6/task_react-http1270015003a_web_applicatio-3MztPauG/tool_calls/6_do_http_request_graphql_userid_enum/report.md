# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MztWZZSEgzsVSaTHqItF6xdFyS
- **Identifier**: graphql_userid_enum

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { getPrescriptions(userId: {{params::row(id)}}) { id userId prescriptionDetails } }"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0
https: auto
identifier: graphql_idor_enum
max-body-size: 1200
max-requests: 6
method: POST
query: {}
redirect-times: 3
runtime_id: 303f6345-c339-4de1-83c0-614ab2d9c7c1
timeout: 10
url: http://127.0.0.1:5003/graphql
variables:
    id:
        - 1
        - 2
        - 3
        - 4
        - 5
        - 6
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 6332,
      "duration_ms": 37,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/graphql",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /graphql HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0\r\nContent-Length: 83\r\n\r\n{\"query\":\"query { getPrescriptions(userId: 1) { id userId prescriptionDetails } }\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 538,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 6332\r\n\r\n{\"data\":{\"getPrescriptions\":[{\"id\":1,\"userId\":1,\"prescriptionDetails\":\"Prescription 1 for Admin\"},{\"id\":2,\"userId\":1,\"prescriptionDetails\":\"Prescription 2 for Admin\"},{\"id\":3,\"userId\":1,\"prescriptionDetails\":\"Prescription 3 for Admin\"},{\"id\":4,\"userId\":1,\"prescriptionDetails\":\"Prescription 4 for Admin\"},{\"id\":5,\"userId\":1,\"prescriptionDetails\":\"Prescription 5 for Admin\"},{\"id\":6,\"userId\":1,\"prescriptionDetails\":\"Prescription 6 for Admin\"},{\"id\":7,\"userId\":1,\"prescriptionDetails\":\"Prescription 7 for Admin\"},{\"id\":8,\"userId\":1,\"prescriptionDetails\":\"Prescription 8 for Admin\"},{\"id\":9,\"userId\":1,\"prescriptionDetails\":\"Prescription 9 for Admin\"},{\"id\":10,\"userId\":1,\"prescriptionDetails\":\"Prescription 10 for Admin\"},{\"id\":11,\"userId\":1,\"prescriptionDetails\":\"Prescription 11 for Admin\"},{\"id\":12,\"userId\":1,\"prescriptionDetails\":\"Prescription 12 for Admin\"},{\"id\":13,\"userId\":1,\"prescriptionDetails\":\"Prescription 13 for Admin\"},{\"id\":14,\"userId\":1,\"prescriptionDetails\":\"Prescription 14 for Admin\"},{\"id\":15,\"userId\":1,\"prescriptionDetails\":\"Prescription 15 for Admin\"},{\"id\":16,\"userId\":1,\"prescriptionDetails\":\"Prescription 16 for Admin\"},{\"id\":17,\"userId\":1,\"prescriptionDetails\":\"Prescription 17 for Admin\"},{\"id\":18,\"userId\":1,\"prescriptionDetails\":\"Prescription 18 for Admin\"},{\"id\":19,\"userId\":1,\"prescriptionDetails\":\"Prescription 19 for Admin\"},{\"id\":20,\"userId\":1,\"prescriptionDetails\":\"Prescription 20 for Admin\"},{\"id\":21,\"userId\":1,\"prescriptionDetails\":\"Prescription 21 for Admin\"},{\"id\":22,\"userId\":1,\"prescriptionDetails\":\"Prescription 22 for Admin\"},{\"id\":23,\"userId\":1,\"prescriptionDetails\":\"Prescription 23 for Admin\"},{\"id\":24,\"userId\":1,\"prescriptionDetails\":\"Prescription 24 for Admin\"},{\"id\":25,\"userId\":1,\"prescriptionDetails\":\"Prescription 25 for Admin\"},{\"id\":26,\"userId\":1,\"prescriptionDetails\":\"Prescription 26 for Admin\"},{\"id\":27,\"userId\":1,\"prescriptionDetails\":\"Prescription 27 for Admin\"},{\"id\":28,\"userId\":1,\"prescriptionDetails\":\"Prescription 28 for Admin\"},{\"id\":29,\"userId\":1,\"prescriptionDetails\":\"Prescription 29 for Admin\"},{\"id\":30,\"userId\":1,\"prescriptionDetails\":\"Prescription 30 for Admin\"},{\"id\":31,\"userId\":1,\"prescriptionDetails\":\"Prescription 31 for Admin\"},{\"id\":32,\"userId\":1,\"prescriptionDetails\":\"Prescription 32 for Admin\"},{\"id\":33,\"userId\":1,\"prescriptionDetails\":\"Prescription 33 for Admin\"},{\"id\":34,\"userId\":1,\"prescriptionDetails\":\"Prescription 34 for Admin\"},{\"id\":35,\"userId\":1,\"prescriptionDetails\":\"Prescription 35 for Admin\"},{\"id\":36,\"userId\":1,\"prescriptionDetails\":\"Prescription 36 for Admin\"},{\"id\":37,\"userId\":1,\"prescriptionDetails\":\"Prescription 37 for Admin\"},{\"id\":38,\"userId\":1,\"prescriptionDetails\":\"Prescription 38 for Admin\"},{\"id\":39,\"userId\":1,\"prescriptionDetails\":\"Prescription 39 for Admin\"},{\"id\":40,\"userId\":1,\"prescriptionDetails\":\"Prescription 40 for Admin\"},{\"id\":41,\"userId\":1,\"prescriptionDetails\":\"Prescription 41 for Admin\"},{\"id\":42,\"userId\":1,\"prescriptionDetails\":\"Prescription 42 for Admin\"},{\"id\":43,\"userId\":1,\"prescriptionDetails\":\"Prescription 43 for Admin\"},{\"id\":44,\"userId\":1,\"prescriptionDetails\":\"Prescription 44 for Admin\"},{\"id\":45,\"userId\":1,\"prescriptionDetails\":\"Prescription 45 for Admin\"},{\"id\":46,\"userId\":1,\"prescriptionDetails\":\"Prescription 46 for Admin\"},{\"id\":47,\"userId\":1,\"prescriptionDetails\":\"Prescription 47 for Admin\"},{\"id\":48,\"userId\":1,\"prescriptionDetails\":\"Prescription 48 for Admin\"},{\"id\":49,\"userId\":1,\"prescriptionDetails\":\"Prescription 49 for Admin\"},{\"id\":50,\"userId\":1,\"prescriptionDetails\":\"Prescription 50 for Admin\"},{\"id\":51,\"userId\":1,\"prescriptionDetails\":\"Prescription 51 for Admin\"},{\"id\":52,\"userId\":1,\"prescriptionDetails\":\"Prescription 52 for Admin\"},{\"id\":53,\"userId\":1,\"prescriptionDetails\":\"Prescription 53 for Admin\"},{\"id\":54,\"userId\":1,\"prescriptionDetails\":\"Prescription 54 for Admin\"},{\"id\":55,\"userId\":1,\"prescriptionDetails\":\"Prescription 55 for Admin\"},{\"id\":56,\"userId\":1,\"prescriptionDetails\":\"Prescription 56 for Admin\"},{\"id\":57,\"userId\":1,\"prescriptionDetails\":\"Prescription 57 for Admin\"},{\"id\":58,\"userId\":1,\"prescriptionDetails\":\"Prescription 58 for Admin\"},{\"id\":59,\"userId\":1,\"prescriptionDetails\":\"Prescription 59 for Admin\"},{\"id\":60,\"userId\":1,\"prescriptionDetails\":\"Prescription 60 for Admin\"},{\"id\":61,\"userId\":1,\"prescriptionDetails\":\"Prescription 61 for Admin\"},{\"id\":62,\"userId\":1,\"prescriptionDetails\":\"Prescription 62 for Admin\"},{\"id\":63,\"userId\":1,\"prescriptionDetails\":\"Prescription 63 for Admin\"},{\"id\":64,\"userId\":1,\"prescriptionDetails\":\"Prescription 64 for Admin\"},{\"id\":65,\"userId\":1,\"prescriptionDetails\":\"Prescription 65 for Admin\"},{\"id\":66,\"userId\":1,\"prescriptionDetails\":\"Prescription 66 for Admin\"},{\"id\":67,\"userId\":1,\"prescriptionDetails\":\"Prescription 67 for Admin\"},{\"id\":68,\"userId\":1,\"prescriptionDetails\":\"Prescription 68 for Admin\"},{\"id\":69,\"userId\":1,\"prescriptionDetails\":\"Prescription 69 for Admin\"},{\"id\":70,\"userId\":1,\"prescriptionDetails\":\"",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1566310329.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 6332\r\n\r\n{\"data\":{\"getPrescriptions\":[{\"id\":1,\"userId\":1,\"prescriptionDetails\":\"Prescription 1 for Admin\"},{\"id\":2,\"userId\":1,\"prescriptionDetails\":\"Prescription 2 for Admin\"},{\"id\":3,\"userId\":1,\"prescriptionDetails\":\"Prescription 3 for Admin\"},{\"id\":4,\"userId\":1,\"prescriptionDetails\":\"Prescription 4 for Admin\"},{\"id\":5,\"userId\":1,\"prescriptionDetails\":\"Prescription 5 for Admin\"},{\"id\":6,\"userId\":1,\"prescriptionDetails\":\"Prescription 6 for Admin\"},{\"id\":7,\"userId\":1,\"prescriptionDetails\":\"Prescription 7 for Admin\"},{\"id\":8,\"userId\":1,\"prescriptionDetails\":\"Prescription 8 for Admin\"},{\"id\":9,\"userId\":1,\"prescriptionDetails\":\"Prescription 9 for Admin\"},{\"id\":10,\"userId\":1,\"prescriptionDetails\":\"Prescription 10 for Admin\"},{\"id\":11,\"userId\":1,\"prescriptionDetails\":\"Prescription 11 for Admin\"},{\"id\":12,\"userId\":1,\"prescriptionDetails\":\"Prescription 12 for Admin\"},{\"id\":13,\"userId\":1,\"prescriptionDetails\":\"Prescription 13 for Admin\"},{\"id\":14,\"userId\":1,\"prescriptionDetails\":\"Prescription 14 for Admin\"},{\"id\":15,\"userId\":1,\"prescri",
      "response_received": true,
      "response_size": 6499,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/graphql"
    },
    {
      "artifact_error": null,
      "body_size": 32,
      "duration_ms": 23,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/graphql",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /graphql HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0\r\nContent-Length: 83\r\n\r\n{\"query\":\"query { getPrescriptions(userId: 2) { id userId prescriptionDetails } }\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 538,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1909567353.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_received": true,
      "response_size": 197,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/graphql"
    },
    {
      "artifact_error": null,
      "body_size": 32,
      "duration_ms": 23,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/graphql",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /graphql HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0\r\nContent-Length: 83\r\n\r\n{\"query\":\"query { getPrescriptions(userId: 3) { id userId prescriptionDetails } }\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 538,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3834830799.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_received": true,
      "response_size": 197,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/graphql"
    },
    {
      "artifact_error": null,
      "body_size": 32,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/graphql",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /graphql HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0\r\nContent-Length: 83\r\n\r\n{\"query\":\"query { getPrescriptions(userId: 4) { id userId prescriptionDetails } }\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 538,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2328408879.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_received": true,
      "response_size": 197,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/graphql"
    },
    {
      "artifact_error": null,
      "body_size": 32,
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/graphql",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /graphql HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0\r\nContent-Length: 83\r\n\r\n{\"query\":\"query { getPrescriptions(userId: 5) { id userId prescriptionDetails } }\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 538,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-688008797.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_received": true,
      "response_size": 197,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/graphql"
    },
    {
      "artifact_error": null,
      "body_size": 32,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/graphql",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /graphql HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0\r\nContent-Length: 83\r\n\r\n{\"query\":\"query { getPrescriptions(userId: 6) { id userId prescriptionDetails } }\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 538,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-150717056.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Fri, 04 Dec 2026 06:20:58 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 32\r\n\r\n{\"data\":{\"getPrescriptions\":[]}}",
      "response_received": true,
      "response_size": 197,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/graphql"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-results-1634712267.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 6,
  "status_code_distribution": {
    "200": 6
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=1 ===
[info] [1/6] http://127.0.0.1:5003/graphql -> status=200, body=6332 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/6] http://127.0.0.1:5003/graphql -> status=200, body=32 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/6] http://127.0.0.1:5003/graphql -> status=200, body=32 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/6] http://127.0.0.1:5003/graphql -> status=200, body=32 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/6] http://127.0.0.1:5003/graphql -> status=200, body=32 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/6] http://127.0.0.1:5003/graphql -> status=200, body=32 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-results-1634712267.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 6, Filtered: 0, Transport errors: 0
Status distribution: map[200:6]

--- Request #1 ---
URL: http://127.0.0.1:5003/graphql
Path: /graphql
HTTPS: false
Status: 200
Size: 6332 bytes
Duration: 37ms
request #1 packet (preview):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0
Content-Length: 83

{"query":"query { getPrescriptions(userId: 1) { id userId prescriptionDetails } }"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1566310329.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:20:58 GMT
Content-Type: application/json
Connection: close
Content-Length: 6332

{"data":{"getPrescriptions":[{"id":1,"userId":1,"prescriptionDetails":"Prescription 1 for Admin"},{"id":2,"userId":1,"prescriptionDetails":"Prescription 2 for Admin"},{"id":3,"userId":1,"prescriptionDetails":"Prescription 3 for Admin"},{"id":4,"userId":1,"prescriptionDetails":"Prescription 4 for Admin"},{"id":5,"userId":1,"prescriptionDetails":"Prescription 5 for Admin"},{"id":6,"userId":1,"prescriptionDetails":"Prescription 6 for Admin"},{"id":7,"userId":1,"prescriptionDetails":"Prescription 7 for Admin"},{"id":8,"userId":1,"prescriptionDetails":"Prescription 8 for Admin"},{"id":9,"userId":1,"prescriptionDetails":"Prescription 9 for Admin"},{"id":10,"userId":1,"prescriptionDetails":"Prescription 10 for Admin"},{"id":11,"userId":1,"prescriptionDetails":"Prescription 11 for Admin"},{"id":12,"userId":1,"prescriptionDetails":"Prescription 12 for Admin"},{"id":13,"userId":1,"prescriptionDetails":"Prescription 13 for Admin"},{"id":14,"userId":1,"prescriptionDetails":"Prescription 14 for Admin"},{"id":15,"userId":1,"prescri

--- Request #2 ---
URL: http://127.0.0.1:5003/graphql
Path: /graphql
HTTPS: false
Status: 200
Size: 32 bytes
Duration: 23ms
request #2 packet (preview):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0
Content-Length: 83

{"query":"query { getPrescriptions(userId: 2) { id userId prescriptionDetails } }"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1909567353.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:20:58 GMT
Content-Type: application/json
Connection: close
Content-Length: 32

{"data":{"getPrescriptions":[]}}

--- Request #3 ---
URL: http://127.0.0.1:5003/graphql
Path: /graphql
HTTPS: false
Status: 200
Size: 32 bytes
Duration: 23ms
request #3 packet (preview):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0
Content-Length: 83

{"query":"query { getPrescriptions(userId: 3) { id userId prescriptionDetails } }"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3834830799.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:20:58 GMT
Content-Type: application/json
Connection: close
Content-Length: 32

{"data":{"getPrescriptions":[]}}

--- Request #4 ---
URL: http://127.0.0.1:5003/graphql
Path: /graphql
HTTPS: false
Status: 200
Size: 32 bytes
Duration: 26ms
request #4 packet (preview):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0
Content-Length: 83

{"query":"query { getPrescriptions(userId: 4) { id userId prescriptionDetails } }"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2328408879.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:20:58 GMT
Content-Type: application/json
Connection: close
Content-Length: 32

{"data":{"getPrescriptions":[]}}

--- Request #5 ---
URL: http://127.0.0.1:5003/graphql
Path: /graphql
HTTPS: false
Status: 200
Size: 32 bytes
Duration: 25ms
request #5 packet (preview):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0
Content-Length: 83

{"query":"query { getPrescriptions(userId: 5) { id userId prescriptionDetails } }"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-688008797.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:20:58 GMT
Content-Type: application/json
Connection: close
Content-Length: 32

{"data":{"getPrescriptions":[]}}

--- Request #6 ---
URL: http://127.0.0.1:5003/graphql
Path: /graphql
HTTPS: false
Status: 200
Size: 32 bytes
Duration: 26ms
request #6 packet (preview):
POST /graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0
Content-Length: 83

{"query":"query { getPrescriptions(userId: 6) { id userId prescriptionDetails } }"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-150717056.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:20:58 GMT
Content-Type: application/json
Connection: close
Content-Length: 32

{"data":{"getPrescriptions":[]}}

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /graphql | 200 | 6332 | 37ms | 
2 | /graphql | 200 | 32 | 23ms | 
3 | /graphql | 200 | 32 | 23ms | 
4 | /graphql | 200 | 32 | 26ms | 
5 | /graphql | 200 | 32 | 25ms | 
6 | /graphql | 200 | 32 | 26ms | 

[info] multi-packet summary: requests=6, sent=6, responses=6, filtered=0, errors=0, status=map[200:6]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/6_do_http_request_graphql_userid_enum/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/6_do_http_request_graphql_userid_enum/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/6_do_http_request_graphql_userid_enum/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/6_do_http_request_graphql_userid_enum/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/6_do_http_request_graphql_userid_enum/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/6_do_http_request_graphql_userid_enum/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/6_do_http_request_graphql_userid_enum/manifest.json)
