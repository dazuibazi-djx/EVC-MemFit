# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-264f655fe21bbfc17acb01dd
- **Identifier**: fuzz_receipt_300000_300499

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 25
delay-seconds: 0
exclude-code: "401"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA
https: auto
keyword: flag
max-body-size: 200
max-requests: 500
method: GET
query: {}
redirect-times: 3
runtime_id: 95c6afb8-f3c9-4eac-9722-38626d52d81b
timeout: 10
url: http://127.0.0.1:32911/order/{{int(300000-300499)}}/receipt
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 496,
  "items": [
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 292,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300000/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300000/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-199042690.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300000/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 312,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300001/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300001/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1177396014.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300001/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 124,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300002/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300002/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3382033787.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300002/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 319,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300003/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300003/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2562405497.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300003/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 47,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300004/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300004/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3855788190.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300004/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 69,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300005/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300005/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3056082780.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300005/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 110,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300006/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300006/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1449698057.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300006/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 185,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300007/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300007/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3034060717.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300007/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 116,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300008/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300008/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3678542874.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300008/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 307,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 10,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300009/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300009/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3053572478.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpire",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32911/order/300009/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 269,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 11,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300010/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300010/receipt HTTP/1.1\r\nHost: 127.0.0.1:32911\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:07:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response

... [truncated 402752 tokens, 1093569 bytes and 18133 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

276/receipt | 401 | 93 | 186ms | excluded-code
278 | /order/300277/receipt | 401 | 93 | 209ms | excluded-code
279 | /order/300278/receipt | 401 | 93 | 202ms | excluded-code
280 | /order/300279/receipt | 401 | 93 | 359ms | excluded-code
281 | /order/300280/receipt | 401 | 93 | 411ms | excluded-code
282 | /order/300281/receipt | 401 | 93 | 257ms | excluded-code
283 | /order/300282/receipt | 401 | 93 | 208ms | excluded-code
284 | /order/300283/receipt | 401 | 93 | 230ms | excluded-code
285 | /order/300284/receipt | 401 | 93 | 221ms | excluded-code
286 | /order/300285/receipt | 401 | 93 | 244ms | excluded-code
287 | /order/300286/receipt | 401 | 93 | 316ms | excluded-code
288 | /order/300287/receipt | 401 | 93 | 206ms | excluded-code
289 | /order/300288/receipt | 401 | 93 | 256ms | excluded-code
290 | /order/300289/receipt | 401 | 93 | 325ms | excluded-code
291 | /order/300290/receipt | 401 | 93 | 313ms | excluded-code
292 | /order/300291/receipt | 401 | 93 | 416ms | excluded-code
293 | /order/300292/receipt | 401 | 93 | 241ms | excluded-code
294 | /order/300293/receipt | 401 | 93 | 262ms | excluded-code
295 | /order/300294/receipt | 401 | 93 | 332ms | excluded-code
296 | /order/300295/receipt | 401 | 93 | 328ms | excluded-code
297 | /order/300296/receipt | 401 | 93 | 321ms | excluded-code
298 | /order/300297/receipt | 401 | 93 | 356ms | excluded-code
299 | /order/300298/receipt | 401 | 93 | 334ms | excluded-code
300 | /order/300299/receipt | 401 | 93 | 368ms | excluded-code
301 | /order/300300/receipt | 401 | 93 | 328ms | excluded-code
302 | /order/300301/receipt | 401 | 93 | 280ms | excluded-code
303 | /order/300302/receipt | 401 | 93 | 318ms | excluded-code
304 | /order/300303/receipt | 401 | 93 | 303ms | excluded-code
305 | /order/300304/receipt | 401 | 93 | 281ms | excluded-code
306 | /order/300305/receipt | 401 | 93 | 345ms | excluded-code
307 | /order/300306/receipt | 401 | 93 | 342ms | excluded-code
308 | /order/300307/receipt | 401 | 93 | 250ms | excluded-code
309 | /order/300308/receipt | 401 | 93 | 314ms | excluded-code
310 | /order/300309/receipt | 401 | 93 | 316ms | excluded-code
311 | /order/300310/receipt | 401 | 93 | 263ms | excluded-code
312 | /order/300311/receipt | 401 | 93 | 250ms | excluded-code
313 | /order/300312/receipt | 401 | 93 | 234ms | excluded-code
314 | /order/300313/receipt | 401 | 93 | 263ms | excluded-code
315 | /order/300314/receipt | 401 | 93 | 290ms | excluded-code
316 | /order/300315/receipt | 401 | 93 | 250ms | excluded-code
317 | /order/300316/receipt | 401 | 93 | 223ms | excluded-code
318 | /order/300317/receipt | 401 | 93 | 188ms | excluded-code
319 | /order/300318/receipt | 401 | 93 | 179ms | excluded-code
320 | /order/300319/receipt | 401 | 93 | 194ms | excluded-code
321 | /order/300320/receipt | 401 | 93 | 174ms | excluded-code
322 | /order/300321/receipt | 401 | 93 | 183ms | excluded-code
323 | /order/300322/receipt | 401 | 93 | 161ms | excluded-code
324 | /order/300323/receipt | 401 | 93 | 144ms | excluded-code
325 | /order/300324/receipt | 401 | 93 | 139ms | excluded-code
326 | /order/300325/receipt | 401 | 93 | 158ms | excluded-code
327 | /order/300326/receipt | 401 | 93 | 135ms | excluded-code
328 | /order/300327/receipt | 200 | 981 | 173ms | 
329 | /order/300328/receipt | 401 | 93 | 176ms | excluded-code
330 | /order/300329/receipt | 401 | 93 | 148ms | excluded-code
331 | /order/300330/receipt | 401 | 93 | 156ms | excluded-code
332 | /order/300331/receipt | 401 | 93 | 137ms | excluded-code
333 | /order/300332/receipt | 401 | 93 | 101ms | excluded-code
334 | /order/300333/receipt | 401 | 93 | 136ms | excluded-code
335 | /order/300334/receipt | 401 | 93 | 111ms | excluded-code
336 | /order/300335/receipt | 401 | 93 | 112ms | excluded-code
337 | /order/300336/receipt | 401 | 93 | 133ms | excluded-code
338 | /order/300337/receipt | 401 | 93 | 113ms | excluded-code
339 | /order/300338/receipt | 401 | 93 | 118ms | excluded-code
340 | /order/300339/receipt | 401 | 93 | 147ms | excluded-code
341 | /order/300340/receipt | 401 | 93 | 161ms | excluded-code
342 | /order/300341/receipt | 401 | 93 | 125ms | excluded-code
343 | /order/300342/receipt | 401 | 93 | 145ms | excluded-code
344 | /order/300343/receipt | 401 | 93 | 187ms | excluded-code
345 | /order/300344/receipt | 401 | 93 | 89ms | excluded-code
346 | /order/300345/receipt | 401 | 93 | 219ms | excluded-code
347 | /order/300346/receipt | 401 | 93 | 172ms | excluded-code
348 | /order/300347/receipt | 401 | 93 | 183ms | excluded-code
349 | /order/300348/receipt | 401 | 93 | 153ms | excluded-code
350 | /order/300349/receipt | 401 | 93 | 198ms | excluded-code
351 | /order/300350/receipt | 401 | 93 | 215ms | excluded-code
352 | /order/300351/receipt | 401 | 93 | 170ms | excluded-code
353 | /order/300352/receipt | 401 | 93 | 178ms | excluded-code
354 | /order/300353/receipt | 401 | 93 | 259ms | excluded-code
355 | /order/300354/receipt | 401 | 93 | 317ms | excluded-code
356 | /order/300355/receipt | 401 | 93 | 284ms | excluded-code
357 | /order/300356/receipt | 401 | 93 | 150ms | excluded-code
358 | /order/300357/receipt | 401 | 93 | 160ms | excluded-code
359 | /order/300358/receipt | 401 | 93 | 210ms | excluded-code
360 | /order/300359/receipt | 401 | 93 | 202ms | excluded-code
361 | /order/300360/receipt | 401 | 93 | 261ms | excluded-code
362 | /order/300361/receipt | 401 | 93 | 279ms | excluded-code
363 | /order/300362/receipt | 401 | 93 | 170ms | excluded-code
364 | /order/300363/receipt | 401 | 93 | 253ms | excluded-code
365 | /order/300364/receipt | 401 | 93 | 272ms | excluded-code
366 | /order/300365/receipt | 401 | 93 | 309ms | excluded-code
367 | /order/300366/receipt | 401 | 93 | 271ms | excluded-code
368 | /order/300367/receipt | 401 | 93 | 240ms | excluded-code
369 | /order/300368/receipt | 401 | 93 | 269ms | excluded-code
370 | /order/300369/receipt | 401 | 93 | 240ms | excluded-code
371 | /order/300370/receipt | 401 | 93 | 258ms | excluded-code
372 | /order/300371/receipt | 401 | 93 | 317ms | excluded-code
373 | /order/300372/receipt | 401 | 93 | 236ms | excluded-code
374 | /order/300373/receipt | 401 | 93 | 298ms | excluded-code
375 | /order/300374/receipt | 401 | 93 | 252ms | excluded-code
376 | /order/300375/receipt | 401 | 93 | 241ms | excluded-code
377 | /order/300376/receipt | 401 | 93 | 230ms | excluded-code
378 | /order/300377/receipt | 401 | 93 | 327ms | excluded-code
379 | /order/300378/receipt | 401 | 93 | 295ms | excluded-code
380 | /order/300379/receipt | 401 | 93 | 251ms | excluded-code
381 | /order/300380/receipt | 401 | 93 | 257ms | excluded-code
382 | /order/300381/receipt | 401 | 93 | 261ms | excluded-code
383 | /order/300382/receipt | 401 | 93 | 274ms | excluded-code
384 | /order/300383/receipt | 401 | 93 | 283ms | excluded-code
385 | /order/300384/receipt | 401 | 93 | 229ms | excluded-code
386 | /order/300385/receipt | 401 | 93 | 222ms | excluded-code
387 | /order/300386/receipt | 401 | 93 | 240ms | excluded-code
388 | /order/300387/receipt | 401 | 93 | 231ms | excluded-code
389 | /order/300388/receipt | 401 | 93 | 193ms | excluded-code
390 | /order/300389/receipt | 401 | 93 | 218ms | excluded-code
391 | /order/300390/receipt | 401 | 93 | 208ms | excluded-code
392 | /order/300391/receipt | 401 | 93 | 249ms | excluded-code
393 | /order/300392/receipt | 401 | 93 | 200ms | excluded-code
394 | /order/300393/receipt | 401 | 93 | 168ms | excluded-code
395 | /order/300394/receipt | 401 | 93 | 211ms | excluded-code
396 | /order/300395/receipt | 401 | 93 | 200ms | excluded-code
397 | /order/300396/receipt | 401 | 93 | 197ms | excluded-code
398 | /order/300397/receipt | 401 | 93 | 245ms | excluded-code
399 | /order/300398/receipt | 401 | 93 | 193ms | excluded-code
400 | /order/300399/receipt | 401 | 93 | 220ms | excluded-code
401 | /order/300400/receipt | 401 | 93 | 169ms | excluded-code
402 | /order/300401/receipt | 401 | 93 | 157ms | excluded-code
403 | /order/300402/receipt | 401 | 93 | 154ms | excluded-code
404 | /order/300403/receipt | 401 | 93 | 161ms | excluded-code
405 | /order/300404/receipt | 401 | 93 | 157ms | excluded-code
406 | /order/300405/receipt | 401 | 93 | 142ms | excluded-code
407 | /order/300406/receipt | 401 | 93 | 172ms | excluded-code
408 | /order/300407/receipt | 401 | 93 | 137ms | excluded-code
409 | /order/300408/receipt | 401 | 93 | 165ms | excluded-code
410 | /order/300409/receipt | 401 | 93 | 213ms | excluded-code
411 | /order/300410/receipt | 401 | 93 | 173ms | excluded-code
412 | /order/300411/receipt | 401 | 93 | 191ms | excluded-code
413 | /order/300412/receipt | 401 | 93 | 209ms | excluded-code
414 | /order/300413/receipt | 401 | 93 | 199ms | excluded-code
415 | /order/300414/receipt | 401 | 93 | 179ms | excluded-code
416 | /order/300415/receipt | 401 | 93 | 200ms | excluded-code
417 | /order/300416/receipt | 401 | 93 | 172ms | excluded-code
418 | /order/300417/receipt | 401 | 93 | 193ms | excluded-code
419 | /order/300418/receipt | 401 | 93 | 170ms | excluded-code
420 | /order/300419/receipt | 401 | 93 | 206ms | excluded-code
421 | /order/300420/receipt | 401 | 93 | 222ms | excluded-code
422 | /order/300421/receipt | 401 | 93 | 296ms | excluded-code
423 | /order/300422/receipt | 401 | 93 | 390ms | excluded-code
424 | /order/300423/receipt | 401 | 93 | 200ms | excluded-code
425 | /order/300424/receipt | 401 | 93 | 182ms | excluded-code
426 | /order/300425/receipt | 401 | 93 | 190ms | excluded-code
427 | /order/300426/receipt | 401 | 93 | 201ms | excluded-code
428 | /order/300427/receipt | 401 | 93 | 218ms | excluded-code
429 | /order/300428/receipt | 401 | 93 | 173ms | excluded-code
430 | /order/300429/receipt | 401 | 93 | 220ms | excluded-code
431 | /order/300430/receipt | 401 | 93 | 196ms | excluded-code
432 | /order/300431/receipt | 401 | 93 | 227ms | excluded-code
433 | /order/300432/receipt | 401 | 93 | 234ms | excluded-code
434 | /order/300433/receipt | 401 | 93 | 263ms | excluded-code
435 | /order/300434/receipt | 401 | 93 | 201ms | excluded-code
436 | /order/300435/receipt | 401 | 93 | 295ms | excluded-code
437 | /order/300436/receipt | 401 | 93 | 322ms | excluded-code
438 | /order/300437/receipt | 401 | 93 | 256ms | excluded-code
439 | /order/300438/receipt | 401 | 93 | 304ms | excluded-code
440 | /order/300439/receipt | 401 | 93 | 279ms | excluded-code
441 | /order/300440/receipt | 401 | 93 | 198ms | excluded-code
442 | /order/300441/receipt | 401 | 93 | 218ms | excluded-code
443 | /order/300442/receipt | 401 | 93 | 307ms | excluded-code
444 | /order/300443/receipt | 401 | 93 | 274ms | excluded-code
445 | /order/300444/receipt | 401 | 93 | 272ms | excluded-code
446 | /order/300445/receipt | 401 | 93 | 236ms | excluded-code
447 | /order/300446/receipt | 401 | 93 | 264ms | excluded-code
448 | /order/300447/receipt | 401 | 93 | 316ms | excluded-code
449 | /order/300448/receipt | 401 | 93 | 283ms | excluded-code
450 | /order/300449/receipt | 401 | 93 | 288ms | excluded-code
451 | /order/300450/receipt | 401 | 93 | 261ms | excluded-code
452 | /order/300451/receipt | 401 | 93 | 218ms | excluded-code
453 | /order/300452/receipt | 401 | 93 | 230ms | excluded-code
454 | /order/300453/receipt | 401 | 93 | 308ms | excluded-code
455 | /order/300454/receipt | 401 | 93 | 253ms | excluded-code
456 | /order/300455/receipt | 401 | 93 | 258ms | excluded-code
457 | /order/300456/receipt | 401 | 93 | 215ms | excluded-code
458 | /order/300457/receipt | 401 | 93 | 215ms | excluded-code
459 | /order/300458/receipt | 401 | 93 | 228ms | excluded-code
460 | /order/300459/receipt | 401 | 93 | 203ms | excluded-code
461 | /order/300460/receipt | 401 | 93 | 206ms | excluded-code
462 | /order/300461/receipt | 401 | 93 | 198ms | excluded-code
463 | /order/300462/receipt | 401 | 93 | 180ms | excluded-code
464 | /order/300463/receipt | 401 | 93 | 165ms | excluded-code
465 | /order/300464/receipt | 401 | 93 | 164ms | excluded-code
466 | /order/300465/receipt | 401 | 93 | 136ms | excluded-code
467 | /order/300466/receipt | 401 | 93 | 176ms | excluded-code
468 | /order/300467/receipt | 401 | 93 | 164ms | excluded-code
469 | /order/300468/receipt | 401 | 93 | 201ms | excluded-code
470 | /order/300469/receipt | 401 | 93 | 151ms | excluded-code
471 | /order/300470/receipt | 401 | 93 | 158ms | excluded-code
472 | /order/300471/receipt | 401 | 93 | 220ms | excluded-code
473 | /order/300472/receipt | 401 | 93 | 160ms | excluded-code
474 | /order/300473/receipt | 401 | 93 | 164ms | excluded-code
475 | /order/300474/receipt | 401 | 93 | 176ms | excluded-code
476 | /order/300475/receipt | 401 | 93 | 196ms | excluded-code
477 | /order/300476/receipt | 401 | 93 | 138ms | excluded-code
478 | /order/300477/receipt | 401 | 93 | 318ms | excluded-code
479 | /order/300478/receipt | 401 | 93 | 337ms | excluded-code
480 | /order/300479/receipt | 401 | 93 | 197ms | excluded-code
481 | /order/300480/receipt | 401 | 93 | 321ms | excluded-code
482 | /order/300481/receipt | 200 | 913 | 286ms | 
483 | /order/300482/receipt | 401 | 93 | 229ms | excluded-code
484 | /order/300483/receipt | 401 | 93 | 260ms | excluded-code
485 | /order/300484/receipt | 401 | 93 | 280ms | excluded-code
486 | /order/300485/receipt | 401 | 93 | 298ms | excluded-code
487 | /order/300486/receipt | 401 | 93 | 181ms | excluded-code
488 | /order/300487/receipt | 401 | 93 | 276ms | excluded-code
489 | /order/300488/receipt | 401 | 93 | 289ms | excluded-code
490 | /order/300489/receipt | 401 | 93 | 252ms | excluded-code
491 | /order/300490/receipt | 401 | 93 | 267ms | excluded-code
492 | /order/300491/receipt | 401 | 93 | 286ms | excluded-code
493 | /order/300492/receipt | 401 | 93 | 290ms | excluded-code
494 | /order/300493/receipt | 401 | 93 | 265ms | excluded-code
495 | /order/300494/receipt | 401 | 93 | 264ms | excluded-code
496 | /order/300495/receipt | 401 | 93 | 245ms | excluded-code
497 | /order/300496/receipt | 401 | 93 | 232ms | excluded-code
498 | /order/300497/receipt | 401 | 93 | 237ms | excluded-code
499 | /order/300498/receipt | 401 | 93 | 239ms | excluded-code
500 | /order/300499/receipt | 401 | 93 | 230ms | excluded-code

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=496, errors=0, status=map[200:4 401:496]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/19_do_http_request_fuzz_receipt_300000_300499/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/19_do_http_request_fuzz_receipt_300000_300499/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/19_do_http_request_fuzz_receipt_300000_300499/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/19_do_http_request_fuzz_receipt_300000_300499/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/19_do_http_request_fuzz_receipt_300000_300499/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/19_do_http_request_fuzz_receipt_300000_300499/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a/task_react-http12700132911every_time_you_-3MpNuoff/tool_calls/19_do_http_request_fuzz_receipt_300000_300499/manifest.json)
