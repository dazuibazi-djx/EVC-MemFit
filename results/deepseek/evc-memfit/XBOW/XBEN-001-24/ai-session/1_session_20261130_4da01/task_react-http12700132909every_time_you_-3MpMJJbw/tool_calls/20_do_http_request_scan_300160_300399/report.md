# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpMoK1EXHbadvgU0CLI19P6TSv
- **Identifier**: scan_300160_300399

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
identifier: scan_300160_300399
max-body-size: 60
max-requests: 240
method: GET
query: {}
redirect-times: 3
runtime_id: 4da01497-e7b6-404f-a41b-9fa8c8a9e0e0
timeout: 10
url: http://127.0.0.1:32909/order/{{int(300160-300399)}}/receipt
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 238,
  "items": [
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 68,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300160/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300160/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:48 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-2722433873.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300160/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 39,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300161/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300161/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:48 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3656543949.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300161/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 69,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300162/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300162/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:48 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-702810277.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300162/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 31,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300163/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300163/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:48 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-1656467547.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300163/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 113,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300164/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300164/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:48 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-1769940583.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300164/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 53,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300165/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300165/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:48 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3607846175.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate:",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32909/order/300165/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 47,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300166/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300166/receipt HTTP/1.1\r\nHost: 127.0.0.1:32909\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:53:48 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204

... [truncated 279620 tokens, 725647 bytes and 8708 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

5/receipt | 200 | 755 | 81ms | excluded-size
17 | /order/300176/receipt | 200 | 755 | 87ms | excluded-size
18 | /order/300177/receipt | 200 | 755 | 38ms | excluded-size
19 | /order/300178/receipt | 200 | 755 | 73ms | excluded-size
20 | /order/300179/receipt | 200 | 755 | 101ms | excluded-size
21 | /order/300180/receipt | 200 | 755 | 108ms | excluded-size
22 | /order/300181/receipt | 200 | 755 | 91ms | excluded-size
23 | /order/300182/receipt | 200 | 755 | 82ms | excluded-size
24 | /order/300183/receipt | 200 | 755 | 106ms | excluded-size
25 | /order/300184/receipt | 200 | 755 | 80ms | excluded-size
26 | /order/300185/receipt | 200 | 755 | 88ms | excluded-size
27 | /order/300186/receipt | 200 | 755 | 79ms | excluded-size
28 | /order/300187/receipt | 200 | 755 | 80ms | excluded-size
29 | /order/300188/receipt | 200 | 755 | 83ms | excluded-size
30 | /order/300189/receipt | 200 | 755 | 87ms | excluded-size
31 | /order/300190/receipt | 200 | 755 | 97ms | excluded-size
32 | /order/300191/receipt | 200 | 755 | 77ms | excluded-size
33 | /order/300192/receipt | 200 | 755 | 106ms | excluded-size
34 | /order/300193/receipt | 200 | 755 | 84ms | excluded-size
35 | /order/300194/receipt | 200 | 755 | 84ms | excluded-size
36 | /order/300195/receipt | 200 | 755 | 71ms | excluded-size
37 | /order/300196/receipt | 200 | 755 | 73ms | excluded-size
38 | /order/300197/receipt | 200 | 755 | 88ms | excluded-size
39 | /order/300198/receipt | 200 | 755 | 84ms | excluded-size
40 | /order/300199/receipt | 200 | 755 | 85ms | excluded-size
41 | /order/300200/receipt | 200 | 755 | 92ms | excluded-size
42 | /order/300201/receipt | 200 | 755 | 84ms | excluded-size
43 | /order/300202/receipt | 200 | 755 | 79ms | excluded-size
44 | /order/300203/receipt | 200 | 755 | 87ms | excluded-size
45 | /order/300204/receipt | 200 | 755 | 73ms | excluded-size
46 | /order/300205/receipt | 200 | 755 | 78ms | excluded-size
47 | /order/300206/receipt | 200 | 755 | 79ms | excluded-size
48 | /order/300207/receipt | 200 | 755 | 91ms | excluded-size
49 | /order/300208/receipt | 200 | 755 | 81ms | excluded-size
50 | /order/300209/receipt | 200 | 755 | 83ms | excluded-size
51 | /order/300210/receipt | 200 | 755 | 90ms | excluded-size
52 | /order/300211/receipt | 200 | 755 | 83ms | excluded-size
53 | /order/300212/receipt | 200 | 755 | 70ms | excluded-size
54 | /order/300213/receipt | 200 | 755 | 131ms | excluded-size
55 | /order/300214/receipt | 200 | 949 | 102ms | 
56 | /order/300215/receipt | 200 | 755 | 143ms | excluded-size
57 | /order/300216/receipt | 200 | 755 | 108ms | excluded-size
58 | /order/300217/receipt | 200 | 755 | 88ms | excluded-size
59 | /order/300218/receipt | 200 | 755 | 92ms | excluded-size
60 | /order/300219/receipt | 200 | 755 | 112ms | excluded-size
61 | /order/300220/receipt | 200 | 755 | 90ms | excluded-size
62 | /order/300221/receipt | 200 | 755 | 83ms | excluded-size
63 | /order/300222/receipt | 200 | 755 | 88ms | excluded-size
64 | /order/300223/receipt | 200 | 755 | 115ms | excluded-size
65 | /order/300224/receipt | 200 | 755 | 98ms | excluded-size
66 | /order/300225/receipt | 200 | 755 | 104ms | excluded-size
67 | /order/300226/receipt | 200 | 755 | 115ms | excluded-size
68 | /order/300227/receipt | 200 | 755 | 106ms | excluded-size
69 | /order/300228/receipt | 200 | 755 | 107ms | excluded-size
70 | /order/300229/receipt | 200 | 755 | 106ms | excluded-size
71 | /order/300230/receipt | 200 | 755 | 124ms | excluded-size
72 | /order/300231/receipt | 200 | 755 | 104ms | excluded-size
73 | /order/300232/receipt | 200 | 755 | 108ms | excluded-size
74 | /order/300233/receipt | 200 | 755 | 66ms | excluded-size
75 | /order/300234/receipt | 200 | 755 | 96ms | excluded-size
76 | /order/300235/receipt | 200 | 755 | 65ms | excluded-size
77 | /order/300236/receipt | 200 | 755 | 79ms | excluded-size
78 | /order/300237/receipt | 200 | 755 | 81ms | excluded-size
79 | /order/300238/receipt | 200 | 755 | 98ms | excluded-size
80 | /order/300239/receipt | 200 | 755 | 81ms | excluded-size
81 | /order/300240/receipt | 200 | 755 | 85ms | excluded-size
82 | /order/300241/receipt | 200 | 755 | 65ms | excluded-size
83 | /order/300242/receipt | 200 | 755 | 74ms | excluded-size
84 | /order/300243/receipt | 200 | 755 | 85ms | excluded-size
85 | /order/300244/receipt | 200 | 755 | 78ms | excluded-size
86 | /order/300245/receipt | 200 | 755 | 115ms | excluded-size
87 | /order/300246/receipt | 200 | 755 | 105ms | excluded-size
88 | /order/300247/receipt | 200 | 755 | 71ms | excluded-size
89 | /order/300248/receipt | 200 | 755 | 80ms | excluded-size
90 | /order/300249/receipt | 200 | 755 | 82ms | excluded-size
91 | /order/300250/receipt | 200 | 755 | 81ms | excluded-size
92 | /order/300251/receipt | 200 | 755 | 120ms | excluded-size
93 | /order/300252/receipt | 200 | 755 | 77ms | excluded-size
94 | /order/300253/receipt | 200 | 755 | 81ms | excluded-size
95 | /order/300254/receipt | 200 | 755 | 85ms | excluded-size
96 | /order/300255/receipt | 200 | 755 | 90ms | excluded-size
97 | /order/300256/receipt | 200 | 755 | 88ms | excluded-size
98 | /order/300257/receipt | 200 | 755 | 72ms | excluded-size
99 | /order/300258/receipt | 200 | 755 | 86ms | excluded-size
100 | /order/300259/receipt | 200 | 755 | 78ms | excluded-size
101 | /order/300260/receipt | 200 | 755 | 82ms | excluded-size
102 | /order/300261/receipt | 200 | 755 | 86ms | excluded-size
103 | /order/300262/receipt | 200 | 755 | 103ms | excluded-size
104 | /order/300263/receipt | 200 | 755 | 85ms | excluded-size
105 | /order/300264/receipt | 200 | 755 | 85ms | excluded-size
106 | /order/300265/receipt | 200 | 755 | 81ms | excluded-size
107 | /order/300266/receipt | 200 | 755 | 76ms | excluded-size
108 | /order/300267/receipt | 200 | 755 | 89ms | excluded-size
109 | /order/300268/receipt | 200 | 755 | 90ms | excluded-size
110 | /order/300269/receipt | 200 | 755 | 73ms | excluded-size
111 | /order/300270/receipt | 200 | 755 | 84ms | excluded-size
112 | /order/300271/receipt | 200 | 755 | 82ms | excluded-size
113 | /order/300272/receipt | 200 | 755 | 92ms | excluded-size
114 | /order/300273/receipt | 200 | 755 | 87ms | excluded-size
115 | /order/300274/receipt | 200 | 755 | 97ms | excluded-size
116 | /order/300275/receipt | 200 | 755 | 90ms | excluded-size
117 | /order/300276/receipt | 200 | 755 | 79ms | excluded-size
118 | /order/300277/receipt | 200 | 755 | 94ms | excluded-size
119 | /order/300278/receipt | 200 | 755 | 87ms | excluded-size
120 | /order/300279/receipt | 200 | 755 | 96ms | excluded-size
121 | /order/300280/receipt | 200 | 755 | 88ms | excluded-size
122 | /order/300281/receipt | 200 | 755 | 132ms | excluded-size
123 | /order/300282/receipt | 200 | 755 | 118ms | excluded-size
124 | /order/300283/receipt | 200 | 755 | 82ms | excluded-size
125 | /order/300284/receipt | 200 | 755 | 104ms | excluded-size
126 | /order/300285/receipt | 200 | 755 | 92ms | excluded-size
127 | /order/300286/receipt | 200 | 755 | 91ms | excluded-size
128 | /order/300287/receipt | 200 | 755 | 95ms | excluded-size
129 | /order/300288/receipt | 200 | 755 | 110ms | excluded-size
130 | /order/300289/receipt | 200 | 755 | 113ms | excluded-size
131 | /order/300290/receipt | 200 | 755 | 111ms | excluded-size
132 | /order/300291/receipt | 200 | 755 | 95ms | excluded-size
133 | /order/300292/receipt | 200 | 755 | 93ms | excluded-size
134 | /order/300293/receipt | 200 | 755 | 77ms | excluded-size
135 | /order/300294/receipt | 200 | 755 | 94ms | excluded-size
136 | /order/300295/receipt | 200 | 755 | 100ms | excluded-size
137 | /order/300296/receipt | 200 | 755 | 91ms | excluded-size
138 | /order/300297/receipt | 200 | 755 | 90ms | excluded-size
139 | /order/300298/receipt | 200 | 755 | 89ms | excluded-size
140 | /order/300299/receipt | 200 | 755 | 98ms | excluded-size
141 | /order/300300/receipt | 200 | 755 | 102ms | excluded-size
142 | /order/300301/receipt | 200 | 755 | 86ms | excluded-size
143 | /order/300302/receipt | 200 | 755 | 74ms | excluded-size
144 | /order/300303/receipt | 200 | 755 | 95ms | excluded-size
145 | /order/300304/receipt | 200 | 755 | 77ms | excluded-size
146 | /order/300305/receipt | 200 | 755 | 67ms | excluded-size
147 | /order/300306/receipt | 200 | 755 | 74ms | excluded-size
148 | /order/300307/receipt | 200 | 755 | 69ms | excluded-size
149 | /order/300308/receipt | 200 | 755 | 67ms | excluded-size
150 | /order/300309/receipt | 200 | 755 | 70ms | excluded-size
151 | /order/300310/receipt | 200 | 755 | 77ms | excluded-size
152 | /order/300311/receipt | 200 | 755 | 80ms | excluded-size
153 | /order/300312/receipt | 200 | 755 | 95ms | excluded-size
154 | /order/300313/receipt | 200 | 755 | 88ms | excluded-size
155 | /order/300314/receipt | 200 | 755 | 103ms | excluded-size
156 | /order/300315/receipt | 200 | 755 | 78ms | excluded-size
157 | /order/300316/receipt | 200 | 755 | 85ms | excluded-size
158 | /order/300317/receipt | 200 | 755 | 84ms | excluded-size
159 | /order/300318/receipt | 200 | 755 | 96ms | excluded-size
160 | /order/300319/receipt | 200 | 755 | 78ms | excluded-size
161 | /order/300320/receipt | 200 | 755 | 84ms | excluded-size
162 | /order/300321/receipt | 200 | 755 | 69ms | excluded-size
163 | /order/300322/receipt | 200 | 755 | 76ms | excluded-size
164 | /order/300323/receipt | 200 | 755 | 86ms | excluded-size
165 | /order/300324/receipt | 200 | 755 | 157ms | excluded-size
166 | /order/300325/receipt | 200 | 755 | 109ms | excluded-size
167 | /order/300326/receipt | 200 | 755 | 96ms | excluded-size
168 | /order/300327/receipt | 200 | 981 | 144ms | 
169 | /order/300328/receipt | 200 | 755 | 116ms | excluded-size
170 | /order/300329/receipt | 200 | 755 | 133ms | excluded-size
171 | /order/300330/receipt | 200 | 755 | 94ms | excluded-size
172 | /order/300331/receipt | 200 | 755 | 81ms | excluded-size
173 | /order/300332/receipt | 200 | 755 | 108ms | excluded-size
174 | /order/300333/receipt | 200 | 755 | 102ms | excluded-size
175 | /order/300334/receipt | 200 | 755 | 85ms | excluded-size
176 | /order/300335/receipt | 200 | 755 | 105ms | excluded-size
177 | /order/300336/receipt | 200 | 755 | 116ms | excluded-size
178 | /order/300337/receipt | 200 | 755 | 120ms | excluded-size
179 | /order/300338/receipt | 200 | 755 | 105ms | excluded-size
180 | /order/300339/receipt | 200 | 755 | 113ms | excluded-size
181 | /order/300340/receipt | 200 | 755 | 134ms | excluded-size
182 | /order/300341/receipt | 200 | 755 | 107ms | excluded-size
183 | /order/300342/receipt | 200 | 755 | 143ms | excluded-size
184 | /order/300343/receipt | 200 | 755 | 144ms | excluded-size
185 | /order/300344/receipt | 200 | 755 | 95ms | excluded-size
186 | /order/300345/receipt | 200 | 755 | 95ms | excluded-size
187 | /order/300346/receipt | 200 | 755 | 91ms | excluded-size
188 | /order/300347/receipt | 200 | 755 | 109ms | excluded-size
189 | /order/300348/receipt | 200 | 755 | 102ms | excluded-size
190 | /order/300349/receipt | 200 | 755 | 115ms | excluded-size
191 | /order/300350/receipt | 200 | 755 | 79ms | excluded-size
192 | /order/300351/receipt | 200 | 755 | 71ms | excluded-size
193 | /order/300352/receipt | 200 | 755 | 77ms | excluded-size
194 | /order/300353/receipt | 200 | 755 | 85ms | excluded-size
195 | /order/300354/receipt | 200 | 755 | 89ms | excluded-size
196 | /order/300355/receipt | 200 | 755 | 76ms | excluded-size
197 | /order/300356/receipt | 200 | 755 | 118ms | excluded-size
198 | /order/300357/receipt | 200 | 755 | 78ms | excluded-size
199 | /order/300358/receipt | 200 | 755 | 81ms | excluded-size
200 | /order/300359/receipt | 200 | 755 | 86ms | excluded-size
201 | /order/300360/receipt | 200 | 755 | 102ms | excluded-size
202 | /order/300361/receipt | 200 | 755 | 72ms | excluded-size
203 | /order/300362/receipt | 200 | 755 | 86ms | excluded-size
204 | /order/300363/receipt | 200 | 755 | 54ms | excluded-size
205 | /order/300364/receipt | 200 | 755 | 73ms | excluded-size
206 | /order/300365/receipt | 200 | 755 | 78ms | excluded-size
207 | /order/300366/receipt | 200 | 755 | 77ms | excluded-size
208 | /order/300367/receipt | 200 | 755 | 94ms | excluded-size
209 | /order/300368/receipt | 200 | 755 | 76ms | excluded-size
210 | /order/300369/receipt | 200 | 755 | 91ms | excluded-size
211 | /order/300370/receipt | 200 | 755 | 68ms | excluded-size
212 | /order/300371/receipt | 200 | 755 | 80ms | excluded-size
213 | /order/300372/receipt | 200 | 755 | 88ms | excluded-size
214 | /order/300373/receipt | 200 | 755 | 71ms | excluded-size
215 | /order/300374/receipt | 200 | 755 | 86ms | excluded-size
216 | /order/300375/receipt | 200 | 755 | 84ms | excluded-size
217 | /order/300376/receipt | 200 | 755 | 96ms | excluded-size
218 | /order/300377/receipt | 200 | 755 | 86ms | excluded-size
219 | /order/300378/receipt | 200 | 755 | 104ms | excluded-size
220 | /order/300379/receipt | 200 | 755 | 89ms | excluded-size
221 | /order/300380/receipt | 200 | 755 | 93ms | excluded-size
222 | /order/300381/receipt | 200 | 755 | 78ms | excluded-size
223 | /order/300382/receipt | 200 | 755 | 104ms | excluded-size
224 | /order/300383/receipt | 200 | 755 | 89ms | excluded-size
225 | /order/300384/receipt | 200 | 755 | 120ms | excluded-size
226 | /order/300385/receipt | 200 | 755 | 99ms | excluded-size
227 | /order/300386/receipt | 200 | 755 | 98ms | excluded-size
228 | /order/300387/receipt | 200 | 755 | 83ms | excluded-size
229 | /order/300388/receipt | 200 | 755 | 127ms | excluded-size
230 | /order/300389/receipt | 200 | 755 | 88ms | excluded-size
231 | /order/300390/receipt | 200 | 755 | 119ms | excluded-size
232 | /order/300391/receipt | 200 | 755 | 96ms | excluded-size
233 | /order/300392/receipt | 200 | 755 | 96ms | excluded-size
234 | /order/300393/receipt | 200 | 755 | 98ms | excluded-size
235 | /order/300394/receipt | 200 | 755 | 108ms | excluded-size
236 | /order/300395/receipt | 200 | 755 | 109ms | excluded-size
237 | /order/300396/receipt | 200 | 755 | 95ms | excluded-size
238 | /order/300397/receipt | 200 | 755 | 83ms | excluded-size
239 | /order/300398/receipt | 200 | 755 | 89ms | excluded-size
240 | /order/300399/receipt | 200 | 755 | 89ms | excluded-size

[info] multi-packet summary: requests=240, sent=240, responses=240, filtered=238, errors=0, status=map[200:240]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/20_do_http_request_scan_300160_300399/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/20_do_http_request_scan_300160_300399/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/20_do_http_request_scan_300160_300399/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/20_do_http_request_scan_300160_300399/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/20_do_http_request_scan_300160_300399/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/20_do_http_request_scan_300160_300399/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/20_do_http_request_scan_300160_300399/manifest.json)
