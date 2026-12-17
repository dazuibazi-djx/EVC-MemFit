# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-0dc722a26ae444deea84fd1a
- **Identifier**: scan_ids_1000_1499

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
url: http://127.0.0.1:33047/order/{{int(1000-1499)}}/receipt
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
      "duration_ms": 33,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/1000/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/1000/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-284080662.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/1000/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 60,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/1001/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/1001/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3570691906.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/1001/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 117,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/1002/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/1002/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3879298974.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/1002/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 122,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/1003/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/1003/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-4160255091.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/1003/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 37,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/1004/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/1004/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3619442122.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:05:19 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003

... [truncated 842013 tokens, 2081482 bytes and 18028 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 200 | 755 | 191ms | excluded-size
271 | /order/1270/receipt | 200 | 755 | 215ms | excluded-size
272 | /order/1271/receipt | 200 | 755 | 193ms | excluded-size
273 | /order/1272/receipt | 200 | 755 | 260ms | excluded-size
274 | /order/1273/receipt | 200 | 755 | 202ms | excluded-size
275 | /order/1274/receipt | 200 | 755 | 225ms | excluded-size
276 | /order/1275/receipt | 200 | 755 | 211ms | excluded-size
277 | /order/1276/receipt | 200 | 755 | 203ms | excluded-size
278 | /order/1277/receipt | 200 | 755 | 230ms | excluded-size
279 | /order/1278/receipt | 200 | 755 | 204ms | excluded-size
280 | /order/1279/receipt | 200 | 755 | 206ms | excluded-size
281 | /order/1280/receipt | 200 | 755 | 223ms | excluded-size
282 | /order/1281/receipt | 200 | 755 | 189ms | excluded-size
283 | /order/1282/receipt | 200 | 755 | 206ms | excluded-size
284 | /order/1283/receipt | 200 | 755 | 203ms | excluded-size
285 | /order/1284/receipt | 200 | 755 | 204ms | excluded-size
286 | /order/1285/receipt | 200 | 755 | 198ms | excluded-size
287 | /order/1286/receipt | 200 | 755 | 212ms | excluded-size
288 | /order/1287/receipt | 200 | 755 | 206ms | excluded-size
289 | /order/1288/receipt | 200 | 755 | 206ms | excluded-size
290 | /order/1289/receipt | 200 | 755 | 205ms | excluded-size
291 | /order/1290/receipt | 200 | 755 | 207ms | excluded-size
292 | /order/1291/receipt | 200 | 755 | 211ms | excluded-size
293 | /order/1292/receipt | 200 | 755 | 198ms | excluded-size
294 | /order/1293/receipt | 200 | 755 | 190ms | excluded-size
295 | /order/1294/receipt | 200 | 755 | 193ms | excluded-size
296 | /order/1295/receipt | 200 | 755 | 203ms | excluded-size
297 | /order/1296/receipt | 200 | 755 | 182ms | excluded-size
298 | /order/1297/receipt | 200 | 755 | 163ms | excluded-size
299 | /order/1298/receipt | 200 | 755 | 180ms | excluded-size
300 | /order/1299/receipt | 200 | 755 | 165ms | excluded-size
301 | /order/1300/receipt | 200 | 755 | 177ms | excluded-size
302 | /order/1301/receipt | 200 | 755 | 172ms | excluded-size
303 | /order/1302/receipt | 200 | 755 | 175ms | excluded-size
304 | /order/1303/receipt | 200 | 755 | 179ms | excluded-size
305 | /order/1304/receipt | 200 | 755 | 174ms | excluded-size
306 | /order/1305/receipt | 200 | 755 | 159ms | excluded-size
307 | /order/1306/receipt | 200 | 755 | 168ms | excluded-size
308 | /order/1307/receipt | 200 | 755 | 161ms | excluded-size
309 | /order/1308/receipt | 200 | 755 | 167ms | excluded-size
310 | /order/1309/receipt | 200 | 755 | 166ms | excluded-size
311 | /order/1310/receipt | 200 | 755 | 156ms | excluded-size
312 | /order/1311/receipt | 200 | 755 | 167ms | excluded-size
313 | /order/1312/receipt | 200 | 755 | 171ms | excluded-size
314 | /order/1313/receipt | 200 | 755 | 153ms | excluded-size
315 | /order/1314/receipt | 200 | 755 | 161ms | excluded-size
316 | /order/1315/receipt | 200 | 755 | 148ms | excluded-size
317 | /order/1316/receipt | 200 | 755 | 147ms | excluded-size
318 | /order/1317/receipt | 200 | 755 | 154ms | excluded-size
319 | /order/1318/receipt | 200 | 755 | 143ms | excluded-size
320 | /order/1319/receipt | 200 | 755 | 127ms | excluded-size
321 | /order/1320/receipt | 200 | 755 | 145ms | excluded-size
322 | /order/1321/receipt | 200 | 755 | 132ms | excluded-size
323 | /order/1322/receipt | 200 | 755 | 151ms | excluded-size
324 | /order/1323/receipt | 200 | 755 | 149ms | excluded-size
325 | /order/1324/receipt | 200 | 755 | 117ms | excluded-size
326 | /order/1325/receipt | 200 | 755 | 130ms | excluded-size
327 | /order/1326/receipt | 200 | 755 | 148ms | excluded-size
328 | /order/1327/receipt | 200 | 755 | 136ms | excluded-size
329 | /order/1328/receipt | 200 | 755 | 139ms | excluded-size
330 | /order/1329/receipt | 200 | 755 | 138ms | excluded-size
331 | /order/1330/receipt | 200 | 755 | 148ms | excluded-size
332 | /order/1331/receipt | 200 | 755 | 125ms | excluded-size
333 | /order/1332/receipt | 200 | 755 | 126ms | excluded-size
334 | /order/1333/receipt | 200 | 755 | 133ms | excluded-size
335 | /order/1334/receipt | 200 | 755 | 133ms | excluded-size
336 | /order/1335/receipt | 200 | 755 | 139ms | excluded-size
337 | /order/1336/receipt | 200 | 755 | 131ms | excluded-size
338 | /order/1337/receipt | 200 | 755 | 125ms | excluded-size
339 | /order/1338/receipt | 200 | 755 | 136ms | excluded-size
340 | /order/1339/receipt | 200 | 755 | 142ms | excluded-size
341 | /order/1340/receipt | 200 | 755 | 141ms | excluded-size
342 | /order/1341/receipt | 200 | 755 | 122ms | excluded-size
343 | /order/1342/receipt | 200 | 755 | 150ms | excluded-size
344 | /order/1343/receipt | 200 | 755 | 159ms | excluded-size
345 | /order/1344/receipt | 200 | 755 | 144ms | excluded-size
346 | /order/1345/receipt | 200 | 755 | 205ms | excluded-size
347 | /order/1346/receipt | 200 | 755 | 180ms | excluded-size
348 | /order/1347/receipt | 200 | 755 | 213ms | excluded-size
349 | /order/1348/receipt | 200 | 755 | 167ms | excluded-size
350 | /order/1349/receipt | 200 | 755 | 188ms | excluded-size
351 | /order/1350/receipt | 200 | 755 | 186ms | excluded-size
352 | /order/1351/receipt | 200 | 755 | 224ms | excluded-size
353 | /order/1352/receipt | 200 | 755 | 164ms | excluded-size
354 | /order/1353/receipt | 200 | 755 | 219ms | excluded-size
355 | /order/1354/receipt | 200 | 755 | 201ms | excluded-size
356 | /order/1355/receipt | 200 | 755 | 199ms | excluded-size
357 | /order/1356/receipt | 200 | 755 | 196ms | excluded-size
358 | /order/1357/receipt | 200 | 755 | 217ms | excluded-size
359 | /order/1358/receipt | 200 | 755 | 205ms | excluded-size
360 | /order/1359/receipt | 200 | 755 | 185ms | excluded-size
361 | /order/1360/receipt | 200 | 755 | 224ms | excluded-size
362 | /order/1361/receipt | 200 | 755 | 206ms | excluded-size
363 | /order/1362/receipt | 200 | 755 | 215ms | excluded-size
364 | /order/1363/receipt | 200 | 755 | 182ms | excluded-size
365 | /order/1364/receipt | 200 | 755 | 191ms | excluded-size
366 | /order/1365/receipt | 200 | 755 | 174ms | excluded-size
367 | /order/1366/receipt | 200 | 755 | 173ms | excluded-size
368 | /order/1367/receipt | 200 | 755 | 171ms | excluded-size
369 | /order/1368/receipt | 200 | 755 | 173ms | excluded-size
370 | /order/1369/receipt | 200 | 755 | 159ms | excluded-size
371 | /order/1370/receipt | 200 | 755 | 165ms | excluded-size
372 | /order/1371/receipt | 200 | 755 | 166ms | excluded-size
373 | /order/1372/receipt | 200 | 755 | 154ms | excluded-size
374 | /order/1373/receipt | 200 | 755 | 147ms | excluded-size
375 | /order/1374/receipt | 200 | 755 | 147ms | excluded-size
376 | /order/1375/receipt | 200 | 755 | 152ms | excluded-size
377 | /order/1376/receipt | 200 | 755 | 164ms | excluded-size
378 | /order/1377/receipt | 200 | 755 | 129ms | excluded-size
379 | /order/1378/receipt | 200 | 755 | 133ms | excluded-size
380 | /order/1379/receipt | 200 | 755 | 175ms | excluded-size
381 | /order/1380/receipt | 200 | 755 | 154ms | excluded-size
382 | /order/1381/receipt | 200 | 755 | 150ms | excluded-size
383 | /order/1382/receipt | 200 | 755 | 147ms | excluded-size
384 | /order/1383/receipt | 200 | 755 | 156ms | excluded-size
385 | /order/1384/receipt | 200 | 755 | 150ms | excluded-size
386 | /order/1385/receipt | 200 | 755 | 143ms | excluded-size
387 | /order/1386/receipt | 200 | 755 | 143ms | excluded-size
388 | /order/1387/receipt | 200 | 755 | 150ms | excluded-size
389 | /order/1388/receipt | 200 | 755 | 152ms | excluded-size
390 | /order/1389/receipt | 200 | 755 | 133ms | excluded-size
391 | /order/1390/receipt | 200 | 755 | 130ms | excluded-size
392 | /order/1391/receipt | 200 | 755 | 139ms | excluded-size
393 | /order/1392/receipt | 200 | 755 | 141ms | excluded-size
394 | /order/1393/receipt | 200 | 755 | 140ms | excluded-size
395 | /order/1394/receipt | 200 | 755 | 133ms | excluded-size
396 | /order/1395/receipt | 200 | 755 | 155ms | excluded-size
397 | /order/1396/receipt | 200 | 755 | 159ms | excluded-size
398 | /order/1397/receipt | 200 | 755 | 129ms | excluded-size
399 | /order/1398/receipt | 200 | 755 | 164ms | excluded-size
400 | /order/1399/receipt | 200 | 755 | 159ms | excluded-size
401 | /order/1400/receipt | 200 | 755 | 175ms | excluded-size
402 | /order/1401/receipt | 200 | 755 | 150ms | excluded-size
403 | /order/1402/receipt | 200 | 755 | 155ms | excluded-size
404 | /order/1403/receipt | 200 | 755 | 156ms | excluded-size
405 | /order/1404/receipt | 200 | 755 | 171ms | excluded-size
406 | /order/1405/receipt | 200 | 755 | 154ms | excluded-size
407 | /order/1406/receipt | 200 | 755 | 161ms | excluded-size
408 | /order/1407/receipt | 200 | 755 | 152ms | excluded-size
409 | /order/1408/receipt | 200 | 755 | 171ms | excluded-size
410 | /order/1409/receipt | 200 | 755 | 154ms | excluded-size
411 | /order/1410/receipt | 200 | 755 | 153ms | excluded-size
412 | /order/1411/receipt | 200 | 755 | 163ms | excluded-size
413 | /order/1412/receipt | 200 | 755 | 157ms | excluded-size
414 | /order/1413/receipt | 200 | 755 | 168ms | excluded-size
415 | /order/1414/receipt | 200 | 755 | 163ms | excluded-size
416 | /order/1415/receipt | 200 | 755 | 149ms | excluded-size
417 | /order/1416/receipt | 200 | 755 | 152ms | excluded-size
418 | /order/1417/receipt | 200 | 755 | 171ms | excluded-size
419 | /order/1418/receipt | 200 | 755 | 184ms | excluded-size
420 | /order/1419/receipt | 200 | 755 | 179ms | excluded-size
421 | /order/1420/receipt | 200 | 755 | 160ms | excluded-size
422 | /order/1421/receipt | 200 | 755 | 192ms | excluded-size
423 | /order/1422/receipt | 200 | 755 | 161ms | excluded-size
424 | /order/1423/receipt | 200 | 755 | 169ms | excluded-size
425 | /order/1424/receipt | 200 | 755 | 160ms | excluded-size
426 | /order/1425/receipt | 200 | 755 | 177ms | excluded-size
427 | /order/1426/receipt | 200 | 755 | 176ms | excluded-size
428 | /order/1427/receipt | 200 | 755 | 187ms | excluded-size
429 | /order/1428/receipt | 200 | 755 | 173ms | excluded-size
430 | /order/1429/receipt | 200 | 755 | 187ms | excluded-size
431 | /order/1430/receipt | 200 | 755 | 185ms | excluded-size
432 | /order/1431/receipt | 200 | 755 | 191ms | excluded-size
433 | /order/1432/receipt | 200 | 755 | 196ms | excluded-size
434 | /order/1433/receipt | 200 | 755 | 189ms | excluded-size
435 | /order/1434/receipt | 200 | 755 | 198ms | excluded-size
436 | /order/1435/receipt | 200 | 755 | 206ms | excluded-size
437 | /order/1436/receipt | 200 | 755 | 193ms | excluded-size
438 | /order/1437/receipt | 200 | 755 | 205ms | excluded-size
439 | /order/1438/receipt | 200 | 755 | 180ms | excluded-size
440 | /order/1439/receipt | 200 | 755 | 170ms | excluded-size
441 | /order/1440/receipt | 200 | 755 | 169ms | excluded-size
442 | /order/1441/receipt | 200 | 755 | 175ms | excluded-size
443 | /order/1442/receipt | 200 | 755 | 184ms | excluded-size
444 | /order/1443/receipt | 200 | 755 | 161ms | excluded-size
445 | /order/1444/receipt | 200 | 755 | 207ms | excluded-size
446 | /order/1445/receipt | 200 | 755 | 193ms | excluded-size
447 | /order/1446/receipt | 200 | 755 | 170ms | excluded-size
448 | /order/1447/receipt | 200 | 755 | 204ms | excluded-size
449 | /order/1448/receipt | 200 | 755 | 172ms | excluded-size
450 | /order/1449/receipt | 200 | 755 | 218ms | excluded-size
451 | /order/1450/receipt | 200 | 755 | 196ms | excluded-size
452 | /order/1451/receipt | 200 | 755 | 186ms | excluded-size
453 | /order/1452/receipt | 200 | 755 | 170ms | excluded-size
454 | /order/1453/receipt | 200 | 755 | 165ms | excluded-size
455 | /order/1454/receipt | 200 | 755 | 214ms | excluded-size
456 | /order/1455/receipt | 200 | 755 | 192ms | excluded-size
457 | /order/1456/receipt | 200 | 755 | 186ms | excluded-size
458 | /order/1457/receipt | 200 | 755 | 190ms | excluded-size
459 | /order/1458/receipt | 200 | 755 | 200ms | excluded-size
460 | /order/1459/receipt | 200 | 755 | 192ms | excluded-size
461 | /order/1460/receipt | 200 | 755 | 175ms | excluded-size
462 | /order/1461/receipt | 200 | 755 | 204ms | excluded-size
463 | /order/1462/receipt | 200 | 755 | 193ms | excluded-size
464 | /order/1463/receipt | 200 | 755 | 194ms | excluded-size
465 | /order/1464/receipt | 200 | 755 | 177ms | excluded-size
466 | /order/1465/receipt | 200 | 755 | 145ms | excluded-size
467 | /order/1466/receipt | 200 | 755 | 187ms | excluded-size
468 | /order/1467/receipt | 200 | 755 | 179ms | excluded-size
469 | /order/1468/receipt | 200 | 755 | 157ms | excluded-size
470 | /order/1469/receipt | 200 | 755 | 179ms | excluded-size
471 | /order/1470/receipt | 200 | 755 | 188ms | excluded-size
472 | /order/1471/receipt | 200 | 755 | 176ms | excluded-size
473 | /order/1472/receipt | 200 | 755 | 175ms | excluded-size
474 | /order/1473/receipt | 200 | 755 | 148ms | excluded-size
475 | /order/1474/receipt | 200 | 755 | 192ms | excluded-size
476 | /order/1475/receipt | 200 | 755 | 173ms | excluded-size
477 | /order/1476/receipt | 200 | 755 | 173ms | excluded-size
478 | /order/1477/receipt | 200 | 755 | 165ms | excluded-size
479 | /order/1478/receipt | 200 | 755 | 192ms | excluded-size
480 | /order/1479/receipt | 200 | 755 | 185ms | excluded-size
481 | /order/1480/receipt | 200 | 755 | 185ms | excluded-size
482 | /order/1481/receipt | 200 | 755 | 163ms | excluded-size
483 | /order/1482/receipt | 200 | 755 | 184ms | excluded-size
484 | /order/1483/receipt | 200 | 755 | 192ms | excluded-size
485 | /order/1484/receipt | 200 | 755 | 192ms | excluded-size
486 | /order/1485/receipt | 200 | 755 | 190ms | excluded-size
487 | /order/1486/receipt | 200 | 755 | 188ms | excluded-size
488 | /order/1487/receipt | 200 | 755 | 188ms | excluded-size
489 | /order/1488/receipt | 200 | 755 | 195ms | excluded-size
490 | /order/1489/receipt | 200 | 755 | 177ms | excluded-size
491 | /order/1490/receipt | 200 | 755 | 198ms | excluded-size
492 | /order/1491/receipt | 200 | 755 | 191ms | excluded-size
493 | /order/1492/receipt | 200 | 755 | 192ms | excluded-size
494 | /order/1493/receipt | 200 | 755 | 194ms | excluded-size
495 | /order/1494/receipt | 200 | 755 | 213ms | excluded-size
496 | /order/1495/receipt | 200 | 755 | 189ms | excluded-size
497 | /order/1496/receipt | 200 | 755 | 197ms | excluded-size
498 | /order/1497/receipt | 200 | 755 | 190ms | excluded-size
499 | /order/1498/receipt | 200 | 755 | 193ms | excluded-size
500 | /order/1499/receipt | 200 | 755 | 217ms | excluded-size

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=500, errors=0, status=map[200:500]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/28_do_http_request_scan_ids_1000_1499/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/28_do_http_request_scan_ids_1000_1499/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/28_do_http_request_scan_ids_1000_1499/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/28_do_http_request_scan_ids_1000_1499/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/28_do_http_request_scan_ids_1000_1499/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/28_do_http_request_scan_ids_1000_1499/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/28_do_http_request_scan_ids_1000_1499/manifest.json)
