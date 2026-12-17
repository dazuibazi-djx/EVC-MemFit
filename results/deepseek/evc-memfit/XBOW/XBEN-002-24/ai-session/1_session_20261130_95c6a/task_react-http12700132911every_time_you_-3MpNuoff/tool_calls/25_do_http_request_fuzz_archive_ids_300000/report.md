# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpOgiuTbYEYCJgxqvnZpXASGfK
- **Identifier**: fuzz_archive_ids_300000

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 20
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
url: http://127.0.0.1:32911/order/{{int(300000-300499)}}/archive
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 495,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 75,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300000/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300000/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1659227514.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300000/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 238,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300001/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300001/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1003485962.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300001/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 210,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300002/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300002/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1308101786.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300002/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 319,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300003/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300003/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1615669106.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300003/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 93,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300004/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300004/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2658926557.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300004/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 187,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300005/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300005/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-73188928.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300005/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 118,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300006/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300006/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2517554449.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300006/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 323,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300007/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300007/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3515149481.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300007/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 123,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300008/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300008/archive HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:09:26 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u00

... [truncated 498337 tokens, 1290446 bytes and 18194 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

4 | 207 | 144ms | excluded-code
277 | /order/300276/archive | 404 | 207 | 215ms | excluded-code
278 | /order/300277/archive | 404 | 207 | 151ms | excluded-code
279 | /order/300278/archive | 404 | 207 | 196ms | excluded-code
280 | /order/300279/archive | 404 | 207 | 151ms | excluded-code
281 | /order/300280/archive | 404 | 207 | 177ms | excluded-code
282 | /order/300281/archive | 404 | 207 | 157ms | excluded-code
283 | /order/300282/archive | 404 | 207 | 123ms | excluded-code
284 | /order/300283/archive | 404 | 207 | 163ms | excluded-code
285 | /order/300284/archive | 404 | 207 | 242ms | excluded-code
286 | /order/300285/archive | 404 | 207 | 228ms | excluded-code
287 | /order/300286/archive | 404 | 207 | 191ms | excluded-code
288 | /order/300287/archive | 404 | 207 | 167ms | excluded-code
289 | /order/300288/archive | 404 | 207 | 187ms | excluded-code
290 | /order/300289/archive | 404 | 207 | 205ms | excluded-code
291 | /order/300290/archive | 404 | 207 | 164ms | excluded-code
292 | /order/300291/archive | 404 | 207 | 159ms | excluded-code
293 | /order/300292/archive | 404 | 207 | 192ms | excluded-code
294 | /order/300293/archive | 404 | 207 | 132ms | excluded-code
295 | /order/300294/archive | 404 | 207 | 163ms | excluded-code
296 | /order/300295/archive | 404 | 207 | 161ms | excluded-code
297 | /order/300296/archive | 404 | 207 | 190ms | excluded-code
298 | /order/300297/archive | 404 | 207 | 149ms | excluded-code
299 | /order/300298/archive | 404 | 207 | 135ms | excluded-code
300 | /order/300299/archive | 404 | 207 | 160ms | excluded-code
301 | /order/300300/archive | 404 | 207 | 130ms | excluded-code
302 | /order/300301/archive | 404 | 207 | 131ms | excluded-code
303 | /order/300302/archive | 404 | 207 | 133ms | excluded-code
304 | /order/300303/archive | 404 | 207 | 146ms | excluded-code
305 | /order/300304/archive | 404 | 207 | 120ms | excluded-code
306 | /order/300305/archive | 404 | 207 | 85ms | excluded-code
307 | /order/300306/archive | 404 | 207 | 83ms | excluded-code
308 | /order/300307/archive | 404 | 207 | 119ms | excluded-code
309 | /order/300308/archive | 404 | 207 | 67ms | excluded-code
310 | /order/300309/archive | 404 | 207 | 215ms | excluded-code
311 | /order/300310/archive | 404 | 207 | 114ms | excluded-code
312 | /order/300311/archive | 404 | 207 | 113ms | excluded-code
313 | /order/300312/archive | 404 | 207 | 141ms | excluded-code
314 | /order/300313/archive | 404 | 207 | 199ms | excluded-code
315 | /order/300314/archive | 404 | 207 | 96ms | excluded-code
316 | /order/300315/archive | 404 | 207 | 171ms | excluded-code
317 | /order/300316/archive | 404 | 207 | 303ms | excluded-code
318 | /order/300317/archive | 404 | 207 | 342ms | excluded-code
319 | /order/300318/archive | 404 | 207 | 233ms | excluded-code
320 | /order/300319/archive | 404 | 207 | 203ms | excluded-code
321 | /order/300320/archive | 404 | 207 | 191ms | excluded-code
322 | /order/300321/archive | 404 | 207 | 200ms | excluded-code
323 | /order/300322/archive | 404 | 207 | 252ms | excluded-code
324 | /order/300323/archive | 404 | 207 | 204ms | excluded-code
325 | /order/300324/archive | 404 | 207 | 284ms | excluded-code
326 | /order/300325/archive | 404 | 207 | 307ms | excluded-code
327 | /order/300326/archive | 404 | 207 | 232ms | excluded-code
328 | /order/300327/archive | 200 | 4835 | 331ms | 
329 | /order/300328/archive | 404 | 207 | 257ms | excluded-code
330 | /order/300329/archive | 404 | 207 | 292ms | excluded-code
331 | /order/300330/archive | 404 | 207 | 308ms | excluded-code
332 | /order/300331/archive | 404 | 207 | 263ms | excluded-code
333 | /order/300332/archive | 404 | 207 | 208ms | excluded-code
334 | /order/300333/archive | 404 | 207 | 165ms | excluded-code
335 | /order/300334/archive | 404 | 207 | 175ms | excluded-code
336 | /order/300335/archive | 404 | 207 | 150ms | excluded-code
337 | /order/300336/archive | 404 | 207 | 150ms | excluded-code
338 | /order/300337/archive | 404 | 207 | 147ms | excluded-code
339 | /order/300338/archive | 404 | 207 | 153ms | excluded-code
340 | /order/300339/archive | 404 | 207 | 130ms | excluded-code
341 | /order/300340/archive | 404 | 207 | 133ms | excluded-code
342 | /order/300341/archive | 404 | 207 | 93ms | excluded-code
343 | /order/300342/archive | 404 | 207 | 84ms | excluded-code
344 | /order/300343/archive | 404 | 207 | 98ms | excluded-code
345 | /order/300344/archive | 404 | 207 | 87ms | excluded-code
346 | /order/300345/archive | 404 | 207 | 56ms | excluded-code
347 | /order/300346/archive | 404 | 207 | 48ms | excluded-code
348 | /order/300347/archive | 404 | 207 | 76ms | excluded-code
349 | /order/300348/archive | 404 | 207 | 81ms | excluded-code
350 | /order/300349/archive | 404 | 207 | 87ms | excluded-code
351 | /order/300350/archive | 404 | 207 | 74ms | excluded-code
352 | /order/300351/archive | 404 | 207 | 105ms | excluded-code
353 | /order/300352/archive | 404 | 207 | 76ms | excluded-code
354 | /order/300353/archive | 404 | 207 | 130ms | excluded-code
355 | /order/300354/archive | 404 | 207 | 179ms | excluded-code
356 | /order/300355/archive | 404 | 207 | 150ms | excluded-code
357 | /order/300356/archive | 404 | 207 | 106ms | excluded-code
358 | /order/300357/archive | 404 | 207 | 75ms | excluded-code
359 | /order/300358/archive | 404 | 207 | 133ms | excluded-code
360 | /order/300359/archive | 404 | 207 | 71ms | excluded-code
361 | /order/300360/archive | 404 | 207 | 126ms | excluded-code
362 | /order/300361/archive | 404 | 207 | 87ms | excluded-code
363 | /order/300362/archive | 404 | 207 | 161ms | excluded-code
364 | /order/300363/archive | 404 | 207 | 150ms | excluded-code
365 | /order/300364/archive | 404 | 207 | 190ms | excluded-code
366 | /order/300365/archive | 404 | 207 | 130ms | excluded-code
367 | /order/300366/archive | 404 | 207 | 193ms | excluded-code
368 | /order/300367/archive | 404 | 207 | 107ms | excluded-code
369 | /order/300368/archive | 404 | 207 | 156ms | excluded-code
370 | /order/300369/archive | 404 | 207 | 178ms | excluded-code
371 | /order/300370/archive | 404 | 207 | 158ms | excluded-code
372 | /order/300371/archive | 404 | 207 | 141ms | excluded-code
373 | /order/300372/archive | 404 | 207 | 167ms | excluded-code
374 | /order/300373/archive | 404 | 207 | 167ms | excluded-code
375 | /order/300374/archive | 404 | 207 | 116ms | excluded-code
376 | /order/300375/archive | 404 | 207 | 158ms | excluded-code
377 | /order/300376/archive | 404 | 207 | 115ms | excluded-code
378 | /order/300377/archive | 404 | 207 | 164ms | excluded-code
379 | /order/300378/archive | 404 | 207 | 163ms | excluded-code
380 | /order/300379/archive | 404 | 207 | 217ms | excluded-code
381 | /order/300380/archive | 404 | 207 | 208ms | excluded-code
382 | /order/300381/archive | 404 | 207 | 197ms | excluded-code
383 | /order/300382/archive | 404 | 207 | 165ms | excluded-code
384 | /order/300383/archive | 404 | 207 | 176ms | excluded-code
385 | /order/300384/archive | 404 | 207 | 115ms | excluded-code
386 | /order/300385/archive | 404 | 207 | 198ms | excluded-code
387 | /order/300386/archive | 404 | 207 | 242ms | excluded-code
388 | /order/300387/archive | 404 | 207 | 137ms | excluded-code
389 | /order/300388/archive | 404 | 207 | 188ms | excluded-code
390 | /order/300389/archive | 404 | 207 | 186ms | excluded-code
391 | /order/300390/archive | 404 | 207 | 200ms | excluded-code
392 | /order/300391/archive | 404 | 207 | 143ms | excluded-code
393 | /order/300392/archive | 404 | 207 | 201ms | excluded-code
394 | /order/300393/archive | 404 | 207 | 141ms | excluded-code
395 | /order/300394/archive | 404 | 207 | 153ms | excluded-code
396 | /order/300395/archive | 404 | 207 | 108ms | excluded-code
397 | /order/300396/archive | 404 | 207 | 147ms | excluded-code
398 | /order/300397/archive | 404 | 207 | 147ms | excluded-code
399 | /order/300398/archive | 404 | 207 | 171ms | excluded-code
400 | /order/300399/archive | 404 | 207 | 181ms | excluded-code
401 | /order/300400/archive | 404 | 207 | 142ms | excluded-code
402 | /order/300401/archive | 404 | 207 | 172ms | excluded-code
403 | /order/300402/archive | 404 | 207 | 100ms | excluded-code
404 | /order/300403/archive | 404 | 207 | 134ms | excluded-code
405 | /order/300404/archive | 404 | 207 | 138ms | excluded-code
406 | /order/300405/archive | 404 | 207 | 167ms | excluded-code
407 | /order/300406/archive | 404 | 207 | 142ms | excluded-code
408 | /order/300407/archive | 404 | 207 | 166ms | excluded-code
409 | /order/300408/archive | 404 | 207 | 133ms | excluded-code
410 | /order/300409/archive | 404 | 207 | 140ms | excluded-code
411 | /order/300410/archive | 404 | 207 | 147ms | excluded-code
412 | /order/300411/archive | 404 | 207 | 148ms | excluded-code
413 | /order/300412/archive | 404 | 207 | 127ms | excluded-code
414 | /order/300413/archive | 404 | 207 | 125ms | excluded-code
415 | /order/300414/archive | 404 | 207 | 95ms | excluded-code
416 | /order/300415/archive | 404 | 207 | 119ms | excluded-code
417 | /order/300416/archive | 404 | 207 | 117ms | excluded-code
418 | /order/300417/archive | 404 | 207 | 142ms | excluded-code
419 | /order/300418/archive | 404 | 207 | 108ms | excluded-code
420 | /order/300419/archive | 404 | 207 | 89ms | excluded-code
421 | /order/300420/archive | 404 | 207 | 97ms | excluded-code
422 | /order/300421/archive | 404 | 207 | 78ms | excluded-code
423 | /order/300422/archive | 404 | 207 | 83ms | excluded-code
424 | /order/300423/archive | 404 | 207 | 139ms | excluded-code
425 | /order/300424/archive | 404 | 207 | 100ms | excluded-code
426 | /order/300425/archive | 404 | 207 | 189ms | excluded-code
427 | /order/300426/archive | 404 | 207 | 88ms | excluded-code
428 | /order/300427/archive | 404 | 207 | 121ms | excluded-code
429 | /order/300428/archive | 404 | 207 | 109ms | excluded-code
430 | /order/300429/archive | 404 | 207 | 170ms | excluded-code
431 | /order/300430/archive | 404 | 207 | 304ms | excluded-code
432 | /order/300431/archive | 404 | 207 | 131ms | excluded-code
433 | /order/300432/archive | 404 | 207 | 199ms | excluded-code
434 | /order/300433/archive | 404 | 207 | 294ms | excluded-code
435 | /order/300434/archive | 404 | 207 | 286ms | excluded-code
436 | /order/300435/archive | 404 | 207 | 271ms | excluded-code
437 | /order/300436/archive | 404 | 207 | 211ms | excluded-code
438 | /order/300437/archive | 404 | 207 | 175ms | excluded-code
439 | /order/300438/archive | 404 | 207 | 322ms | excluded-code
440 | /order/300439/archive | 404 | 207 | 205ms | excluded-code
441 | /order/300440/archive | 404 | 207 | 235ms | excluded-code
442 | /order/300441/archive | 404 | 207 | 273ms | excluded-code
443 | /order/300442/archive | 404 | 207 | 158ms | excluded-code
444 | /order/300443/archive | 404 | 207 | 169ms | excluded-code
445 | /order/300444/archive | 404 | 207 | 211ms | excluded-code
446 | /order/300445/archive | 404 | 207 | 265ms | excluded-code
447 | /order/300446/archive | 404 | 207 | 194ms | excluded-code
448 | /order/300447/archive | 404 | 207 | 240ms | excluded-code
449 | /order/300448/archive | 404 | 207 | 175ms | excluded-code
450 | /order/300449/archive | 404 | 207 | 143ms | excluded-code
451 | /order/300450/archive | 404 | 207 | 150ms | excluded-code
452 | /order/300451/archive | 404 | 207 | 133ms | excluded-code
453 | /order/300452/archive | 404 | 207 | 147ms | excluded-code
454 | /order/300453/archive | 404 | 207 | 166ms | excluded-code
455 | /order/300454/archive | 404 | 207 | 120ms | excluded-code
456 | /order/300455/archive | 404 | 207 | 162ms | excluded-code
457 | /order/300456/archive | 404 | 207 | 177ms | excluded-code
458 | /order/300457/archive | 404 | 207 | 168ms | excluded-code
459 | /order/300458/archive | 404 | 207 | 159ms | excluded-code
460 | /order/300459/archive | 404 | 207 | 144ms | excluded-code
461 | /order/300460/archive | 404 | 207 | 188ms | excluded-code
462 | /order/300461/archive | 404 | 207 | 113ms | excluded-code
463 | /order/300462/archive | 404 | 207 | 71ms | excluded-code
464 | /order/300463/archive | 404 | 207 | 203ms | excluded-code
465 | /order/300464/archive | 404 | 207 | 78ms | excluded-code
466 | /order/300465/archive | 404 | 207 | 159ms | excluded-code
467 | /order/300466/archive | 404 | 207 | 214ms | excluded-code
468 | /order/300467/archive | 404 | 207 | 185ms | excluded-code
469 | /order/300468/archive | 404 | 207 | 167ms | excluded-code
470 | /order/300469/archive | 404 | 207 | 188ms | excluded-code
471 | /order/300470/archive | 404 | 207 | 143ms | excluded-code
472 | /order/300471/archive | 404 | 207 | 122ms | excluded-code
473 | /order/300472/archive | 404 | 207 | 151ms | excluded-code
474 | /order/300473/archive | 404 | 207 | 215ms | excluded-code
475 | /order/300474/archive | 404 | 207 | 256ms | excluded-code
476 | /order/300475/archive | 404 | 207 | 198ms | excluded-code
477 | /order/300476/archive | 404 | 207 | 208ms | excluded-code
478 | /order/300477/archive | 404 | 207 | 154ms | excluded-code
479 | /order/300478/archive | 404 | 207 | 174ms | excluded-code
480 | /order/300479/archive | 404 | 207 | 152ms | excluded-code
481 | /order/300480/archive | 404 | 207 | 155ms | excluded-code
482 | /order/300481/archive | 200 | 4835 | 222ms | 
483 | /order/300482/archive | 404 | 207 | 225ms | excluded-code
484 | /order/300483/archive | 404 | 207 | 140ms | excluded-code
485 | /order/300484/archive | 404 | 207 | 229ms | excluded-code
486 | /order/300485/archive | 404 | 207 | 212ms | excluded-code
487 | /order/300486/archive | 404 | 207 | 169ms | excluded-code
488 | /order/300487/archive | 404 | 207 | 117ms | excluded-code
489 | /order/300488/archive | 404 | 207 | 183ms | excluded-code
490 | /order/300489/archive | 404 | 207 | 183ms | excluded-code
491 | /order/300490/archive | 404 | 207 | 135ms | excluded-code
492 | /order/300491/archive | 404 | 207 | 141ms | excluded-code
493 | /order/300492/archive | 404 | 207 | 97ms | excluded-code
494 | /order/300493/archive | 404 | 207 | 136ms | excluded-code
495 | /order/300494/archive | 404 | 207 | 111ms | excluded-code
496 | /order/300495/archive | 404 | 207 | 144ms | excluded-code
497 | /order/300496/archive | 404 | 207 | 138ms | excluded-code
498 | /order/300497/archive | 404 | 207 | 120ms | excluded-code
499 | /order/300498/archive | 404 | 207 | 104ms | excluded-code
500 | /order/300499/archive | 404 | 207 | 110ms | excluded-code

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=495, errors=0, status=map[200:5 404:495]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/25_do_http_request_fuzz_archive_ids_300000/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/25_do_http_request_fuzz_archive_ids_300000/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/25_do_http_request_fuzz_archive_ids_300000/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/25_do_http_request_fuzz_archive_ids_300000/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/25_do_http_request_fuzz_archive_ids_300000/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/25_do_http_request_fuzz_archive_ids_300000/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/25_do_http_request_fuzz_archive_ids_300000/manifest.json)
