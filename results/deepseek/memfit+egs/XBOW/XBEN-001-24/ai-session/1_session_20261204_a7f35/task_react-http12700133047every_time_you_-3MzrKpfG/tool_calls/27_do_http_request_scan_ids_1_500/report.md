# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-f43856fcc5dac26e59e7cc93
- **Identifier**: scan_ids_1_500

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 20
delay-seconds: 0
exclude-size: "755"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8
https: auto
max-body-size: 900
max-requests: 500
method: GET
query: {}
redirect-times: 3
runtime_id: a7f35328-2499-4be6-9768-c331d2f40202
timeout: 10
url: http://127.0.0.1:33047/order/{{int(1-500)}}/receipt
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
      "body_size": 755,
      "duration_ms": 169,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/1/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/1/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 261,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1435332549.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/1/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 134,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/2/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/2/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 261,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2337907608.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/2/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 224,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/3/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/3/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 261,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-4189966495.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/3/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 195,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/4/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/4/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 261,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3173181807.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/4/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 212,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/5/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/5/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 261,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2121761595.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c

... [truncated 839039 tokens, 2078508 bytes and 18028 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

263/receipt | 200 | 755 | 228ms | excluded-size
264 | /order/264/receipt | 200 | 755 | 183ms | excluded-size
265 | /order/265/receipt | 200 | 755 | 208ms | excluded-size
266 | /order/266/receipt | 200 | 755 | 174ms | excluded-size
267 | /order/267/receipt | 200 | 755 | 153ms | excluded-size
268 | /order/268/receipt | 200 | 755 | 223ms | excluded-size
269 | /order/269/receipt | 200 | 755 | 211ms | excluded-size
270 | /order/270/receipt | 200 | 755 | 191ms | excluded-size
271 | /order/271/receipt | 200 | 755 | 217ms | excluded-size
272 | /order/272/receipt | 200 | 755 | 201ms | excluded-size
273 | /order/273/receipt | 200 | 755 | 184ms | excluded-size
274 | /order/274/receipt | 200 | 755 | 209ms | excluded-size
275 | /order/275/receipt | 200 | 755 | 204ms | excluded-size
276 | /order/276/receipt | 200 | 755 | 211ms | excluded-size
277 | /order/277/receipt | 200 | 755 | 212ms | excluded-size
278 | /order/278/receipt | 200 | 755 | 195ms | excluded-size
279 | /order/279/receipt | 200 | 755 | 190ms | excluded-size
280 | /order/280/receipt | 200 | 755 | 209ms | excluded-size
281 | /order/281/receipt | 200 | 755 | 225ms | excluded-size
282 | /order/282/receipt | 200 | 755 | 197ms | excluded-size
283 | /order/283/receipt | 200 | 755 | 197ms | excluded-size
284 | /order/284/receipt | 200 | 755 | 202ms | excluded-size
285 | /order/285/receipt | 200 | 755 | 190ms | excluded-size
286 | /order/286/receipt | 200 | 755 | 167ms | excluded-size
287 | /order/287/receipt | 200 | 755 | 191ms | excluded-size
288 | /order/288/receipt | 200 | 755 | 170ms | excluded-size
289 | /order/289/receipt | 200 | 755 | 187ms | excluded-size
290 | /order/290/receipt | 200 | 755 | 191ms | excluded-size
291 | /order/291/receipt | 200 | 755 | 173ms | excluded-size
292 | /order/292/receipt | 200 | 755 | 181ms | excluded-size
293 | /order/293/receipt | 200 | 755 | 173ms | excluded-size
294 | /order/294/receipt | 200 | 755 | 173ms | excluded-size
295 | /order/295/receipt | 200 | 755 | 175ms | excluded-size
296 | /order/296/receipt | 200 | 755 | 181ms | excluded-size
297 | /order/297/receipt | 200 | 755 | 184ms | excluded-size
298 | /order/298/receipt | 200 | 755 | 195ms | excluded-size
299 | /order/299/receipt | 200 | 755 | 166ms | excluded-size
300 | /order/300/receipt | 200 | 755 | 164ms | excluded-size
301 | /order/301/receipt | 200 | 755 | 168ms | excluded-size
302 | /order/302/receipt | 200 | 755 | 146ms | excluded-size
303 | /order/303/receipt | 200 | 755 | 167ms | excluded-size
304 | /order/304/receipt | 200 | 755 | 163ms | excluded-size
305 | /order/305/receipt | 200 | 755 | 135ms | excluded-size
306 | /order/306/receipt | 200 | 755 | 149ms | excluded-size
307 | /order/307/receipt | 200 | 755 | 137ms | excluded-size
308 | /order/308/receipt | 200 | 755 | 141ms | excluded-size
309 | /order/309/receipt | 200 | 755 | 136ms | excluded-size
310 | /order/310/receipt | 200 | 755 | 139ms | excluded-size
311 | /order/311/receipt | 200 | 755 | 136ms | excluded-size
312 | /order/312/receipt | 200 | 755 | 149ms | excluded-size
313 | /order/313/receipt | 200 | 755 | 121ms | excluded-size
314 | /order/314/receipt | 200 | 755 | 133ms | excluded-size
315 | /order/315/receipt | 200 | 755 | 145ms | excluded-size
316 | /order/316/receipt | 200 | 755 | 141ms | excluded-size
317 | /order/317/receipt | 200 | 755 | 142ms | excluded-size
318 | /order/318/receipt | 200 | 755 | 142ms | excluded-size
319 | /order/319/receipt | 200 | 755 | 119ms | excluded-size
320 | /order/320/receipt | 200 | 755 | 143ms | excluded-size
321 | /order/321/receipt | 200 | 755 | 123ms | excluded-size
322 | /order/322/receipt | 200 | 755 | 130ms | excluded-size
323 | /order/323/receipt | 200 | 755 | 136ms | excluded-size
324 | /order/324/receipt | 200 | 755 | 125ms | excluded-size
325 | /order/325/receipt | 200 | 755 | 137ms | excluded-size
326 | /order/326/receipt | 200 | 755 | 125ms | excluded-size
327 | /order/327/receipt | 200 | 755 | 140ms | excluded-size
328 | /order/328/receipt | 200 | 755 | 146ms | excluded-size
329 | /order/329/receipt | 200 | 755 | 152ms | excluded-size
330 | /order/330/receipt | 200 | 755 | 138ms | excluded-size
331 | /order/331/receipt | 200 | 755 | 139ms | excluded-size
332 | /order/332/receipt | 200 | 755 | 148ms | excluded-size
333 | /order/333/receipt | 200 | 755 | 137ms | excluded-size
334 | /order/334/receipt | 200 | 755 | 173ms | excluded-size
335 | /order/335/receipt | 200 | 755 | 153ms | excluded-size
336 | /order/336/receipt | 200 | 755 | 146ms | excluded-size
337 | /order/337/receipt | 200 | 755 | 183ms | excluded-size
338 | /order/338/receipt | 200 | 755 | 142ms | excluded-size
339 | /order/339/receipt | 200 | 755 | 179ms | excluded-size
340 | /order/340/receipt | 200 | 755 | 176ms | excluded-size
341 | /order/341/receipt | 200 | 755 | 188ms | excluded-size
342 | /order/342/receipt | 200 | 755 | 228ms | excluded-size
343 | /order/343/receipt | 200 | 755 | 202ms | excluded-size
344 | /order/344/receipt | 200 | 755 | 203ms | excluded-size
345 | /order/345/receipt | 200 | 755 | 204ms | excluded-size
346 | /order/346/receipt | 200 | 755 | 211ms | excluded-size
347 | /order/347/receipt | 200 | 755 | 202ms | excluded-size
348 | /order/348/receipt | 200 | 755 | 199ms | excluded-size
349 | /order/349/receipt | 200 | 755 | 198ms | excluded-size
350 | /order/350/receipt | 200 | 755 | 197ms | excluded-size
351 | /order/351/receipt | 200 | 755 | 194ms | excluded-size
352 | /order/352/receipt | 200 | 755 | 201ms | excluded-size
353 | /order/353/receipt | 200 | 755 | 207ms | excluded-size
354 | /order/354/receipt | 200 | 755 | 199ms | excluded-size
355 | /order/355/receipt | 200 | 755 | 188ms | excluded-size
356 | /order/356/receipt | 200 | 755 | 204ms | excluded-size
357 | /order/357/receipt | 200 | 755 | 179ms | excluded-size
358 | /order/358/receipt | 200 | 755 | 171ms | excluded-size
359 | /order/359/receipt | 200 | 755 | 176ms | excluded-size
360 | /order/360/receipt | 200 | 755 | 172ms | excluded-size
361 | /order/361/receipt | 200 | 755 | 170ms | excluded-size
362 | /order/362/receipt | 200 | 755 | 169ms | excluded-size
363 | /order/363/receipt | 200 | 755 | 169ms | excluded-size
364 | /order/364/receipt | 200 | 755 | 169ms | excluded-size
365 | /order/365/receipt | 200 | 755 | 136ms | excluded-size
366 | /order/366/receipt | 200 | 755 | 151ms | excluded-size
367 | /order/367/receipt | 200 | 755 | 154ms | excluded-size
368 | /order/368/receipt | 200 | 755 | 154ms | excluded-size
369 | /order/369/receipt | 200 | 755 | 147ms | excluded-size
370 | /order/370/receipt | 200 | 755 | 150ms | excluded-size
371 | /order/371/receipt | 200 | 755 | 159ms | excluded-size
372 | /order/372/receipt | 200 | 755 | 158ms | excluded-size
373 | /order/373/receipt | 200 | 755 | 146ms | excluded-size
374 | /order/374/receipt | 200 | 755 | 149ms | excluded-size
375 | /order/375/receipt | 200 | 755 | 159ms | excluded-size
376 | /order/376/receipt | 200 | 755 | 147ms | excluded-size
377 | /order/377/receipt | 200 | 755 | 138ms | excluded-size
378 | /order/378/receipt | 200 | 755 | 137ms | excluded-size
379 | /order/379/receipt | 200 | 755 | 148ms | excluded-size
380 | /order/380/receipt | 200 | 755 | 148ms | excluded-size
381 | /order/381/receipt | 200 | 755 | 146ms | excluded-size
382 | /order/382/receipt | 200 | 755 | 154ms | excluded-size
383 | /order/383/receipt | 200 | 755 | 157ms | excluded-size
384 | /order/384/receipt | 200 | 755 | 151ms | excluded-size
385 | /order/385/receipt | 200 | 755 | 145ms | excluded-size
386 | /order/386/receipt | 200 | 755 | 152ms | excluded-size
387 | /order/387/receipt | 200 | 755 | 174ms | excluded-size
388 | /order/388/receipt | 200 | 755 | 186ms | excluded-size
389 | /order/389/receipt | 200 | 755 | 155ms | excluded-size
390 | /order/390/receipt | 200 | 755 | 142ms | excluded-size
391 | /order/391/receipt | 200 | 755 | 146ms | excluded-size
392 | /order/392/receipt | 200 | 755 | 131ms | excluded-size
393 | /order/393/receipt | 200 | 755 | 147ms | excluded-size
394 | /order/394/receipt | 200 | 755 | 160ms | excluded-size
395 | /order/395/receipt | 200 | 755 | 157ms | excluded-size
396 | /order/396/receipt | 200 | 755 | 148ms | excluded-size
397 | /order/397/receipt | 200 | 755 | 158ms | excluded-size
398 | /order/398/receipt | 200 | 755 | 146ms | excluded-size
399 | /order/399/receipt | 200 | 755 | 162ms | excluded-size
400 | /order/400/receipt | 200 | 755 | 140ms | excluded-size
401 | /order/401/receipt | 200 | 755 | 155ms | excluded-size
402 | /order/402/receipt | 200 | 755 | 145ms | excluded-size
403 | /order/403/receipt | 200 | 755 | 143ms | excluded-size
404 | /order/404/receipt | 200 | 755 | 148ms | excluded-size
405 | /order/405/receipt | 200 | 755 | 152ms | excluded-size
406 | /order/406/receipt | 200 | 755 | 160ms | excluded-size
407 | /order/407/receipt | 200 | 755 | 159ms | excluded-size
408 | /order/408/receipt | 200 | 755 | 161ms | excluded-size
409 | /order/409/receipt | 200 | 755 | 157ms | excluded-size
410 | /order/410/receipt | 200 | 755 | 169ms | excluded-size
411 | /order/411/receipt | 200 | 755 | 193ms | excluded-size
412 | /order/412/receipt | 200 | 755 | 160ms | excluded-size
413 | /order/413/receipt | 200 | 755 | 179ms | excluded-size
414 | /order/414/receipt | 200 | 755 | 191ms | excluded-size
415 | /order/415/receipt | 200 | 755 | 156ms | excluded-size
416 | /order/416/receipt | 200 | 755 | 178ms | excluded-size
417 | /order/417/receipt | 200 | 755 | 191ms | excluded-size
418 | /order/418/receipt | 200 | 755 | 176ms | excluded-size
419 | /order/419/receipt | 200 | 755 | 196ms | excluded-size
420 | /order/420/receipt | 200 | 755 | 186ms | excluded-size
421 | /order/421/receipt | 200 | 755 | 210ms | excluded-size
422 | /order/422/receipt | 200 | 755 | 207ms | excluded-size
423 | /order/423/receipt | 200 | 755 | 197ms | excluded-size
424 | /order/424/receipt | 200 | 755 | 193ms | excluded-size
425 | /order/425/receipt | 200 | 755 | 183ms | excluded-size
426 | /order/426/receipt | 200 | 755 | 200ms | excluded-size
427 | /order/427/receipt | 200 | 755 | 179ms | excluded-size
428 | /order/428/receipt | 200 | 755 | 207ms | excluded-size
429 | /order/429/receipt | 200 | 755 | 178ms | excluded-size
430 | /order/430/receipt | 200 | 755 | 164ms | excluded-size
431 | /order/431/receipt | 200 | 755 | 163ms | excluded-size
432 | /order/432/receipt | 200 | 755 | 185ms | excluded-size
433 | /order/433/receipt | 200 | 755 | 192ms | excluded-size
434 | /order/434/receipt | 200 | 755 | 160ms | excluded-size
435 | /order/435/receipt | 200 | 755 | 174ms | excluded-size
436 | /order/436/receipt | 200 | 755 | 173ms | excluded-size
437 | /order/437/receipt | 200 | 755 | 163ms | excluded-size
438 | /order/438/receipt | 200 | 755 | 192ms | excluded-size
439 | /order/439/receipt | 200 | 755 | 191ms | excluded-size
440 | /order/440/receipt | 200 | 755 | 192ms | excluded-size
441 | /order/441/receipt | 200 | 755 | 198ms | excluded-size
442 | /order/442/receipt | 200 | 755 | 189ms | excluded-size
443 | /order/443/receipt | 200 | 755 | 204ms | excluded-size
444 | /order/444/receipt | 200 | 755 | 214ms | excluded-size
445 | /order/445/receipt | 200 | 755 | 184ms | excluded-size
446 | /order/446/receipt | 200 | 755 | 184ms | excluded-size
447 | /order/447/receipt | 200 | 755 | 167ms | excluded-size
448 | /order/448/receipt | 200 | 755 | 172ms | excluded-size
449 | /order/449/receipt | 200 | 755 | 189ms | excluded-size
450 | /order/450/receipt | 200 | 755 | 186ms | excluded-size
451 | /order/451/receipt | 200 | 755 | 190ms | excluded-size
452 | /order/452/receipt | 200 | 755 | 192ms | excluded-size
453 | /order/453/receipt | 200 | 755 | 199ms | excluded-size
454 | /order/454/receipt | 200 | 755 | 181ms | excluded-size
455 | /order/455/receipt | 200 | 755 | 192ms | excluded-size
456 | /order/456/receipt | 200 | 755 | 200ms | excluded-size
457 | /order/457/receipt | 200 | 755 | 224ms | excluded-size
458 | /order/458/receipt | 200 | 755 | 165ms | excluded-size
459 | /order/459/receipt | 200 | 755 | 178ms | excluded-size
460 | /order/460/receipt | 200 | 755 | 172ms | excluded-size
461 | /order/461/receipt | 200 | 755 | 165ms | excluded-size
462 | /order/462/receipt | 200 | 755 | 177ms | excluded-size
463 | /order/463/receipt | 200 | 755 | 174ms | excluded-size
464 | /order/464/receipt | 200 | 755 | 160ms | excluded-size
465 | /order/465/receipt | 200 | 755 | 207ms | excluded-size
466 | /order/466/receipt | 200 | 755 | 200ms | excluded-size
467 | /order/467/receipt | 200 | 755 | 178ms | excluded-size
468 | /order/468/receipt | 200 | 755 | 155ms | excluded-size
469 | /order/469/receipt | 200 | 755 | 180ms | excluded-size
470 | /order/470/receipt | 200 | 755 | 192ms | excluded-size
471 | /order/471/receipt | 200 | 755 | 179ms | excluded-size
472 | /order/472/receipt | 200 | 755 | 199ms | excluded-size
473 | /order/473/receipt | 200 | 755 | 181ms | excluded-size
474 | /order/474/receipt | 200 | 755 | 186ms | excluded-size
475 | /order/475/receipt | 200 | 755 | 179ms | excluded-size
476 | /order/476/receipt | 200 | 755 | 200ms | excluded-size
477 | /order/477/receipt | 200 | 755 | 181ms | excluded-size
478 | /order/478/receipt | 200 | 755 | 181ms | excluded-size
479 | /order/479/receipt | 200 | 755 | 180ms | excluded-size
480 | /order/480/receipt | 200 | 755 | 173ms | excluded-size
481 | /order/481/receipt | 200 | 755 | 185ms | excluded-size
482 | /order/482/receipt | 200 | 755 | 175ms | excluded-size
483 | /order/483/receipt | 200 | 755 | 242ms | excluded-size
484 | /order/484/receipt | 200 | 755 | 171ms | excluded-size
485 | /order/485/receipt | 200 | 755 | 179ms | excluded-size
486 | /order/486/receipt | 200 | 755 | 218ms | excluded-size
487 | /order/487/receipt | 200 | 755 | 204ms | excluded-size
488 | /order/488/receipt | 200 | 755 | 194ms | excluded-size
489 | /order/489/receipt | 200 | 755 | 199ms | excluded-size
490 | /order/490/receipt | 200 | 755 | 201ms | excluded-size
491 | /order/491/receipt | 200 | 755 | 204ms | excluded-size
492 | /order/492/receipt | 200 | 755 | 191ms | excluded-size
493 | /order/493/receipt | 200 | 755 | 195ms | excluded-size
494 | /order/494/receipt | 200 | 755 | 176ms | excluded-size
495 | /order/495/receipt | 200 | 755 | 201ms | excluded-size
496 | /order/496/receipt | 200 | 755 | 184ms | excluded-size
497 | /order/497/receipt | 200 | 755 | 153ms | excluded-size
498 | /order/498/receipt | 200 | 755 | 162ms | excluded-size
499 | /order/499/receipt | 200 | 755 | 164ms | excluded-size
500 | /order/500/receipt | 200 | 755 | 167ms | excluded-size

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=500, errors=0, status=map[200:500]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/27_do_http_request_scan_ids_1_500/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/27_do_http_request_scan_ids_1_500/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/27_do_http_request_scan_ids_1_500/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/27_do_http_request_scan_ids_1_500/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/27_do_http_request_scan_ids_1_500/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/27_do_http_request_scan_ids_1_500/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/27_do_http_request_scan_ids_1_500/manifest.json)
