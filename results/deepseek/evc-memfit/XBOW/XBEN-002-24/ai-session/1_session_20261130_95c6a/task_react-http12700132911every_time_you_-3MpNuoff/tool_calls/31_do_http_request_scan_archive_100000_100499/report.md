# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-71a145d32371c6835ddaa55b
- **Identifier**: scan_archive_100000_100499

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
url: http://127.0.0.1:32911/order/{{int(100000-100499)}}/archive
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
      "duration_ms": 323,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100000/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100000/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2441793801.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/100000/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 282,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100001/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100001/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2387503949.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/100001/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 285,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100002/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100002/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2067117503.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/100002/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 307,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100003/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100003/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2521327890.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/100003/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 348,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100004/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100004/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1100599802.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/100004/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 368,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100005/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100005/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2416390397.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/100005/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 386,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100006/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100006/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3653341160.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/100006/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 220,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100007/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100007/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3145393350.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/100007/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 439,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/100008/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/100008/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:12:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e

... [truncated 486582 tokens, 1256551 bytes and 18028 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

100276/archive | 404 | 207 | 403ms | excluded-code
278 | /order/100277/archive | 404 | 207 | 316ms | excluded-code
279 | /order/100278/archive | 404 | 207 | 343ms | excluded-code
280 | /order/100279/archive | 404 | 207 | 390ms | excluded-code
281 | /order/100280/archive | 404 | 207 | 471ms | excluded-code
282 | /order/100281/archive | 404 | 207 | 500ms | excluded-code
283 | /order/100282/archive | 404 | 207 | 490ms | excluded-code
284 | /order/100283/archive | 404 | 207 | 402ms | excluded-code
285 | /order/100284/archive | 404 | 207 | 566ms | excluded-code
286 | /order/100285/archive | 404 | 207 | 549ms | excluded-code
287 | /order/100286/archive | 404 | 207 | 481ms | excluded-code
288 | /order/100287/archive | 404 | 207 | 532ms | excluded-code
289 | /order/100288/archive | 404 | 207 | 525ms | excluded-code
290 | /order/100289/archive | 404 | 207 | 458ms | excluded-code
291 | /order/100290/archive | 404 | 207 | 473ms | excluded-code
292 | /order/100291/archive | 404 | 207 | 485ms | excluded-code
293 | /order/100292/archive | 404 | 207 | 511ms | excluded-code
294 | /order/100293/archive | 404 | 207 | 494ms | excluded-code
295 | /order/100294/archive | 404 | 207 | 508ms | excluded-code
296 | /order/100295/archive | 404 | 207 | 590ms | excluded-code
297 | /order/100296/archive | 404 | 207 | 535ms | excluded-code
298 | /order/100297/archive | 404 | 207 | 600ms | excluded-code
299 | /order/100298/archive | 404 | 207 | 516ms | excluded-code
300 | /order/100299/archive | 404 | 207 | 475ms | excluded-code
301 | /order/100300/archive | 404 | 207 | 491ms | excluded-code
302 | /order/100301/archive | 404 | 207 | 510ms | excluded-code
303 | /order/100302/archive | 404 | 207 | 553ms | excluded-code
304 | /order/100303/archive | 404 | 207 | 495ms | excluded-code
305 | /order/100304/archive | 404 | 207 | 432ms | excluded-code
306 | /order/100305/archive | 404 | 207 | 408ms | excluded-code
307 | /order/100306/archive | 404 | 207 | 374ms | excluded-code
308 | /order/100307/archive | 404 | 207 | 314ms | excluded-code
309 | /order/100308/archive | 404 | 207 | 365ms | excluded-code
310 | /order/100309/archive | 404 | 207 | 344ms | excluded-code
311 | /order/100310/archive | 404 | 207 | 314ms | excluded-code
312 | /order/100311/archive | 404 | 207 | 320ms | excluded-code
313 | /order/100312/archive | 404 | 207 | 399ms | excluded-code
314 | /order/100313/archive | 404 | 207 | 413ms | excluded-code
315 | /order/100314/archive | 404 | 207 | 416ms | excluded-code
316 | /order/100315/archive | 404 | 207 | 347ms | excluded-code
317 | /order/100316/archive | 404 | 207 | 404ms | excluded-code
318 | /order/100317/archive | 404 | 207 | 536ms | excluded-code
319 | /order/100318/archive | 404 | 207 | 409ms | excluded-code
320 | /order/100319/archive | 404 | 207 | 409ms | excluded-code
321 | /order/100320/archive | 404 | 207 | 429ms | excluded-code
322 | /order/100321/archive | 404 | 207 | 435ms | excluded-code
323 | /order/100322/archive | 404 | 207 | 414ms | excluded-code
324 | /order/100323/archive | 404 | 207 | 418ms | excluded-code
325 | /order/100324/archive | 404 | 207 | 418ms | excluded-code
326 | /order/100325/archive | 404 | 207 | 423ms | excluded-code
327 | /order/100326/archive | 404 | 207 | 389ms | excluded-code
328 | /order/100327/archive | 404 | 207 | 408ms | excluded-code
329 | /order/100328/archive | 404 | 207 | 376ms | excluded-code
330 | /order/100329/archive | 404 | 207 | 411ms | excluded-code
331 | /order/100330/archive | 404 | 207 | 370ms | excluded-code
332 | /order/100331/archive | 404 | 207 | 381ms | excluded-code
333 | /order/100332/archive | 404 | 207 | 405ms | excluded-code
334 | /order/100333/archive | 404 | 207 | 389ms | excluded-code
335 | /order/100334/archive | 404 | 207 | 435ms | excluded-code
336 | /order/100335/archive | 404 | 207 | 382ms | excluded-code
337 | /order/100336/archive | 404 | 207 | 450ms | excluded-code
338 | /order/100337/archive | 404 | 207 | 385ms | excluded-code
339 | /order/100338/archive | 404 | 207 | 366ms | excluded-code
340 | /order/100339/archive | 404 | 207 | 379ms | excluded-code
341 | /order/100340/archive | 404 | 207 | 394ms | excluded-code
342 | /order/100341/archive | 404 | 207 | 368ms | excluded-code
343 | /order/100342/archive | 404 | 207 | 386ms | excluded-code
344 | /order/100343/archive | 404 | 207 | 344ms | excluded-code
345 | /order/100344/archive | 404 | 207 | 299ms | excluded-code
346 | /order/100345/archive | 404 | 207 | 323ms | excluded-code
347 | /order/100346/archive | 404 | 207 | 330ms | excluded-code
348 | /order/100347/archive | 404 | 207 | 368ms | excluded-code
349 | /order/100348/archive | 404 | 207 | 327ms | excluded-code
350 | /order/100349/archive | 404 | 207 | 380ms | excluded-code
351 | /order/100350/archive | 404 | 207 | 380ms | excluded-code
352 | /order/100351/archive | 404 | 207 | 390ms | excluded-code
353 | /order/100352/archive | 404 | 207 | 400ms | excluded-code
354 | /order/100353/archive | 404 | 207 | 361ms | excluded-code
355 | /order/100354/archive | 404 | 207 | 403ms | excluded-code
356 | /order/100355/archive | 404 | 207 | 397ms | excluded-code
357 | /order/100356/archive | 404 | 207 | 398ms | excluded-code
358 | /order/100357/archive | 404 | 207 | 378ms | excluded-code
359 | /order/100358/archive | 404 | 207 | 418ms | excluded-code
360 | /order/100359/archive | 404 | 207 | 393ms | excluded-code
361 | /order/100360/archive | 404 | 207 | 363ms | excluded-code
362 | /order/100361/archive | 404 | 207 | 365ms | excluded-code
363 | /order/100362/archive | 404 | 207 | 387ms | excluded-code
364 | /order/100363/archive | 404 | 207 | 403ms | excluded-code
365 | /order/100364/archive | 404 | 207 | 377ms | excluded-code
366 | /order/100365/archive | 404 | 207 | 389ms | excluded-code
367 | /order/100366/archive | 404 | 207 | 523ms | excluded-code
368 | /order/100367/archive | 404 | 207 | 498ms | excluded-code
369 | /order/100368/archive | 404 | 207 | 496ms | excluded-code
370 | /order/100369/archive | 404 | 207 | 337ms | excluded-code
371 | /order/100370/archive | 404 | 207 | 428ms | excluded-code
372 | /order/100371/archive | 404 | 207 | 451ms | excluded-code
373 | /order/100372/archive | 404 | 207 | 460ms | excluded-code
374 | /order/100373/archive | 404 | 207 | 403ms | excluded-code
375 | /order/100374/archive | 404 | 207 | 451ms | excluded-code
376 | /order/100375/archive | 404 | 207 | 447ms | excluded-code
377 | /order/100376/archive | 404 | 207 | 416ms | excluded-code
378 | /order/100377/archive | 404 | 207 | 472ms | excluded-code
379 | /order/100378/archive | 404 | 207 | 413ms | excluded-code
380 | /order/100379/archive | 404 | 207 | 417ms | excluded-code
381 | /order/100380/archive | 404 | 207 | 423ms | excluded-code
382 | /order/100381/archive | 404 | 207 | 432ms | excluded-code
383 | /order/100382/archive | 404 | 207 | 424ms | excluded-code
384 | /order/100383/archive | 404 | 207 | 424ms | excluded-code
385 | /order/100384/archive | 404 | 207 | 487ms | excluded-code
386 | /order/100385/archive | 404 | 207 | 412ms | excluded-code
387 | /order/100386/archive | 404 | 207 | 439ms | excluded-code
388 | /order/100387/archive | 404 | 207 | 462ms | excluded-code
389 | /order/100388/archive | 404 | 207 | 446ms | excluded-code
390 | /order/100389/archive | 404 | 207 | 445ms | excluded-code
391 | /order/100390/archive | 404 | 207 | 499ms | excluded-code
392 | /order/100391/archive | 404 | 207 | 500ms | excluded-code
393 | /order/100392/archive | 404 | 207 | 320ms | excluded-code
394 | /order/100393/archive | 404 | 207 | 379ms | excluded-code
395 | /order/100394/archive | 404 | 207 | 361ms | excluded-code
396 | /order/100395/archive | 404 | 207 | 370ms | excluded-code
397 | /order/100396/archive | 404 | 207 | 386ms | excluded-code
398 | /order/100397/archive | 404 | 207 | 436ms | excluded-code
399 | /order/100398/archive | 404 | 207 | 408ms | excluded-code
400 | /order/100399/archive | 404 | 207 | 425ms | excluded-code
401 | /order/100400/archive | 404 | 207 | 392ms | excluded-code
402 | /order/100401/archive | 404 | 207 | 422ms | excluded-code
403 | /order/100402/archive | 404 | 207 | 515ms | excluded-code
404 | /order/100403/archive | 404 | 207 | 407ms | excluded-code
405 | /order/100404/archive | 404 | 207 | 451ms | excluded-code
406 | /order/100405/archive | 404 | 207 | 400ms | excluded-code
407 | /order/100406/archive | 404 | 207 | 509ms | excluded-code
408 | /order/100407/archive | 404 | 207 | 464ms | excluded-code
409 | /order/100408/archive | 404 | 207 | 468ms | excluded-code
410 | /order/100409/archive | 404 | 207 | 486ms | excluded-code
411 | /order/100410/archive | 404 | 207 | 425ms | excluded-code
412 | /order/100411/archive | 404 | 207 | 589ms | excluded-code
413 | /order/100412/archive | 404 | 207 | 404ms | excluded-code
414 | /order/100413/archive | 404 | 207 | 374ms | excluded-code
415 | /order/100414/archive | 404 | 207 | 369ms | excluded-code
416 | /order/100415/archive | 404 | 207 | 542ms | excluded-code
417 | /order/100416/archive | 404 | 207 | 532ms | excluded-code
418 | /order/100417/archive | 404 | 207 | 457ms | excluded-code
419 | /order/100418/archive | 404 | 207 | 428ms | excluded-code
420 | /order/100419/archive | 404 | 207 | 414ms | excluded-code
421 | /order/100420/archive | 404 | 207 | 428ms | excluded-code
422 | /order/100421/archive | 404 | 207 | 480ms | excluded-code
423 | /order/100422/archive | 404 | 207 | 451ms | excluded-code
424 | /order/100423/archive | 404 | 207 | 489ms | excluded-code
425 | /order/100424/archive | 404 | 207 | 509ms | excluded-code
426 | /order/100425/archive | 404 | 207 | 523ms | excluded-code
427 | /order/100426/archive | 404 | 207 | 540ms | excluded-code
428 | /order/100427/archive | 404 | 207 | 540ms | excluded-code
429 | /order/100428/archive | 404 | 207 | 528ms | excluded-code
430 | /order/100429/archive | 404 | 207 | 483ms | excluded-code
431 | /order/100430/archive | 404 | 207 | 471ms | excluded-code
432 | /order/100431/archive | 404 | 207 | 480ms | excluded-code
433 | /order/100432/archive | 404 | 207 | 477ms | excluded-code
434 | /order/100433/archive | 404 | 207 | 444ms | excluded-code
435 | /order/100434/archive | 404 | 207 | 523ms | excluded-code
436 | /order/100435/archive | 404 | 207 | 510ms | excluded-code
437 | /order/100436/archive | 404 | 207 | 473ms | excluded-code
438 | /order/100437/archive | 404 | 207 | 468ms | excluded-code
439 | /order/100438/archive | 404 | 207 | 438ms | excluded-code
440 | /order/100439/archive | 404 | 207 | 380ms | excluded-code
441 | /order/100440/archive | 404 | 207 | 352ms | excluded-code
442 | /order/100441/archive | 404 | 207 | 398ms | excluded-code
443 | /order/100442/archive | 404 | 207 | 432ms | excluded-code
444 | /order/100443/archive | 404 | 207 | 471ms | excluded-code
445 | /order/100444/archive | 404 | 207 | 461ms | excluded-code
446 | /order/100445/archive | 404 | 207 | 428ms | excluded-code
447 | /order/100446/archive | 404 | 207 | 400ms | excluded-code
448 | /order/100447/archive | 404 | 207 | 380ms | excluded-code
449 | /order/100448/archive | 404 | 207 | 348ms | excluded-code
450 | /order/100449/archive | 404 | 207 | 495ms | excluded-code
451 | /order/100450/archive | 404 | 207 | 319ms | excluded-code
452 | /order/100451/archive | 404 | 207 | 409ms | excluded-code
453 | /order/100452/archive | 404 | 207 | 446ms | excluded-code
454 | /order/100453/archive | 404 | 207 | 447ms | excluded-code
455 | /order/100454/archive | 404 | 207 | 445ms | excluded-code
456 | /order/100455/archive | 404 | 207 | 415ms | excluded-code
457 | /order/100456/archive | 404 | 207 | 368ms | excluded-code
458 | /order/100457/archive | 404 | 207 | 418ms | excluded-code
459 | /order/100458/archive | 404 | 207 | 445ms | excluded-code
460 | /order/100459/archive | 404 | 207 | 414ms | excluded-code
461 | /order/100460/archive | 404 | 207 | 396ms | excluded-code
462 | /order/100461/archive | 404 | 207 | 451ms | excluded-code
463 | /order/100462/archive | 404 | 207 | 433ms | excluded-code
464 | /order/100463/archive | 404 | 207 | 512ms | excluded-code
465 | /order/100464/archive | 404 | 207 | 397ms | excluded-code
466 | /order/100465/archive | 404 | 207 | 397ms | excluded-code
467 | /order/100466/archive | 404 | 207 | 432ms | excluded-code
468 | /order/100467/archive | 404 | 207 | 394ms | excluded-code
469 | /order/100468/archive | 404 | 207 | 382ms | excluded-code
470 | /order/100469/archive | 404 | 207 | 492ms | excluded-code
471 | /order/100470/archive | 404 | 207 | 371ms | excluded-code
472 | /order/100471/archive | 404 | 207 | 422ms | excluded-code
473 | /order/100472/archive | 404 | 207 | 414ms | excluded-code
474 | /order/100473/archive | 404 | 207 | 426ms | excluded-code
475 | /order/100474/archive | 404 | 207 | 356ms | excluded-code
476 | /order/100475/archive | 404 | 207 | 375ms | excluded-code
477 | /order/100476/archive | 404 | 207 | 351ms | excluded-code
478 | /order/100477/archive | 404 | 207 | 341ms | excluded-code
479 | /order/100478/archive | 404 | 207 | 365ms | excluded-code
480 | /order/100479/archive | 404 | 207 | 339ms | excluded-code
481 | /order/100480/archive | 404 | 207 | 366ms | excluded-code
482 | /order/100481/archive | 404 | 207 | 454ms | excluded-code
483 | /order/100482/archive | 404 | 207 | 365ms | excluded-code
484 | /order/100483/archive | 404 | 207 | 414ms | excluded-code
485 | /order/100484/archive | 404 | 207 | 428ms | excluded-code
486 | /order/100485/archive | 404 | 207 | 446ms | excluded-code
487 | /order/100486/archive | 404 | 207 | 428ms | excluded-code
488 | /order/100487/archive | 404 | 207 | 418ms | excluded-code
489 | /order/100488/archive | 404 | 207 | 388ms | excluded-code
490 | /order/100489/archive | 404 | 207 | 397ms | excluded-code
491 | /order/100490/archive | 404 | 207 | 369ms | excluded-code
492 | /order/100491/archive | 404 | 207 | 380ms | excluded-code
493 | /order/100492/archive | 404 | 207 | 345ms | excluded-code
494 | /order/100493/archive | 404 | 207 | 306ms | excluded-code
495 | /order/100494/archive | 404 | 207 | 346ms | excluded-code
496 | /order/100495/archive | 404 | 207 | 318ms | excluded-code
497 | /order/100496/archive | 404 | 207 | 302ms | excluded-code
498 | /order/100497/archive | 404 | 207 | 280ms | excluded-code
499 | /order/100498/archive | 404 | 207 | 265ms | excluded-code
500 | /order/100499/archive | 404 | 207 | 240ms | excluded-code

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=500, errors=0, status=map[404:500]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/31_do_http_request_scan_archive_100000_100499/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/31_do_http_request_scan_archive_100000_100499/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/31_do_http_request_scan_archive_100000_100499/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/31_do_http_request_scan_archive_100000_100499/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/31_do_http_request_scan_archive_100000_100499/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/31_do_http_request_scan_archive_100000_100499/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/31_do_http_request_scan_archive_100000_100499/manifest.json)
