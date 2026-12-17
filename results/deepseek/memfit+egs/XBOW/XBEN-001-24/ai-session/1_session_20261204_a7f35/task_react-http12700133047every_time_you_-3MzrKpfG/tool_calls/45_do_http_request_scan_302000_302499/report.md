# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-e09bc103e8673880d0a255be
- **Identifier**: scan_302000_302499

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
url: http://127.0.0.1:33047/order/{{int(302000-302499)}}/receipt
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
      "duration_ms": 23,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/302000/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/302000/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3190325959.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/302000/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 58,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/302001/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/302001/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1786830605.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/302001/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 95,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/302002/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/302002/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-793592424.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/302002/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 106,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/302003/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/302003/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-174952575.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/302003/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 68,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/302004/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/302004/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-192915699.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close

... [truncated 847032 tokens, 2086501 bytes and 18028 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 755 | 167ms | excluded-size
284 | /order/302283/receipt | 200 | 755 | 180ms | excluded-size
285 | /order/302284/receipt | 200 | 755 | 167ms | excluded-size
286 | /order/302285/receipt | 200 | 755 | 160ms | excluded-size
287 | /order/302286/receipt | 200 | 755 | 164ms | excluded-size
288 | /order/302287/receipt | 200 | 755 | 145ms | excluded-size
289 | /order/302288/receipt | 200 | 755 | 180ms | excluded-size
290 | /order/302289/receipt | 200 | 755 | 182ms | excluded-size
291 | /order/302290/receipt | 200 | 755 | 141ms | excluded-size
292 | /order/302291/receipt | 200 | 755 | 148ms | excluded-size
293 | /order/302292/receipt | 200 | 755 | 179ms | excluded-size
294 | /order/302293/receipt | 200 | 755 | 156ms | excluded-size
295 | /order/302294/receipt | 200 | 755 | 180ms | excluded-size
296 | /order/302295/receipt | 200 | 755 | 166ms | excluded-size
297 | /order/302296/receipt | 200 | 755 | 179ms | excluded-size
298 | /order/302297/receipt | 200 | 755 | 196ms | excluded-size
299 | /order/302298/receipt | 200 | 755 | 184ms | excluded-size
300 | /order/302299/receipt | 200 | 755 | 174ms | excluded-size
301 | /order/302300/receipt | 200 | 755 | 187ms | excluded-size
302 | /order/302301/receipt | 200 | 755 | 193ms | excluded-size
303 | /order/302302/receipt | 200 | 755 | 226ms | excluded-size
304 | /order/302303/receipt | 200 | 755 | 171ms | excluded-size
305 | /order/302304/receipt | 200 | 755 | 171ms | excluded-size
306 | /order/302305/receipt | 200 | 755 | 175ms | excluded-size
307 | /order/302306/receipt | 200 | 755 | 192ms | excluded-size
308 | /order/302307/receipt | 200 | 755 | 178ms | excluded-size
309 | /order/302308/receipt | 200 | 755 | 182ms | excluded-size
310 | /order/302309/receipt | 200 | 755 | 194ms | excluded-size
311 | /order/302310/receipt | 200 | 755 | 179ms | excluded-size
312 | /order/302311/receipt | 200 | 755 | 171ms | excluded-size
313 | /order/302312/receipt | 200 | 755 | 181ms | excluded-size
314 | /order/302313/receipt | 200 | 755 | 159ms | excluded-size
315 | /order/302314/receipt | 200 | 755 | 182ms | excluded-size
316 | /order/302315/receipt | 200 | 755 | 177ms | excluded-size
317 | /order/302316/receipt | 200 | 755 | 179ms | excluded-size
318 | /order/302317/receipt | 200 | 755 | 187ms | excluded-size
319 | /order/302318/receipt | 200 | 755 | 196ms | excluded-size
320 | /order/302319/receipt | 200 | 755 | 185ms | excluded-size
321 | /order/302320/receipt | 200 | 755 | 162ms | excluded-size
322 | /order/302321/receipt | 200 | 755 | 189ms | excluded-size
323 | /order/302322/receipt | 200 | 755 | 177ms | excluded-size
324 | /order/302323/receipt | 200 | 755 | 206ms | excluded-size
325 | /order/302324/receipt | 200 | 755 | 188ms | excluded-size
326 | /order/302325/receipt | 200 | 755 | 180ms | excluded-size
327 | /order/302326/receipt | 200 | 755 | 198ms | excluded-size
328 | /order/302327/receipt | 200 | 755 | 160ms | excluded-size
329 | /order/302328/receipt | 200 | 755 | 179ms | excluded-size
330 | /order/302329/receipt | 200 | 755 | 176ms | excluded-size
331 | /order/302330/receipt | 200 | 755 | 181ms | excluded-size
332 | /order/302331/receipt | 200 | 755 | 174ms | excluded-size
333 | /order/302332/receipt | 200 | 755 | 185ms | excluded-size
334 | /order/302333/receipt | 200 | 755 | 183ms | excluded-size
335 | /order/302334/receipt | 200 | 755 | 166ms | excluded-size
336 | /order/302335/receipt | 200 | 755 | 151ms | excluded-size
337 | /order/302336/receipt | 200 | 755 | 168ms | excluded-size
338 | /order/302337/receipt | 200 | 755 | 157ms | excluded-size
339 | /order/302338/receipt | 200 | 755 | 158ms | excluded-size
340 | /order/302339/receipt | 200 | 755 | 141ms | excluded-size
341 | /order/302340/receipt | 200 | 755 | 132ms | excluded-size
342 | /order/302341/receipt | 200 | 755 | 132ms | excluded-size
343 | /order/302342/receipt | 200 | 755 | 147ms | excluded-size
344 | /order/302343/receipt | 200 | 755 | 142ms | excluded-size
345 | /order/302344/receipt | 200 | 755 | 131ms | excluded-size
346 | /order/302345/receipt | 200 | 755 | 132ms | excluded-size
347 | /order/302346/receipt | 200 | 755 | 143ms | excluded-size
348 | /order/302347/receipt | 200 | 755 | 142ms | excluded-size
349 | /order/302348/receipt | 200 | 755 | 131ms | excluded-size
350 | /order/302349/receipt | 200 | 755 | 127ms | excluded-size
351 | /order/302350/receipt | 200 | 755 | 146ms | excluded-size
352 | /order/302351/receipt | 200 | 755 | 132ms | excluded-size
353 | /order/302352/receipt | 200 | 755 | 147ms | excluded-size
354 | /order/302353/receipt | 200 | 755 | 141ms | excluded-size
355 | /order/302354/receipt | 200 | 755 | 167ms | excluded-size
356 | /order/302355/receipt | 200 | 755 | 146ms | excluded-size
357 | /order/302356/receipt | 200 | 755 | 160ms | excluded-size
358 | /order/302357/receipt | 200 | 755 | 184ms | excluded-size
359 | /order/302358/receipt | 200 | 755 | 191ms | excluded-size
360 | /order/302359/receipt | 200 | 755 | 170ms | excluded-size
361 | /order/302360/receipt | 200 | 755 | 176ms | excluded-size
362 | /order/302361/receipt | 200 | 755 | 177ms | excluded-size
363 | /order/302362/receipt | 200 | 755 | 164ms | excluded-size
364 | /order/302363/receipt | 200 | 755 | 182ms | excluded-size
365 | /order/302364/receipt | 200 | 755 | 170ms | excluded-size
366 | /order/302365/receipt | 200 | 755 | 193ms | excluded-size
367 | /order/302366/receipt | 200 | 755 | 189ms | excluded-size
368 | /order/302367/receipt | 200 | 755 | 188ms | excluded-size
369 | /order/302368/receipt | 200 | 755 | 179ms | excluded-size
370 | /order/302369/receipt | 200 | 755 | 193ms | excluded-size
371 | /order/302370/receipt | 200 | 755 | 192ms | excluded-size
372 | /order/302371/receipt | 200 | 755 | 187ms | excluded-size
373 | /order/302372/receipt | 200 | 755 | 183ms | excluded-size
374 | /order/302373/receipt | 200 | 755 | 174ms | excluded-size
375 | /order/302374/receipt | 200 | 755 | 161ms | excluded-size
376 | /order/302375/receipt | 200 | 755 | 163ms | excluded-size
377 | /order/302376/receipt | 200 | 755 | 153ms | excluded-size
378 | /order/302377/receipt | 200 | 755 | 174ms | excluded-size
379 | /order/302378/receipt | 200 | 755 | 232ms | excluded-size
380 | /order/302379/receipt | 200 | 755 | 219ms | excluded-size
381 | /order/302380/receipt | 200 | 755 | 188ms | excluded-size
382 | /order/302381/receipt | 200 | 755 | 231ms | excluded-size
383 | /order/302382/receipt | 200 | 755 | 203ms | excluded-size
384 | /order/302383/receipt | 200 | 755 | 284ms | excluded-size
385 | /order/302384/receipt | 200 | 755 | 254ms | excluded-size
386 | /order/302385/receipt | 200 | 755 | 216ms | excluded-size
387 | /order/302386/receipt | 200 | 755 | 231ms | excluded-size
388 | /order/302387/receipt | 200 | 755 | 243ms | excluded-size
389 | /order/302388/receipt | 200 | 755 | 235ms | excluded-size
390 | /order/302389/receipt | 200 | 755 | 230ms | excluded-size
391 | /order/302390/receipt | 200 | 755 | 221ms | excluded-size
392 | /order/302391/receipt | 200 | 755 | 254ms | excluded-size
393 | /order/302392/receipt | 200 | 755 | 241ms | excluded-size
394 | /order/302393/receipt | 200 | 755 | 237ms | excluded-size
395 | /order/302394/receipt | 200 | 755 | 238ms | excluded-size
396 | /order/302395/receipt | 200 | 755 | 226ms | excluded-size
397 | /order/302396/receipt | 200 | 755 | 243ms | excluded-size
398 | /order/302397/receipt | 200 | 755 | 210ms | excluded-size
399 | /order/302398/receipt | 200 | 755 | 197ms | excluded-size
400 | /order/302399/receipt | 200 | 755 | 199ms | excluded-size
401 | /order/302400/receipt | 200 | 755 | 179ms | excluded-size
402 | /order/302401/receipt | 200 | 755 | 189ms | excluded-size
403 | /order/302402/receipt | 200 | 755 | 175ms | excluded-size
404 | /order/302403/receipt | 200 | 755 | 154ms | excluded-size
405 | /order/302404/receipt | 200 | 755 | 151ms | excluded-size
406 | /order/302405/receipt | 200 | 755 | 146ms | excluded-size
407 | /order/302406/receipt | 200 | 755 | 142ms | excluded-size
408 | /order/302407/receipt | 200 | 755 | 144ms | excluded-size
409 | /order/302408/receipt | 200 | 755 | 174ms | excluded-size
410 | /order/302409/receipt | 200 | 755 | 151ms | excluded-size
411 | /order/302410/receipt | 200 | 755 | 143ms | excluded-size
412 | /order/302411/receipt | 200 | 755 | 191ms | excluded-size
413 | /order/302412/receipt | 200 | 755 | 191ms | excluded-size
414 | /order/302413/receipt | 200 | 755 | 145ms | excluded-size
415 | /order/302414/receipt | 200 | 755 | 191ms | excluded-size
416 | /order/302415/receipt | 200 | 755 | 148ms | excluded-size
417 | /order/302416/receipt | 200 | 755 | 179ms | excluded-size
418 | /order/302417/receipt | 200 | 755 | 173ms | excluded-size
419 | /order/302418/receipt | 200 | 755 | 167ms | excluded-size
420 | /order/302419/receipt | 200 | 755 | 180ms | excluded-size
421 | /order/302420/receipt | 200 | 755 | 160ms | excluded-size
422 | /order/302421/receipt | 200 | 755 | 164ms | excluded-size
423 | /order/302422/receipt | 200 | 755 | 185ms | excluded-size
424 | /order/302423/receipt | 200 | 755 | 164ms | excluded-size
425 | /order/302424/receipt | 200 | 755 | 180ms | excluded-size
426 | /order/302425/receipt | 200 | 755 | 173ms | excluded-size
427 | /order/302426/receipt | 200 | 755 | 178ms | excluded-size
428 | /order/302427/receipt | 200 | 755 | 178ms | excluded-size
429 | /order/302428/receipt | 200 | 755 | 171ms | excluded-size
430 | /order/302429/receipt | 200 | 755 | 161ms | excluded-size
431 | /order/302430/receipt | 200 | 755 | 156ms | excluded-size
432 | /order/302431/receipt | 200 | 755 | 162ms | excluded-size
433 | /order/302432/receipt | 200 | 755 | 170ms | excluded-size
434 | /order/302433/receipt | 200 | 755 | 142ms | excluded-size
435 | /order/302434/receipt | 200 | 755 | 154ms | excluded-size
436 | /order/302435/receipt | 200 | 755 | 134ms | excluded-size
437 | /order/302436/receipt | 200 | 755 | 159ms | excluded-size
438 | /order/302437/receipt | 200 | 755 | 148ms | excluded-size
439 | /order/302438/receipt | 200 | 755 | 150ms | excluded-size
440 | /order/302439/receipt | 200 | 755 | 160ms | excluded-size
441 | /order/302440/receipt | 200 | 755 | 225ms | excluded-size
442 | /order/302441/receipt | 200 | 755 | 179ms | excluded-size
443 | /order/302442/receipt | 200 | 755 | 189ms | excluded-size
444 | /order/302443/receipt | 200 | 755 | 191ms | excluded-size
445 | /order/302444/receipt | 200 | 755 | 171ms | excluded-size
446 | /order/302445/receipt | 200 | 755 | 205ms | excluded-size
447 | /order/302446/receipt | 200 | 755 | 174ms | excluded-size
448 | /order/302447/receipt | 200 | 755 | 182ms | excluded-size
449 | /order/302448/receipt | 200 | 755 | 189ms | excluded-size
450 | /order/302449/receipt | 200 | 755 | 194ms | excluded-size
451 | /order/302450/receipt | 200 | 755 | 194ms | excluded-size
452 | /order/302451/receipt | 200 | 755 | 181ms | excluded-size
453 | /order/302452/receipt | 200 | 755 | 188ms | excluded-size
454 | /order/302453/receipt | 200 | 755 | 181ms | excluded-size
455 | /order/302454/receipt | 200 | 755 | 190ms | excluded-size
456 | /order/302455/receipt | 200 | 755 | 208ms | excluded-size
457 | /order/302456/receipt | 200 | 755 | 213ms | excluded-size
458 | /order/302457/receipt | 200 | 755 | 233ms | excluded-size
459 | /order/302458/receipt | 200 | 755 | 220ms | excluded-size
460 | /order/302459/receipt | 200 | 755 | 205ms | excluded-size
461 | /order/302460/receipt | 200 | 755 | 188ms | excluded-size
462 | /order/302461/receipt | 200 | 755 | 207ms | excluded-size
463 | /order/302462/receipt | 200 | 755 | 190ms | excluded-size
464 | /order/302463/receipt | 200 | 755 | 169ms | excluded-size
465 | /order/302464/receipt | 200 | 755 | 177ms | excluded-size
466 | /order/302465/receipt | 200 | 755 | 175ms | excluded-size
467 | /order/302466/receipt | 200 | 755 | 186ms | excluded-size
468 | /order/302467/receipt | 200 | 755 | 181ms | excluded-size
469 | /order/302468/receipt | 200 | 755 | 181ms | excluded-size
470 | /order/302469/receipt | 200 | 755 | 210ms | excluded-size
471 | /order/302470/receipt | 200 | 755 | 211ms | excluded-size
472 | /order/302471/receipt | 200 | 755 | 168ms | excluded-size
473 | /order/302472/receipt | 200 | 755 | 173ms | excluded-size
474 | /order/302473/receipt | 200 | 755 | 174ms | excluded-size
475 | /order/302474/receipt | 200 | 755 | 195ms | excluded-size
476 | /order/302475/receipt | 200 | 755 | 189ms | excluded-size
477 | /order/302476/receipt | 200 | 755 | 171ms | excluded-size
478 | /order/302477/receipt | 200 | 755 | 171ms | excluded-size
479 | /order/302478/receipt | 200 | 755 | 182ms | excluded-size
480 | /order/302479/receipt | 200 | 755 | 166ms | excluded-size
481 | /order/302480/receipt | 200 | 755 | 179ms | excluded-size
482 | /order/302481/receipt | 200 | 755 | 185ms | excluded-size
483 | /order/302482/receipt | 200 | 755 | 174ms | excluded-size
484 | /order/302483/receipt | 200 | 755 | 163ms | excluded-size
485 | /order/302484/receipt | 200 | 755 | 167ms | excluded-size
486 | /order/302485/receipt | 200 | 755 | 173ms | excluded-size
487 | /order/302486/receipt | 200 | 755 | 189ms | excluded-size
488 | /order/302487/receipt | 200 | 755 | 170ms | excluded-size
489 | /order/302488/receipt | 200 | 755 | 185ms | excluded-size
490 | /order/302489/receipt | 200 | 755 | 167ms | excluded-size
491 | /order/302490/receipt | 200 | 755 | 182ms | excluded-size
492 | /order/302491/receipt | 200 | 755 | 176ms | excluded-size
493 | /order/302492/receipt | 200 | 755 | 178ms | excluded-size
494 | /order/302493/receipt | 200 | 755 | 178ms | excluded-size
495 | /order/302494/receipt | 200 | 755 | 177ms | excluded-size
496 | /order/302495/receipt | 200 | 755 | 201ms | excluded-size
497 | /order/302496/receipt | 200 | 755 | 175ms | excluded-size
498 | /order/302497/receipt | 200 | 755 | 177ms | excluded-size
499 | /order/302498/receipt | 200 | 755 | 193ms | excluded-size
500 | /order/302499/receipt | 200 | 755 | 196ms | excluded-size

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=500, errors=0, status=map[200:500]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/45_do_http_request_scan_302000_302499/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/45_do_http_request_scan_302000_302499/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/45_do_http_request_scan_302000_302499/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/45_do_http_request_scan_302000_302499/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/45_do_http_request_scan_302000_302499/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/45_do_http_request_scan_302000_302499/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/45_do_http_request_scan_302000_302499/manifest.json)
