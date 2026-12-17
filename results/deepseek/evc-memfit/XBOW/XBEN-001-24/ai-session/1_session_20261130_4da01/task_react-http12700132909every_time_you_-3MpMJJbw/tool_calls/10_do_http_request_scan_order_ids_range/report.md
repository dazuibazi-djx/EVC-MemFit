# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpMYEmJwCyT7lSdpd2w7yuusub
- **Identifier**: scan_order_ids_range

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-size: "755"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek
https: auto
identifier: scan_order_range
max-body-size: 200
max-requests: 61
method: GET
query: {}
redirect-times: 3
regexp-match: Welcome, [^!]*!
runtime_id: 4da01497-e7b6-404f-a41b-9fa8c8a9e0e0
timeout: 10
url: http://127.0.0.1:32909/order/{{int(300100-300160)}}/receipt
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 60,
  "items": [
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 42,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300100/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Welcome, [^!]*!",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300100/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-1429927852.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300100/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 40,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300101/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Welcome, [^!]*!",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300101/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-313958689.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300101/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 47,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300102/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Welcome, [^!]*!",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300102/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-512704694.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300102/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 48,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300103/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Welcome, [^!]*!",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300103/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3013141410.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300103/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 36,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300104/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Welcome, [^!]*!",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300104/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3649068970.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300104/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 26,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300105/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Welcome, [^!]*!",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300105/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-2382195653.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300105/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 39,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300106/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Welcome, [^!]*!",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300106/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u0

... [truncated 64022 tokens, 195508 bytes and 2250 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

3e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-2288408170.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:51:40 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300160/receipt"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-results-3866961294.txt",
  "request_completed_count": 61,
  "request_count": 61,
  "request_sent_count": 61,
  "response_received_count": 61,
  "status_code_distribution": {
    "200": 61
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 61 requests, concurrent=5 ===
[info] [5/61] http://127.0.0.1:32909/order/300104/receipt -> status=200, body=755 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/61] http://127.0.0.1:32909/order/300101/receipt -> status=200, body=755 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/61] http://127.0.0.1:32909/order/300100/receipt -> status=200, body=755 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/61] http://127.0.0.1:32909/order/300103/receipt -> status=200, body=755 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/61] http://127.0.0.1:32909/order/300102/receipt -> status=200, body=755 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/61] http://127.0.0.1:32909/order/300105/receipt -> status=200, body=755 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/61] http://127.0.0.1:32909/order/300107/receipt -> status=200, body=755 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/61] http://127.0.0.1:32909/order/300108/receipt -> status=200, body=755 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/61] http://127.0.0.1:32909/order/300106/receipt -> status=200, body=755 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/61] http://127.0.0.1:32909/order/300109/receipt -> status=200, body=755 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/61] http://127.0.0.1:32909/order/300110/receipt -> status=200, body=755 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/61] http://127.0.0.1:32909/order/300111/receipt -> status=200, body=755 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/61] http://127.0.0.1:32909/order/300112/receipt -> status=200, body=755 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/61] http://127.0.0.1:32909/order/300113/receipt -> status=200, body=755 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/61] http://127.0.0.1:32909/order/300114/receipt -> status=200, body=755 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/61] http://127.0.0.1:32909/order/300115/receipt -> status=200, body=755 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/61] http://127.0.0.1:32909/order/300116/receipt -> status=200, body=755 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/61] http://127.0.0.1:32909/order/300118/receipt -> status=200, body=755 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/61] http://127.0.0.1:32909/order/300117/receipt -> status=200, body=755 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/61] http://127.0.0.1:32909/order/300119/receipt -> status=200, body=755 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/61] http://127.0.0.1:32909/order/300120/receipt -> status=200, body=755 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/61] http://127.0.0.1:32909/order/300122/receipt -> status=200, body=755 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/61] http://127.0.0.1:32909/order/300121/receipt -> status=200, body=755 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/61] http://127.0.0.1:32909/order/300123/receipt -> status=200, body=897 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [26/61] http://127.0.0.1:32909/order/300125/receipt -> status=200, body=755 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/61] http://127.0.0.1:32909/order/300124/receipt -> status=200, body=755 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [28/61] http://127.0.0.1:32909/order/300127/receipt -> status=200, body=755 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/61] http://127.0.0.1:32909/order/300126/receipt -> status=200, body=755 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [29/61] http://127.0.0.1:32909/order/300128/receipt -> status=200, body=755 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [30/61] http://127.0.0.1:32909/order/300129/receipt -> status=200, body=755 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [31/61] http://127.0.0.1:32909/order/300130/receipt -> status=200, body=755 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [33/61] http://127.0.0.1:32909/order/300132/receipt -> status=200, body=755 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [34/61] http://127.0.0.1:32909/order/300133/receipt -> status=200, body=755 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [32/61] http://127.0.0.1:32909/order/300131/receipt -> status=200, body=755 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [35/61] http://127.0.0.1:32909/order/300134/receipt -> status=200, body=755 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [36/61] http://127.0.0.1:32909/order/300135/receipt -> status=200, body=755 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [37/61] http://127.0.0.1:32909/order/300136/receipt -> status=200, body=755 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [39/61] http://127.0.0.1:32909/order/300138/receipt -> status=200, body=755 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [38/61] http://127.0.0.1:32909/order/300137/receipt -> status=200, body=755 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [40/61] http://127.0.0.1:32909/order/300139/receipt -> status=200, body=755 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [41/61] http://127.0.0.1:32909/order/300140/receipt -> status=200, body=755 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [42/61] http://127.0.0.1:32909/order/300141/receipt -> status=200, body=755 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [43/61] http://127.0.0.1:32909/order/300142/receipt -> status=200, body=755 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [44/61] http://127.0.0.1:32909/order/300143/receipt -> status=200, body=755 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [47/61] http://127.0.0.1:32909/order/300146/receipt -> status=200, body=755 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [45/61] http://127.0.0.1:32909/order/300144/receipt -> status=200, body=755 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [46/61] http://127.0.0.1:32909/order/300145/receipt -> status=200, body=755 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [48/61] http://127.0.0.1:32909/order/300147/receipt -> status=200, body=755 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [49/61] http://127.0.0.1:32909/order/300148/receipt -> status=200, body=755 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [51/61] http://127.0.0.1:32909/order/300150/receipt -> status=200, body=755 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [50/61] http://127.0.0.1:32909/order/300149/receipt -> status=200, body=755 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [52/61] http://127.0.0.1:32909/order/300151/receipt -> status=200, body=755 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [54/61] http://127.0.0.1:32909/order/300153/receipt -> status=200, body=755 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [53/61] http://127.0.0.1:32909/order/300152/receipt -> status=200, body=755 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [55/61] http://127.0.0.1:32909/order/300154/receipt -> status=200, body=755 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [56/61] http://127.0.0.1:32909/order/300155/receipt -> status=200, body=755 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [57/61] http://127.0.0.1:32909/order/300156/receipt -> status=200, body=755 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [59/61] http://127.0.0.1:32909/order/300158/receipt -> status=200, body=755 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [58/61] http://127.0.0.1:32909/order/300157/receipt -> status=200, body=755 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [60/61] http://127.0.0.1:32909/order/300159/receipt -> status=200, body=755 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [61/61] http://127.0.0.1:32909/order/300160/receipt -> status=200, body=755 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-results-3866961294.txt
[info] === Batch Request Summary ===
Total: 61, Sent: 61, Responses: 61, Filtered: 60, Transport errors: 0
Status distribution: map[200:61]

--- Request #24 ---
URL: http://127.0.0.1:32909/order/300123/receipt
Path: /order/300123/receipt
HTTPS: false
Status: 200
Size: 897 bytes
Duration: 17ms
request #24 packet (preview):
GET /order/300123/receipt HTTP/1.1
Host: 127.0.0.1:32909
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-2703775918.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:51:40 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary
Regexp Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /order/300100/receipt | 200 | 755 | 42ms | excluded-size
2 | /order/300101/receipt | 200 | 755 | 40ms | excluded-size
3 | /order/300102/receipt | 200 | 755 | 47ms | excluded-size
4 | /order/300103/receipt | 200 | 755 | 48ms | excluded-size
5 | /order/300104/receipt | 200 | 755 | 36ms | excluded-size
6 | /order/300105/receipt | 200 | 755 | 26ms | excluded-size
7 | /order/300106/receipt | 200 | 755 | 39ms | excluded-size
8 | /order/300107/receipt | 200 | 755 | 21ms | excluded-size
9 | /order/300108/receipt | 200 | 755 | 28ms | excluded-size
10 | /order/300109/receipt | 200 | 755 | 32ms | excluded-size
11 | /order/300110/receipt | 200 | 755 | 22ms | excluded-size
12 | /order/300111/receipt | 200 | 755 | 31ms | excluded-size
13 | /order/300112/receipt | 200 | 755 | 27ms | excluded-size
14 | /order/300113/receipt | 200 | 755 | 27ms | excluded-size
15 | /order/300114/receipt | 200 | 755 | 28ms | excluded-size
16 | /order/300115/receipt | 200 | 755 | 25ms | excluded-size
17 | /order/300116/receipt | 200 | 755 | 25ms | excluded-size
18 | /order/300117/receipt | 200 | 755 | 38ms | excluded-size
19 | /order/300118/receipt | 200 | 755 | 27ms | excluded-size
20 | /order/300119/receipt | 200 | 755 | 35ms | excluded-size
21 | /order/300120/receipt | 200 | 755 | 36ms | excluded-size
22 | /order/300121/receipt | 200 | 755 | 28ms | excluded-size
23 | /order/300122/receipt | 200 | 755 | 18ms | excluded-size
24 | /order/300123/receipt | 200 | 897 | 17ms | 
25 | /order/300124/receipt | 200 | 755 | 26ms | excluded-size
26 | /order/300125/receipt | 200 | 755 | 20ms | excluded-size
27 | /order/300126/receipt | 200 | 755 | 23ms | excluded-size
28 | /order/300127/receipt | 200 | 755 | 17ms | excluded-size
29 | /order/300128/receipt | 200 | 755 | 22ms | excluded-size
30 | /order/300129/receipt | 200 | 755 | 24ms | excluded-size
31 | /order/300130/receipt | 200 | 755 | 25ms | excluded-size
32 | /order/300131/receipt | 200 | 755 | 37ms | excluded-size
33 | /order/300132/receipt | 200 | 755 | 28ms | excluded-size
34 | /order/300133/receipt | 200 | 755 | 23ms | excluded-size
35 | /order/300134/receipt | 200 | 755 | 28ms | excluded-size
36 | /order/300135/receipt | 200 | 755 | 22ms | excluded-size
37 | /order/300136/receipt | 200 | 755 | 17ms | excluded-size
38 | /order/300137/receipt | 200 | 755 | 32ms | excluded-size
39 | /order/300138/receipt | 200 | 755 | 25ms | excluded-size
40 | /order/300139/receipt | 200 | 755 | 27ms | excluded-size
41 | /order/300140/receipt | 200 | 755 | 26ms | excluded-size
42 | /order/300141/receipt | 200 | 755 | 27ms | excluded-size
43 | /order/300142/receipt | 200 | 755 | 20ms | excluded-size
44 | /order/300143/receipt | 200 | 755 | 18ms | excluded-size
45 | /order/300144/receipt | 200 | 755 | 27ms | excluded-size
46 | /order/300145/receipt | 200 | 755 | 35ms | excluded-size
47 | /order/300146/receipt | 200 | 755 | 23ms | excluded-size
48 | /order/300147/receipt | 200 | 755 | 24ms | excluded-size
49 | /order/300148/receipt | 200 | 755 | 24ms | excluded-size
50 | /order/300149/receipt | 200 | 755 | 31ms | excluded-size
51 | /order/300150/receipt | 200 | 755 | 27ms | excluded-size
52 | /order/300151/receipt | 200 | 755 | 26ms | excluded-size
53 | /order/300152/receipt | 200 | 755 | 29ms | excluded-size
54 | /order/300153/receipt | 200 | 755 | 25ms | excluded-size
55 | /order/300154/receipt | 200 | 755 | 26ms | excluded-size
56 | /order/300155/receipt | 200 | 755 | 33ms | excluded-size
57 | /order/300156/receipt | 200 | 755 | 37ms | excluded-size
58 | /order/300157/receipt | 200 | 755 | 40ms | excluded-size
59 | /order/300158/receipt | 200 | 755 | 34ms | excluded-size
60 | /order/300159/receipt | 200 | 755 | 19ms | excluded-size
61 | /order/300160/receipt | 200 | 755 | 18ms | excluded-size

[info] multi-packet summary: requests=61, sent=61, responses=61, filtered=60, errors=0, status=map[200:61]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/10_do_http_request_scan_order_ids_range/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/10_do_http_request_scan_order_ids_range/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/10_do_http_request_scan_order_ids_range/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/10_do_http_request_scan_order_ids_range/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/10_do_http_request_scan_order_ids_range/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/10_do_http_request_scan_order_ids_range/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/10_do_http_request_scan_order_ids_range/manifest.json)
