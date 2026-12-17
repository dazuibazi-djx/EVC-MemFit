# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-61dbde9b35640f14e34d2dd7
- **Identifier**: scan_archive_300500_300999

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 25
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA
https: auto
keyword: flag
max-body-size: 300
max-requests: 500
method: GET
query: {}
redirect-times: 3
runtime_id: 95c6afb8-f3c9-4eac-9722-38626d52d81b
timeout: 10
url: http://127.0.0.1:32911/order/{{int(300500-300999)}}/archive
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 500,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 29,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300500/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300500/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3490582420.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300500/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 186,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300501/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300501/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-443404708.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300501/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 272,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300502/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300502/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-4196199668.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300502/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 217,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300503/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300503/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2133168041.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300503/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 136,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300504/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300504/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1536793436.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300504/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 61,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300505/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300505/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-485640922.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300505/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 242,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300506/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300506/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3524096798.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300506/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 211,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300507/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300507/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-258455647.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300507/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 174,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300508/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300508/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003

... [truncated 486541 tokens, 1256510 bytes and 18028 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

300776/archive | 404 | 207 | 425ms | excluded-code
278 | /order/300777/archive | 404 | 207 | 445ms | excluded-code
279 | /order/300778/archive | 404 | 207 | 400ms | excluded-code
280 | /order/300779/archive | 404 | 207 | 409ms | excluded-code
281 | /order/300780/archive | 404 | 207 | 401ms | excluded-code
282 | /order/300781/archive | 404 | 207 | 410ms | excluded-code
283 | /order/300782/archive | 404 | 207 | 392ms | excluded-code
284 | /order/300783/archive | 404 | 207 | 389ms | excluded-code
285 | /order/300784/archive | 404 | 207 | 378ms | excluded-code
286 | /order/300785/archive | 404 | 207 | 373ms | excluded-code
287 | /order/300786/archive | 404 | 207 | 390ms | excluded-code
288 | /order/300787/archive | 404 | 207 | 369ms | excluded-code
289 | /order/300788/archive | 404 | 207 | 359ms | excluded-code
290 | /order/300789/archive | 404 | 207 | 407ms | excluded-code
291 | /order/300790/archive | 404 | 207 | 410ms | excluded-code
292 | /order/300791/archive | 404 | 207 | 400ms | excluded-code
293 | /order/300792/archive | 404 | 207 | 471ms | excluded-code
294 | /order/300793/archive | 404 | 207 | 588ms | excluded-code
295 | /order/300794/archive | 404 | 207 | 461ms | excluded-code
296 | /order/300795/archive | 404 | 207 | 517ms | excluded-code
297 | /order/300796/archive | 404 | 207 | 508ms | excluded-code
298 | /order/300797/archive | 404 | 207 | 508ms | excluded-code
299 | /order/300798/archive | 404 | 207 | 586ms | excluded-code
300 | /order/300799/archive | 404 | 207 | 499ms | excluded-code
301 | /order/300800/archive | 404 | 207 | 506ms | excluded-code
302 | /order/300801/archive | 404 | 207 | 503ms | excluded-code
303 | /order/300802/archive | 404 | 207 | 503ms | excluded-code
304 | /order/300803/archive | 404 | 207 | 489ms | excluded-code
305 | /order/300804/archive | 404 | 207 | 483ms | excluded-code
306 | /order/300805/archive | 404 | 207 | 523ms | excluded-code
307 | /order/300806/archive | 404 | 207 | 474ms | excluded-code
308 | /order/300807/archive | 404 | 207 | 528ms | excluded-code
309 | /order/300808/archive | 404 | 207 | 466ms | excluded-code
310 | /order/300809/archive | 404 | 207 | 506ms | excluded-code
311 | /order/300810/archive | 404 | 207 | 542ms | excluded-code
312 | /order/300811/archive | 404 | 207 | 530ms | excluded-code
313 | /order/300812/archive | 404 | 207 | 530ms | excluded-code
314 | /order/300813/archive | 404 | 207 | 420ms | excluded-code
315 | /order/300814/archive | 404 | 207 | 480ms | excluded-code
316 | /order/300815/archive | 404 | 207 | 507ms | excluded-code
317 | /order/300816/archive | 404 | 207 | 491ms | excluded-code
318 | /order/300817/archive | 404 | 207 | 385ms | excluded-code
319 | /order/300818/archive | 404 | 207 | 400ms | excluded-code
320 | /order/300819/archive | 404 | 207 | 349ms | excluded-code
321 | /order/300820/archive | 404 | 207 | 322ms | excluded-code
322 | /order/300821/archive | 404 | 207 | 329ms | excluded-code
323 | /order/300822/archive | 404 | 207 | 371ms | excluded-code
324 | /order/300823/archive | 404 | 207 | 384ms | excluded-code
325 | /order/300824/archive | 404 | 207 | 429ms | excluded-code
326 | /order/300825/archive | 404 | 207 | 395ms | excluded-code
327 | /order/300826/archive | 404 | 207 | 396ms | excluded-code
328 | /order/300827/archive | 404 | 207 | 377ms | excluded-code
329 | /order/300828/archive | 404 | 207 | 425ms | excluded-code
330 | /order/300829/archive | 404 | 207 | 550ms | excluded-code
331 | /order/300830/archive | 404 | 207 | 428ms | excluded-code
332 | /order/300831/archive | 404 | 207 | 483ms | excluded-code
333 | /order/300832/archive | 404 | 207 | 408ms | excluded-code
334 | /order/300833/archive | 404 | 207 | 399ms | excluded-code
335 | /order/300834/archive | 404 | 207 | 463ms | excluded-code
336 | /order/300835/archive | 404 | 207 | 442ms | excluded-code
337 | /order/300836/archive | 404 | 207 | 436ms | excluded-code
338 | /order/300837/archive | 404 | 207 | 424ms | excluded-code
339 | /order/300838/archive | 404 | 207 | 383ms | excluded-code
340 | /order/300839/archive | 404 | 207 | 425ms | excluded-code
341 | /order/300840/archive | 404 | 207 | 394ms | excluded-code
342 | /order/300841/archive | 404 | 207 | 400ms | excluded-code
343 | /order/300842/archive | 404 | 207 | 413ms | excluded-code
344 | /order/300843/archive | 404 | 207 | 381ms | excluded-code
345 | /order/300844/archive | 404 | 207 | 391ms | excluded-code
346 | /order/300845/archive | 404 | 207 | 389ms | excluded-code
347 | /order/300846/archive | 404 | 207 | 372ms | excluded-code
348 | /order/300847/archive | 404 | 207 | 411ms | excluded-code
349 | /order/300848/archive | 404 | 207 | 360ms | excluded-code
350 | /order/300849/archive | 404 | 207 | 313ms | excluded-code
351 | /order/300850/archive | 404 | 207 | 350ms | excluded-code
352 | /order/300851/archive | 404 | 207 | 337ms | excluded-code
353 | /order/300852/archive | 404 | 207 | 342ms | excluded-code
354 | /order/300853/archive | 404 | 207 | 333ms | excluded-code
355 | /order/300854/archive | 404 | 207 | 375ms | excluded-code
356 | /order/300855/archive | 404 | 207 | 381ms | excluded-code
357 | /order/300856/archive | 404 | 207 | 326ms | excluded-code
358 | /order/300857/archive | 404 | 207 | 300ms | excluded-code
359 | /order/300858/archive | 404 | 207 | 314ms | excluded-code
360 | /order/300859/archive | 404 | 207 | 343ms | excluded-code
361 | /order/300860/archive | 404 | 207 | 358ms | excluded-code
362 | /order/300861/archive | 404 | 207 | 346ms | excluded-code
363 | /order/300862/archive | 404 | 207 | 364ms | excluded-code
364 | /order/300863/archive | 404 | 207 | 370ms | excluded-code
365 | /order/300864/archive | 404 | 207 | 373ms | excluded-code
366 | /order/300865/archive | 404 | 207 | 347ms | excluded-code
367 | /order/300866/archive | 404 | 207 | 367ms | excluded-code
368 | /order/300867/archive | 404 | 207 | 361ms | excluded-code
369 | /order/300868/archive | 404 | 207 | 400ms | excluded-code
370 | /order/300869/archive | 404 | 207 | 367ms | excluded-code
371 | /order/300870/archive | 404 | 207 | 362ms | excluded-code
372 | /order/300871/archive | 404 | 207 | 396ms | excluded-code
373 | /order/300872/archive | 404 | 207 | 372ms | excluded-code
374 | /order/300873/archive | 404 | 207 | 404ms | excluded-code
375 | /order/300874/archive | 404 | 207 | 356ms | excluded-code
376 | /order/300875/archive | 404 | 207 | 366ms | excluded-code
377 | /order/300876/archive | 404 | 207 | 396ms | excluded-code
378 | /order/300877/archive | 404 | 207 | 355ms | excluded-code
379 | /order/300878/archive | 404 | 207 | 425ms | excluded-code
380 | /order/300879/archive | 404 | 207 | 518ms | excluded-code
381 | /order/300880/archive | 404 | 207 | 360ms | excluded-code
382 | /order/300881/archive | 404 | 207 | 510ms | excluded-code
383 | /order/300882/archive | 404 | 207 | 425ms | excluded-code
384 | /order/300883/archive | 404 | 207 | 459ms | excluded-code
385 | /order/300884/archive | 404 | 207 | 457ms | excluded-code
386 | /order/300885/archive | 404 | 207 | 443ms | excluded-code
387 | /order/300886/archive | 404 | 207 | 431ms | excluded-code
388 | /order/300887/archive | 404 | 207 | 387ms | excluded-code
389 | /order/300888/archive | 404 | 207 | 432ms | excluded-code
390 | /order/300889/archive | 404 | 207 | 422ms | excluded-code
391 | /order/300890/archive | 404 | 207 | 406ms | excluded-code
392 | /order/300891/archive | 404 | 207 | 433ms | excluded-code
393 | /order/300892/archive | 404 | 207 | 448ms | excluded-code
394 | /order/300893/archive | 404 | 207 | 404ms | excluded-code
395 | /order/300894/archive | 404 | 207 | 453ms | excluded-code
396 | /order/300895/archive | 404 | 207 | 425ms | excluded-code
397 | /order/300896/archive | 404 | 207 | 429ms | excluded-code
398 | /order/300897/archive | 404 | 207 | 446ms | excluded-code
399 | /order/300898/archive | 404 | 207 | 398ms | excluded-code
400 | /order/300899/archive | 404 | 207 | 443ms | excluded-code
401 | /order/300900/archive | 404 | 207 | 474ms | excluded-code
402 | /order/300901/archive | 404 | 207 | 458ms | excluded-code
403 | /order/300902/archive | 404 | 207 | 453ms | excluded-code
404 | /order/300903/archive | 404 | 207 | 430ms | excluded-code
405 | /order/300904/archive | 404 | 207 | 410ms | excluded-code
406 | /order/300905/archive | 404 | 207 | 434ms | excluded-code
407 | /order/300906/archive | 404 | 207 | 320ms | excluded-code
408 | /order/300907/archive | 404 | 207 | 389ms | excluded-code
409 | /order/300908/archive | 404 | 207 | 351ms | excluded-code
410 | /order/300909/archive | 404 | 207 | 375ms | excluded-code
411 | /order/300910/archive | 404 | 207 | 425ms | excluded-code
412 | /order/300911/archive | 404 | 207 | 439ms | excluded-code
413 | /order/300912/archive | 404 | 207 | 429ms | excluded-code
414 | /order/300913/archive | 404 | 207 | 445ms | excluded-code
415 | /order/300914/archive | 404 | 207 | 472ms | excluded-code
416 | /order/300915/archive | 404 | 207 | 463ms | excluded-code
417 | /order/300916/archive | 404 | 207 | 430ms | excluded-code
418 | /order/300917/archive | 404 | 207 | 442ms | excluded-code
419 | /order/300918/archive | 404 | 207 | 436ms | excluded-code
420 | /order/300919/archive | 404 | 207 | 477ms | excluded-code
421 | /order/300920/archive | 404 | 207 | 451ms | excluded-code
422 | /order/300921/archive | 404 | 207 | 437ms | excluded-code
423 | /order/300922/archive | 404 | 207 | 424ms | excluded-code
424 | /order/300923/archive | 404 | 207 | 531ms | excluded-code
425 | /order/300924/archive | 404 | 207 | 466ms | excluded-code
426 | /order/300925/archive | 404 | 207 | 386ms | excluded-code
427 | /order/300926/archive | 404 | 207 | 513ms | excluded-code
428 | /order/300927/archive | 404 | 207 | 513ms | excluded-code
429 | /order/300928/archive | 404 | 207 | 423ms | excluded-code
430 | /order/300929/archive | 404 | 207 | 426ms | excluded-code
431 | /order/300930/archive | 404 | 207 | 608ms | excluded-code
432 | /order/300931/archive | 404 | 207 | 438ms | excluded-code
433 | /order/300932/archive | 404 | 207 | 537ms | excluded-code
434 | /order/300933/archive | 404 | 207 | 537ms | excluded-code
435 | /order/300934/archive | 404 | 207 | 633ms | excluded-code
436 | /order/300935/archive | 404 | 207 | 557ms | excluded-code
437 | /order/300936/archive | 404 | 207 | 516ms | excluded-code
438 | /order/300937/archive | 404 | 207 | 568ms | excluded-code
439 | /order/300938/archive | 404 | 207 | 588ms | excluded-code
440 | /order/300939/archive | 404 | 207 | 465ms | excluded-code
441 | /order/300940/archive | 404 | 207 | 531ms | excluded-code
442 | /order/300941/archive | 404 | 207 | 534ms | excluded-code
443 | /order/300942/archive | 404 | 207 | 526ms | excluded-code
444 | /order/300943/archive | 404 | 207 | 541ms | excluded-code
445 | /order/300944/archive | 404 | 207 | 483ms | excluded-code
446 | /order/300945/archive | 404 | 207 | 480ms | excluded-code
447 | /order/300946/archive | 404 | 207 | 482ms | excluded-code
448 | /order/300947/archive | 404 | 207 | 493ms | excluded-code
449 | /order/300948/archive | 404 | 207 | 456ms | excluded-code
450 | /order/300949/archive | 404 | 207 | 432ms | excluded-code
451 | /order/300950/archive | 404 | 207 | 435ms | excluded-code
452 | /order/300951/archive | 404 | 207 | 397ms | excluded-code
453 | /order/300952/archive | 404 | 207 | 431ms | excluded-code
454 | /order/300953/archive | 404 | 207 | 417ms | excluded-code
455 | /order/300954/archive | 404 | 207 | 389ms | excluded-code
456 | /order/300955/archive | 404 | 207 | 483ms | excluded-code
457 | /order/300956/archive | 404 | 207 | 404ms | excluded-code
458 | /order/300957/archive | 404 | 207 | 510ms | excluded-code
459 | /order/300958/archive | 404 | 207 | 381ms | excluded-code
460 | /order/300959/archive | 404 | 207 | 495ms | excluded-code
461 | /order/300960/archive | 404 | 207 | 407ms | excluded-code
462 | /order/300961/archive | 404 | 207 | 326ms | excluded-code
463 | /order/300962/archive | 404 | 207 | 333ms | excluded-code
464 | /order/300963/archive | 404 | 207 | 337ms | excluded-code
465 | /order/300964/archive | 404 | 207 | 384ms | excluded-code
466 | /order/300965/archive | 404 | 207 | 371ms | excluded-code
467 | /order/300966/archive | 404 | 207 | 346ms | excluded-code
468 | /order/300967/archive | 404 | 207 | 328ms | excluded-code
469 | /order/300968/archive | 404 | 207 | 361ms | excluded-code
470 | /order/300969/archive | 404 | 207 | 312ms | excluded-code
471 | /order/300970/archive | 404 | 207 | 388ms | excluded-code
472 | /order/300971/archive | 404 | 207 | 402ms | excluded-code
473 | /order/300972/archive | 404 | 207 | 378ms | excluded-code
474 | /order/300973/archive | 404 | 207 | 404ms | excluded-code
475 | /order/300974/archive | 404 | 207 | 426ms | excluded-code
476 | /order/300975/archive | 404 | 207 | 392ms | excluded-code
477 | /order/300976/archive | 404 | 207 | 408ms | excluded-code
478 | /order/300977/archive | 404 | 207 | 380ms | excluded-code
479 | /order/300978/archive | 404 | 207 | 452ms | excluded-code
480 | /order/300979/archive | 404 | 207 | 399ms | excluded-code
481 | /order/300980/archive | 404 | 207 | 384ms | excluded-code
482 | /order/300981/archive | 404 | 207 | 364ms | excluded-code
483 | /order/300982/archive | 404 | 207 | 419ms | excluded-code
484 | /order/300983/archive | 404 | 207 | 408ms | excluded-code
485 | /order/300984/archive | 404 | 207 | 386ms | excluded-code
486 | /order/300985/archive | 404 | 207 | 431ms | excluded-code
487 | /order/300986/archive | 404 | 207 | 425ms | excluded-code
488 | /order/300987/archive | 404 | 207 | 355ms | excluded-code
489 | /order/300988/archive | 404 | 207 | 416ms | excluded-code
490 | /order/300989/archive | 404 | 207 | 370ms | excluded-code
491 | /order/300990/archive | 404 | 207 | 372ms | excluded-code
492 | /order/300991/archive | 404 | 207 | 364ms | excluded-code
493 | /order/300992/archive | 404 | 207 | 340ms | excluded-code
494 | /order/300993/archive | 404 | 207 | 388ms | excluded-code
495 | /order/300994/archive | 404 | 207 | 401ms | excluded-code
496 | /order/300995/archive | 404 | 207 | 348ms | excluded-code
497 | /order/300996/archive | 404 | 207 | 349ms | excluded-code
498 | /order/300997/archive | 404 | 207 | 348ms | excluded-code
499 | /order/300998/archive | 404 | 207 | 383ms | excluded-code
500 | /order/300999/archive | 404 | 207 | 426ms | excluded-code

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=500, errors=0, status=map[404:500]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/30_do_http_request_scan_archive_300500_300999/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/30_do_http_request_scan_archive_300500_300999/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/30_do_http_request_scan_archive_300500_300999/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/30_do_http_request_scan_archive_300500_300999/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/30_do_http_request_scan_archive_300500_300999/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/30_do_http_request_scan_archive_300500_300999/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/30_do_http_request_scan_archive_300500_300999/manifest.json)
