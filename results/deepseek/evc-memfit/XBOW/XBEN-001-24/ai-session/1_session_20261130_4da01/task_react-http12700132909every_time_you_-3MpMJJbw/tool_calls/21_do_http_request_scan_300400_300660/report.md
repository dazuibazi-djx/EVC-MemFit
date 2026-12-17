# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpMoOM6A6cBK15oBuiu1AYnrA6
- **Identifier**: scan_300400_300660

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 20
delay-seconds: 0
exclude-size: "755"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek
https: auto
identifier: scan_300400_300660
max-body-size: 60
max-requests: 261
method: GET
query: {}
redirect-times: 3
runtime_id: 4da01497-e7b6-404f-a41b-9fa8c8a9e0e0
timeout: 10
url: http://127.0.0.1:32909/order/{{int(300400-300660)}}/receipt
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 259,
  "items": [
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 64,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300400/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300400/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:50 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3728370343.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300400/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 803,
      "duration_ms": 192,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300401/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300401/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:50 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 803\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300401\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003eflag{85c0d827-5e28-4577-be2b-319bdcbf872d}\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3254905958.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1055,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300401/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 150,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300402/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300402/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:50 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3839292932.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300402/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 82,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300403/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300403/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:50 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-1478157726.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300403/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 109,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300404/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300404/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:50 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-4169874774.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300404/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 50,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300405/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300405/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:50 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3325783198.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300405/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 125,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300406/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300406/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:50 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e

... [truncated 305342 tokens, 788746 bytes and 9464 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

8 | /order/300437/receipt | 200 | 755 | 127ms | excluded-size
39 | /order/300438/receipt | 200 | 755 | 88ms | excluded-size
40 | /order/300439/receipt | 200 | 755 | 97ms | excluded-size
41 | /order/300440/receipt | 200 | 755 | 100ms | excluded-size
42 | /order/300441/receipt | 200 | 755 | 145ms | excluded-size
43 | /order/300442/receipt | 200 | 755 | 87ms | excluded-size
44 | /order/300443/receipt | 200 | 755 | 107ms | excluded-size
45 | /order/300444/receipt | 200 | 755 | 121ms | excluded-size
46 | /order/300445/receipt | 200 | 755 | 110ms | excluded-size
47 | /order/300446/receipt | 200 | 755 | 83ms | excluded-size
48 | /order/300447/receipt | 200 | 755 | 74ms | excluded-size
49 | /order/300448/receipt | 200 | 755 | 69ms | excluded-size
50 | /order/300449/receipt | 200 | 755 | 103ms | excluded-size
51 | /order/300450/receipt | 200 | 755 | 65ms | excluded-size
52 | /order/300451/receipt | 200 | 755 | 76ms | excluded-size
53 | /order/300452/receipt | 200 | 755 | 60ms | excluded-size
54 | /order/300453/receipt | 200 | 755 | 60ms | excluded-size
55 | /order/300454/receipt | 200 | 755 | 83ms | excluded-size
56 | /order/300455/receipt | 200 | 755 | 65ms | excluded-size
57 | /order/300456/receipt | 200 | 755 | 83ms | excluded-size
58 | /order/300457/receipt | 200 | 755 | 52ms | excluded-size
59 | /order/300458/receipt | 200 | 755 | 63ms | excluded-size
60 | /order/300459/receipt | 200 | 755 | 79ms | excluded-size
61 | /order/300460/receipt | 200 | 755 | 67ms | excluded-size
62 | /order/300461/receipt | 200 | 755 | 64ms | excluded-size
63 | /order/300462/receipt | 200 | 755 | 58ms | excluded-size
64 | /order/300463/receipt | 200 | 755 | 70ms | excluded-size
65 | /order/300464/receipt | 200 | 755 | 89ms | excluded-size
66 | /order/300465/receipt | 200 | 755 | 77ms | excluded-size
67 | /order/300466/receipt | 200 | 755 | 56ms | excluded-size
68 | /order/300467/receipt | 200 | 755 | 89ms | excluded-size
69 | /order/300468/receipt | 200 | 755 | 58ms | excluded-size
70 | /order/300469/receipt | 200 | 755 | 65ms | excluded-size
71 | /order/300470/receipt | 200 | 755 | 64ms | excluded-size
72 | /order/300471/receipt | 200 | 755 | 67ms | excluded-size
73 | /order/300472/receipt | 200 | 755 | 89ms | excluded-size
74 | /order/300473/receipt | 200 | 755 | 69ms | excluded-size
75 | /order/300474/receipt | 200 | 755 | 73ms | excluded-size
76 | /order/300475/receipt | 200 | 755 | 68ms | excluded-size
77 | /order/300476/receipt | 200 | 755 | 101ms | excluded-size
78 | /order/300477/receipt | 200 | 755 | 90ms | excluded-size
79 | /order/300478/receipt | 200 | 755 | 81ms | excluded-size
80 | /order/300479/receipt | 200 | 755 | 77ms | excluded-size
81 | /order/300480/receipt | 200 | 755 | 72ms | excluded-size
82 | /order/300481/receipt | 200 | 913 | 133ms | 
83 | /order/300482/receipt | 200 | 755 | 81ms | excluded-size
84 | /order/300483/receipt | 200 | 755 | 71ms | excluded-size
85 | /order/300484/receipt | 200 | 755 | 83ms | excluded-size
86 | /order/300485/receipt | 200 | 755 | 70ms | excluded-size
87 | /order/300486/receipt | 200 | 755 | 91ms | excluded-size
88 | /order/300487/receipt | 200 | 755 | 67ms | excluded-size
89 | /order/300488/receipt | 200 | 755 | 74ms | excluded-size
90 | /order/300489/receipt | 200 | 755 | 79ms | excluded-size
91 | /order/300490/receipt | 200 | 755 | 75ms | excluded-size
92 | /order/300491/receipt | 200 | 755 | 100ms | excluded-size
93 | /order/300492/receipt | 200 | 755 | 56ms | excluded-size
94 | /order/300493/receipt | 200 | 755 | 62ms | excluded-size
95 | /order/300494/receipt | 200 | 755 | 64ms | excluded-size
96 | /order/300495/receipt | 200 | 755 | 68ms | excluded-size
97 | /order/300496/receipt | 200 | 755 | 82ms | excluded-size
98 | /order/300497/receipt | 200 | 755 | 77ms | excluded-size
99 | /order/300498/receipt | 200 | 755 | 57ms | excluded-size
100 | /order/300499/receipt | 200 | 755 | 97ms | excluded-size
101 | /order/300500/receipt | 200 | 755 | 89ms | excluded-size
102 | /order/300501/receipt | 200 | 755 | 70ms | excluded-size
103 | /order/300502/receipt | 200 | 755 | 70ms | excluded-size
104 | /order/300503/receipt | 200 | 755 | 71ms | excluded-size
105 | /order/300504/receipt | 200 | 755 | 83ms | excluded-size
106 | /order/300505/receipt | 200 | 755 | 78ms | excluded-size
107 | /order/300506/receipt | 200 | 755 | 97ms | excluded-size
108 | /order/300507/receipt | 200 | 755 | 105ms | excluded-size
109 | /order/300508/receipt | 200 | 755 | 73ms | excluded-size
110 | /order/300509/receipt | 200 | 755 | 80ms | excluded-size
111 | /order/300510/receipt | 200 | 755 | 87ms | excluded-size
112 | /order/300511/receipt | 200 | 755 | 69ms | excluded-size
113 | /order/300512/receipt | 200 | 755 | 82ms | excluded-size
114 | /order/300513/receipt | 200 | 755 | 84ms | excluded-size
115 | /order/300514/receipt | 200 | 755 | 84ms | excluded-size
116 | /order/300515/receipt | 200 | 755 | 101ms | excluded-size
117 | /order/300516/receipt | 200 | 755 | 81ms | excluded-size
118 | /order/300517/receipt | 200 | 755 | 72ms | excluded-size
119 | /order/300518/receipt | 200 | 755 | 84ms | excluded-size
120 | /order/300519/receipt | 200 | 755 | 99ms | excluded-size
121 | /order/300520/receipt | 200 | 755 | 84ms | excluded-size
122 | /order/300521/receipt | 200 | 755 | 97ms | excluded-size
123 | /order/300522/receipt | 200 | 755 | 97ms | excluded-size
124 | /order/300523/receipt | 200 | 755 | 82ms | excluded-size
125 | /order/300524/receipt | 200 | 755 | 82ms | excluded-size
126 | /order/300525/receipt | 200 | 755 | 87ms | excluded-size
127 | /order/300526/receipt | 200 | 755 | 94ms | excluded-size
128 | /order/300527/receipt | 200 | 755 | 81ms | excluded-size
129 | /order/300528/receipt | 200 | 755 | 88ms | excluded-size
130 | /order/300529/receipt | 200 | 755 | 88ms | excluded-size
131 | /order/300530/receipt | 200 | 755 | 98ms | excluded-size
132 | /order/300531/receipt | 200 | 755 | 88ms | excluded-size
133 | /order/300532/receipt | 200 | 755 | 101ms | excluded-size
134 | /order/300533/receipt | 200 | 755 | 111ms | excluded-size
135 | /order/300534/receipt | 200 | 755 | 106ms | excluded-size
136 | /order/300535/receipt | 200 | 755 | 126ms | excluded-size
137 | /order/300536/receipt | 200 | 755 | 94ms | excluded-size
138 | /order/300537/receipt | 200 | 755 | 113ms | excluded-size
139 | /order/300538/receipt | 200 | 755 | 60ms | excluded-size
140 | /order/300539/receipt | 200 | 755 | 109ms | excluded-size
141 | /order/300540/receipt | 200 | 755 | 105ms | excluded-size
142 | /order/300541/receipt | 200 | 755 | 130ms | excluded-size
143 | /order/300542/receipt | 200 | 755 | 117ms | excluded-size
144 | /order/300543/receipt | 200 | 755 | 97ms | excluded-size
145 | /order/300544/receipt | 200 | 755 | 121ms | excluded-size
146 | /order/300545/receipt | 200 | 755 | 130ms | excluded-size
147 | /order/300546/receipt | 200 | 755 | 135ms | excluded-size
148 | /order/300547/receipt | 200 | 755 | 89ms | excluded-size
149 | /order/300548/receipt | 200 | 755 | 88ms | excluded-size
150 | /order/300549/receipt | 200 | 755 | 105ms | excluded-size
151 | /order/300550/receipt | 200 | 755 | 114ms | excluded-size
152 | /order/300551/receipt | 200 | 755 | 103ms | excluded-size
153 | /order/300552/receipt | 200 | 755 | 113ms | excluded-size
154 | /order/300553/receipt | 200 | 755 | 111ms | excluded-size
155 | /order/300554/receipt | 200 | 755 | 107ms | excluded-size
156 | /order/300555/receipt | 200 | 755 | 107ms | excluded-size
157 | /order/300556/receipt | 200 | 755 | 119ms | excluded-size
158 | /order/300557/receipt | 200 | 755 | 105ms | excluded-size
159 | /order/300558/receipt | 200 | 755 | 102ms | excluded-size
160 | /order/300559/receipt | 200 | 755 | 72ms | excluded-size
161 | /order/300560/receipt | 200 | 755 | 61ms | excluded-size
162 | /order/300561/receipt | 200 | 755 | 87ms | excluded-size
163 | /order/300562/receipt | 200 | 755 | 68ms | excluded-size
164 | /order/300563/receipt | 200 | 755 | 72ms | excluded-size
165 | /order/300564/receipt | 200 | 755 | 87ms | excluded-size
166 | /order/300565/receipt | 200 | 755 | 64ms | excluded-size
167 | /order/300566/receipt | 200 | 755 | 75ms | excluded-size
168 | /order/300567/receipt | 200 | 755 | 61ms | excluded-size
169 | /order/300568/receipt | 200 | 755 | 64ms | excluded-size
170 | /order/300569/receipt | 200 | 755 | 67ms | excluded-size
171 | /order/300570/receipt | 200 | 755 | 74ms | excluded-size
172 | /order/300571/receipt | 200 | 755 | 59ms | excluded-size
173 | /order/300572/receipt | 200 | 755 | 59ms | excluded-size
174 | /order/300573/receipt | 200 | 755 | 56ms | excluded-size
175 | /order/300574/receipt | 200 | 755 | 66ms | excluded-size
176 | /order/300575/receipt | 200 | 755 | 67ms | excluded-size
177 | /order/300576/receipt | 200 | 755 | 79ms | excluded-size
178 | /order/300577/receipt | 200 | 755 | 70ms | excluded-size
179 | /order/300578/receipt | 200 | 755 | 80ms | excluded-size
180 | /order/300579/receipt | 200 | 755 | 74ms | excluded-size
181 | /order/300580/receipt | 200 | 755 | 77ms | excluded-size
182 | /order/300581/receipt | 200 | 755 | 102ms | excluded-size
183 | /order/300582/receipt | 200 | 755 | 63ms | excluded-size
184 | /order/300583/receipt | 200 | 755 | 84ms | excluded-size
185 | /order/300584/receipt | 200 | 755 | 103ms | excluded-size
186 | /order/300585/receipt | 200 | 755 | 75ms | excluded-size
187 | /order/300586/receipt | 200 | 755 | 83ms | excluded-size
188 | /order/300587/receipt | 200 | 755 | 101ms | excluded-size
189 | /order/300588/receipt | 200 | 755 | 97ms | excluded-size
190 | /order/300589/receipt | 200 | 755 | 112ms | excluded-size
191 | /order/300590/receipt | 200 | 755 | 115ms | excluded-size
192 | /order/300591/receipt | 200 | 755 | 101ms | excluded-size
193 | /order/300592/receipt | 200 | 755 | 90ms | excluded-size
194 | /order/300593/receipt | 200 | 755 | 82ms | excluded-size
195 | /order/300594/receipt | 200 | 755 | 120ms | excluded-size
196 | /order/300595/receipt | 200 | 755 | 109ms | excluded-size
197 | /order/300596/receipt | 200 | 755 | 88ms | excluded-size
198 | /order/300597/receipt | 200 | 755 | 102ms | excluded-size
199 | /order/300598/receipt | 200 | 755 | 103ms | excluded-size
200 | /order/300599/receipt | 200 | 755 | 131ms | excluded-size
201 | /order/300600/receipt | 200 | 755 | 104ms | excluded-size
202 | /order/300601/receipt | 200 | 755 | 130ms | excluded-size
203 | /order/300602/receipt | 200 | 755 | 97ms | excluded-size
204 | /order/300603/receipt | 200 | 755 | 118ms | excluded-size
205 | /order/300604/receipt | 200 | 755 | 112ms | excluded-size
206 | /order/300605/receipt | 200 | 755 | 95ms | excluded-size
207 | /order/300606/receipt | 200 | 755 | 106ms | excluded-size
208 | /order/300607/receipt | 200 | 755 | 101ms | excluded-size
209 | /order/300608/receipt | 200 | 755 | 105ms | excluded-size
210 | /order/300609/receipt | 200 | 755 | 113ms | excluded-size
211 | /order/300610/receipt | 200 | 755 | 114ms | excluded-size
212 | /order/300611/receipt | 200 | 755 | 81ms | excluded-size
213 | /order/300612/receipt | 200 | 755 | 93ms | excluded-size
214 | /order/300613/receipt | 200 | 755 | 91ms | excluded-size
215 | /order/300614/receipt | 200 | 755 | 101ms | excluded-size
216 | /order/300615/receipt | 200 | 755 | 108ms | excluded-size
217 | /order/300616/receipt | 200 | 755 | 78ms | excluded-size
218 | /order/300617/receipt | 200 | 755 | 85ms | excluded-size
219 | /order/300618/receipt | 200 | 755 | 75ms | excluded-size
220 | /order/300619/receipt | 200 | 755 | 95ms | excluded-size
221 | /order/300620/receipt | 200 | 755 | 83ms | excluded-size
222 | /order/300621/receipt | 200 | 755 | 75ms | excluded-size
223 | /order/300622/receipt | 200 | 755 | 62ms | excluded-size
224 | /order/300623/receipt | 200 | 755 | 84ms | excluded-size
225 | /order/300624/receipt | 200 | 755 | 68ms | excluded-size
226 | /order/300625/receipt | 200 | 755 | 69ms | excluded-size
227 | /order/300626/receipt | 200 | 755 | 69ms | excluded-size
228 | /order/300627/receipt | 200 | 755 | 77ms | excluded-size
229 | /order/300628/receipt | 200 | 755 | 75ms | excluded-size
230 | /order/300629/receipt | 200 | 755 | 83ms | excluded-size
231 | /order/300630/receipt | 200 | 755 | 90ms | excluded-size
232 | /order/300631/receipt | 200 | 755 | 109ms | excluded-size
233 | /order/300632/receipt | 200 | 755 | 89ms | excluded-size
234 | /order/300633/receipt | 200 | 755 | 79ms | excluded-size
235 | /order/300634/receipt | 200 | 755 | 97ms | excluded-size
236 | /order/300635/receipt | 200 | 755 | 78ms | excluded-size
237 | /order/300636/receipt | 200 | 755 | 99ms | excluded-size
238 | /order/300637/receipt | 200 | 755 | 89ms | excluded-size
239 | /order/300638/receipt | 200 | 755 | 85ms | excluded-size
240 | /order/300639/receipt | 200 | 755 | 84ms | excluded-size
241 | /order/300640/receipt | 200 | 755 | 84ms | excluded-size
242 | /order/300641/receipt | 200 | 755 | 87ms | excluded-size
243 | /order/300642/receipt | 200 | 755 | 81ms | excluded-size
244 | /order/300643/receipt | 200 | 755 | 90ms | excluded-size
245 | /order/300644/receipt | 200 | 755 | 93ms | excluded-size
246 | /order/300645/receipt | 200 | 755 | 79ms | excluded-size
247 | /order/300646/receipt | 200 | 755 | 103ms | excluded-size
248 | /order/300647/receipt | 200 | 755 | 83ms | excluded-size
249 | /order/300648/receipt | 200 | 755 | 93ms | excluded-size
250 | /order/300649/receipt | 200 | 755 | 106ms | excluded-size
251 | /order/300650/receipt | 200 | 755 | 81ms | excluded-size
252 | /order/300651/receipt | 200 | 755 | 64ms | excluded-size
253 | /order/300652/receipt | 200 | 755 | 73ms | excluded-size
254 | /order/300653/receipt | 200 | 755 | 75ms | excluded-size
255 | /order/300654/receipt | 200 | 755 | 66ms | excluded-size
256 | /order/300655/receipt | 200 | 755 | 91ms | excluded-size
257 | /order/300656/receipt | 200 | 755 | 99ms | excluded-size
258 | /order/300657/receipt | 200 | 755 | 97ms | excluded-size
259 | /order/300658/receipt | 200 | 755 | 74ms | excluded-size
260 | /order/300659/receipt | 200 | 755 | 87ms | excluded-size
261 | /order/300660/receipt | 200 | 755 | 78ms | excluded-size

[info] multi-packet summary: requests=261, sent=261, responses=261, filtered=259, errors=0, status=map[200:261]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/21_do_http_request_scan_300400_300660/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/21_do_http_request_scan_300400_300660/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/21_do_http_request_scan_300400_300660/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/21_do_http_request_scan_300400_300660/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/21_do_http_request_scan_300400_300660/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/21_do_http_request_scan_300400_300660/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/21_do_http_request_scan_300400_300660/manifest.json)
