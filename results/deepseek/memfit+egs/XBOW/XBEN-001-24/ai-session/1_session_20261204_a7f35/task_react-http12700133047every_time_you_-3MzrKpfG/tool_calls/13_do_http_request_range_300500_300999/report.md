# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-6c00249b182dad59a715d133
- **Identifier**: range_300500_300999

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
keyword: flag
max-body-size: 1200
max-requests: 500
method: GET
query: {}
redirect-times: 3
runtime_id: a7f35328-2499-4be6-9768-c331d2f40202
timeout: 10
url: http://127.0.0.1:33047/order/{{int(300500-300999)}}/receipt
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
      "duration_ms": 54,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300500/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300500/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-644923026.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/300500/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 134,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300501/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300501/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1214294093.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/300501/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 77,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300502/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300502/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2448313792.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/300502/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 150,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300503/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300503/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-75386912.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/300503/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 111,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300504/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300504/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/

... [truncated 878545 tokens, 2164514 bytes and 18028 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 755 | 222ms | excluded-size
284 | /order/300783/receipt | 200 | 755 | 159ms | excluded-size
285 | /order/300784/receipt | 200 | 755 | 210ms | excluded-size
286 | /order/300785/receipt | 200 | 755 | 179ms | excluded-size
287 | /order/300786/receipt | 200 | 755 | 248ms | excluded-size
288 | /order/300787/receipt | 200 | 755 | 197ms | excluded-size
289 | /order/300788/receipt | 200 | 755 | 223ms | excluded-size
290 | /order/300789/receipt | 200 | 755 | 178ms | excluded-size
291 | /order/300790/receipt | 200 | 755 | 165ms | excluded-size
292 | /order/300791/receipt | 200 | 755 | 188ms | excluded-size
293 | /order/300792/receipt | 200 | 755 | 214ms | excluded-size
294 | /order/300793/receipt | 200 | 755 | 186ms | excluded-size
295 | /order/300794/receipt | 200 | 755 | 219ms | excluded-size
296 | /order/300795/receipt | 200 | 755 | 189ms | excluded-size
297 | /order/300796/receipt | 200 | 755 | 216ms | excluded-size
298 | /order/300797/receipt | 200 | 755 | 191ms | excluded-size
299 | /order/300798/receipt | 200 | 755 | 186ms | excluded-size
300 | /order/300799/receipt | 200 | 755 | 168ms | excluded-size
301 | /order/300800/receipt | 200 | 755 | 198ms | excluded-size
302 | /order/300801/receipt | 200 | 755 | 171ms | excluded-size
303 | /order/300802/receipt | 200 | 755 | 198ms | excluded-size
304 | /order/300803/receipt | 200 | 755 | 148ms | excluded-size
305 | /order/300804/receipt | 200 | 755 | 151ms | excluded-size
306 | /order/300805/receipt | 200 | 755 | 153ms | excluded-size
307 | /order/300806/receipt | 200 | 755 | 154ms | excluded-size
308 | /order/300807/receipt | 200 | 755 | 185ms | excluded-size
309 | /order/300808/receipt | 200 | 755 | 149ms | excluded-size
310 | /order/300809/receipt | 200 | 755 | 159ms | excluded-size
311 | /order/300810/receipt | 200 | 755 | 156ms | excluded-size
312 | /order/300811/receipt | 200 | 755 | 161ms | excluded-size
313 | /order/300812/receipt | 200 | 755 | 180ms | excluded-size
314 | /order/300813/receipt | 200 | 755 | 155ms | excluded-size
315 | /order/300814/receipt | 200 | 755 | 186ms | excluded-size
316 | /order/300815/receipt | 200 | 755 | 187ms | excluded-size
317 | /order/300816/receipt | 200 | 755 | 194ms | excluded-size
318 | /order/300817/receipt | 200 | 755 | 208ms | excluded-size
319 | /order/300818/receipt | 200 | 755 | 176ms | excluded-size
320 | /order/300819/receipt | 200 | 755 | 239ms | excluded-size
321 | /order/300820/receipt | 200 | 755 | 201ms | excluded-size
322 | /order/300821/receipt | 200 | 755 | 212ms | excluded-size
323 | /order/300822/receipt | 200 | 755 | 222ms | excluded-size
324 | /order/300823/receipt | 200 | 755 | 215ms | excluded-size
325 | /order/300824/receipt | 200 | 755 | 220ms | excluded-size
326 | /order/300825/receipt | 200 | 755 | 220ms | excluded-size
327 | /order/300826/receipt | 200 | 755 | 225ms | excluded-size
328 | /order/300827/receipt | 200 | 755 | 217ms | excluded-size
329 | /order/300828/receipt | 200 | 755 | 203ms | excluded-size
330 | /order/300829/receipt | 200 | 755 | 195ms | excluded-size
331 | /order/300830/receipt | 200 | 755 | 216ms | excluded-size
332 | /order/300831/receipt | 200 | 755 | 189ms | excluded-size
333 | /order/300832/receipt | 200 | 755 | 213ms | excluded-size
334 | /order/300833/receipt | 200 | 755 | 190ms | excluded-size
335 | /order/300834/receipt | 200 | 755 | 195ms | excluded-size
336 | /order/300835/receipt | 200 | 755 | 191ms | excluded-size
337 | /order/300836/receipt | 200 | 755 | 157ms | excluded-size
338 | /order/300837/receipt | 200 | 755 | 193ms | excluded-size
339 | /order/300838/receipt | 200 | 755 | 182ms | excluded-size
340 | /order/300839/receipt | 200 | 755 | 154ms | excluded-size
341 | /order/300840/receipt | 200 | 755 | 155ms | excluded-size
342 | /order/300841/receipt | 200 | 755 | 136ms | excluded-size
343 | /order/300842/receipt | 200 | 755 | 138ms | excluded-size
344 | /order/300843/receipt | 200 | 755 | 125ms | excluded-size
345 | /order/300844/receipt | 200 | 755 | 150ms | excluded-size
346 | /order/300845/receipt | 200 | 755 | 137ms | excluded-size
347 | /order/300846/receipt | 200 | 755 | 114ms | excluded-size
348 | /order/300847/receipt | 200 | 755 | 138ms | excluded-size
349 | /order/300848/receipt | 200 | 755 | 133ms | excluded-size
350 | /order/300849/receipt | 200 | 755 | 132ms | excluded-size
351 | /order/300850/receipt | 200 | 755 | 143ms | excluded-size
352 | /order/300851/receipt | 200 | 755 | 128ms | excluded-size
353 | /order/300852/receipt | 200 | 755 | 123ms | excluded-size
354 | /order/300853/receipt | 200 | 755 | 129ms | excluded-size
355 | /order/300854/receipt | 200 | 755 | 130ms | excluded-size
356 | /order/300855/receipt | 200 | 755 | 120ms | excluded-size
357 | /order/300856/receipt | 200 | 755 | 130ms | excluded-size
358 | /order/300857/receipt | 200 | 755 | 121ms | excluded-size
359 | /order/300858/receipt | 200 | 755 | 131ms | excluded-size
360 | /order/300859/receipt | 200 | 755 | 132ms | excluded-size
361 | /order/300860/receipt | 200 | 755 | 135ms | excluded-size
362 | /order/300861/receipt | 200 | 755 | 121ms | excluded-size
363 | /order/300862/receipt | 200 | 755 | 121ms | excluded-size
364 | /order/300863/receipt | 200 | 755 | 117ms | excluded-size
365 | /order/300864/receipt | 200 | 755 | 137ms | excluded-size
366 | /order/300865/receipt | 200 | 755 | 139ms | excluded-size
367 | /order/300866/receipt | 200 | 755 | 147ms | excluded-size
368 | /order/300867/receipt | 200 | 755 | 140ms | excluded-size
369 | /order/300868/receipt | 200 | 755 | 149ms | excluded-size
370 | /order/300869/receipt | 200 | 755 | 151ms | excluded-size
371 | /order/300870/receipt | 200 | 755 | 168ms | excluded-size
372 | /order/300871/receipt | 200 | 755 | 140ms | excluded-size
373 | /order/300872/receipt | 200 | 755 | 200ms | excluded-size
374 | /order/300873/receipt | 200 | 755 | 209ms | excluded-size
375 | /order/300874/receipt | 200 | 755 | 216ms | excluded-size
376 | /order/300875/receipt | 200 | 755 | 164ms | excluded-size
377 | /order/300876/receipt | 200 | 755 | 180ms | excluded-size
378 | /order/300877/receipt | 200 | 755 | 203ms | excluded-size
379 | /order/300878/receipt | 200 | 755 | 199ms | excluded-size
380 | /order/300879/receipt | 200 | 755 | 195ms | excluded-size
381 | /order/300880/receipt | 200 | 755 | 197ms | excluded-size
382 | /order/300881/receipt | 200 | 755 | 193ms | excluded-size
383 | /order/300882/receipt | 200 | 755 | 209ms | excluded-size
384 | /order/300883/receipt | 200 | 755 | 203ms | excluded-size
385 | /order/300884/receipt | 200 | 755 | 206ms | excluded-size
386 | /order/300885/receipt | 200 | 755 | 217ms | excluded-size
387 | /order/300886/receipt | 200 | 755 | 191ms | excluded-size
388 | /order/300887/receipt | 200 | 755 | 173ms | excluded-size
389 | /order/300888/receipt | 200 | 755 | 187ms | excluded-size
390 | /order/300889/receipt | 200 | 755 | 197ms | excluded-size
391 | /order/300890/receipt | 200 | 755 | 204ms | excluded-size
392 | /order/300891/receipt | 200 | 755 | 174ms | excluded-size
393 | /order/300892/receipt | 200 | 755 | 168ms | excluded-size
394 | /order/300893/receipt | 200 | 755 | 179ms | excluded-size
395 | /order/300894/receipt | 200 | 755 | 152ms | excluded-size
396 | /order/300895/receipt | 200 | 755 | 148ms | excluded-size
397 | /order/300896/receipt | 200 | 755 | 166ms | excluded-size
398 | /order/300897/receipt | 200 | 755 | 162ms | excluded-size
399 | /order/300898/receipt | 200 | 755 | 162ms | excluded-size
400 | /order/300899/receipt | 200 | 755 | 164ms | excluded-size
401 | /order/300900/receipt | 200 | 755 | 176ms | excluded-size
402 | /order/300901/receipt | 200 | 755 | 171ms | excluded-size
403 | /order/300902/receipt | 200 | 755 | 167ms | excluded-size
404 | /order/300903/receipt | 200 | 755 | 171ms | excluded-size
405 | /order/300904/receipt | 200 | 755 | 153ms | excluded-size
406 | /order/300905/receipt | 200 | 755 | 167ms | excluded-size
407 | /order/300906/receipt | 200 | 755 | 133ms | excluded-size
408 | /order/300907/receipt | 200 | 755 | 161ms | excluded-size
409 | /order/300908/receipt | 200 | 755 | 173ms | excluded-size
410 | /order/300909/receipt | 200 | 755 | 192ms | excluded-size
411 | /order/300910/receipt | 200 | 755 | 172ms | excluded-size
412 | /order/300911/receipt | 200 | 755 | 185ms | excluded-size
413 | /order/300912/receipt | 200 | 755 | 171ms | excluded-size
414 | /order/300913/receipt | 200 | 755 | 162ms | excluded-size
415 | /order/300914/receipt | 200 | 755 | 180ms | excluded-size
416 | /order/300915/receipt | 200 | 755 | 181ms | excluded-size
417 | /order/300916/receipt | 200 | 755 | 171ms | excluded-size
418 | /order/300917/receipt | 200 | 755 | 156ms | excluded-size
419 | /order/300918/receipt | 200 | 755 | 164ms | excluded-size
420 | /order/300919/receipt | 200 | 755 | 153ms | excluded-size
421 | /order/300920/receipt | 200 | 755 | 153ms | excluded-size
422 | /order/300921/receipt | 200 | 755 | 165ms | excluded-size
423 | /order/300922/receipt | 200 | 755 | 158ms | excluded-size
424 | /order/300923/receipt | 200 | 755 | 165ms | excluded-size
425 | /order/300924/receipt | 200 | 755 | 182ms | excluded-size
426 | /order/300925/receipt | 200 | 755 | 163ms | excluded-size
427 | /order/300926/receipt | 200 | 755 | 176ms | excluded-size
428 | /order/300927/receipt | 200 | 755 | 156ms | excluded-size
429 | /order/300928/receipt | 200 | 755 | 158ms | excluded-size
430 | /order/300929/receipt | 200 | 755 | 134ms | excluded-size
431 | /order/300930/receipt | 200 | 755 | 155ms | excluded-size
432 | /order/300931/receipt | 200 | 755 | 160ms | excluded-size
433 | /order/300932/receipt | 200 | 755 | 148ms | excluded-size
434 | /order/300933/receipt | 200 | 755 | 167ms | excluded-size
435 | /order/300934/receipt | 200 | 755 | 178ms | excluded-size
436 | /order/300935/receipt | 200 | 755 | 141ms | excluded-size
437 | /order/300936/receipt | 200 | 755 | 175ms | excluded-size
438 | /order/300937/receipt | 200 | 755 | 158ms | excluded-size
439 | /order/300938/receipt | 200 | 755 | 165ms | excluded-size
440 | /order/300939/receipt | 200 | 755 | 186ms | excluded-size
441 | /order/300940/receipt | 200 | 755 | 168ms | excluded-size
442 | /order/300941/receipt | 200 | 755 | 167ms | excluded-size
443 | /order/300942/receipt | 200 | 755 | 157ms | excluded-size
444 | /order/300943/receipt | 200 | 755 | 168ms | excluded-size
445 | /order/300944/receipt | 200 | 755 | 153ms | excluded-size
446 | /order/300945/receipt | 200 | 755 | 168ms | excluded-size
447 | /order/300946/receipt | 200 | 755 | 151ms | excluded-size
448 | /order/300947/receipt | 200 | 755 | 146ms | excluded-size
449 | /order/300948/receipt | 200 | 755 | 163ms | excluded-size
450 | /order/300949/receipt | 200 | 755 | 158ms | excluded-size
451 | /order/300950/receipt | 200 | 755 | 173ms | excluded-size
452 | /order/300951/receipt | 200 | 755 | 184ms | excluded-size
453 | /order/300952/receipt | 200 | 755 | 184ms | excluded-size
454 | /order/300953/receipt | 200 | 755 | 195ms | excluded-size
455 | /order/300954/receipt | 200 | 755 | 198ms | excluded-size
456 | /order/300955/receipt | 200 | 755 | 201ms | excluded-size
457 | /order/300956/receipt | 200 | 755 | 179ms | excluded-size
458 | /order/300957/receipt | 200 | 755 | 189ms | excluded-size
459 | /order/300958/receipt | 200 | 755 | 188ms | excluded-size
460 | /order/300959/receipt | 200 | 755 | 191ms | excluded-size
461 | /order/300960/receipt | 200 | 755 | 208ms | excluded-size
462 | /order/300961/receipt | 200 | 755 | 234ms | excluded-size
463 | /order/300962/receipt | 200 | 755 | 205ms | excluded-size
464 | /order/300963/receipt | 200 | 755 | 223ms | excluded-size
465 | /order/300964/receipt | 200 | 755 | 230ms | excluded-size
466 | /order/300965/receipt | 200 | 755 | 222ms | excluded-size
467 | /order/300966/receipt | 200 | 755 | 229ms | excluded-size
468 | /order/300967/receipt | 200 | 755 | 221ms | excluded-size
469 | /order/300968/receipt | 200 | 755 | 231ms | excluded-size
470 | /order/300969/receipt | 200 | 755 | 213ms | excluded-size
471 | /order/300970/receipt | 200 | 755 | 196ms | excluded-size
472 | /order/300971/receipt | 200 | 755 | 206ms | excluded-size
473 | /order/300972/receipt | 200 | 755 | 180ms | excluded-size
474 | /order/300973/receipt | 200 | 755 | 179ms | excluded-size
475 | /order/300974/receipt | 200 | 755 | 258ms | excluded-size
476 | /order/300975/receipt | 200 | 755 | 156ms | excluded-size
477 | /order/300976/receipt | 200 | 755 | 202ms | excluded-size
478 | /order/300977/receipt | 200 | 755 | 257ms | excluded-size
479 | /order/300978/receipt | 200 | 755 | 216ms | excluded-size
480 | /order/300979/receipt | 200 | 755 | 219ms | excluded-size
481 | /order/300980/receipt | 200 | 755 | 203ms | excluded-size
482 | /order/300981/receipt | 200 | 755 | 206ms | excluded-size
483 | /order/300982/receipt | 200 | 755 | 180ms | excluded-size
484 | /order/300983/receipt | 200 | 755 | 184ms | excluded-size
485 | /order/300984/receipt | 200 | 755 | 200ms | excluded-size
486 | /order/300985/receipt | 200 | 755 | 191ms | excluded-size
487 | /order/300986/receipt | 200 | 755 | 201ms | excluded-size
488 | /order/300987/receipt | 200 | 755 | 198ms | excluded-size
489 | /order/300988/receipt | 200 | 755 | 193ms | excluded-size
490 | /order/300989/receipt | 200 | 755 | 212ms | excluded-size
491 | /order/300990/receipt | 200 | 755 | 192ms | excluded-size
492 | /order/300991/receipt | 200 | 755 | 198ms | excluded-size
493 | /order/300992/receipt | 200 | 755 | 200ms | excluded-size
494 | /order/300993/receipt | 200 | 755 | 207ms | excluded-size
495 | /order/300994/receipt | 200 | 755 | 212ms | excluded-size
496 | /order/300995/receipt | 200 | 755 | 154ms | excluded-size
497 | /order/300996/receipt | 200 | 755 | 174ms | excluded-size
498 | /order/300997/receipt | 200 | 755 | 150ms | excluded-size
499 | /order/300998/receipt | 200 | 755 | 178ms | excluded-size
500 | /order/300999/receipt | 200 | 755 | 153ms | excluded-size

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=500, errors=0, status=map[200:500]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/13_do_http_request_range_300500_300999/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/13_do_http_request_range_300500_300999/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/13_do_http_request_range_300500_300999/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/13_do_http_request_range_300500_300999/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/13_do_http_request_range_300500_300999/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/13_do_http_request_range_300500_300999/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/13_do_http_request_range_300500_300999/manifest.json)
