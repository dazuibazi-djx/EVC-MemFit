# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-e1ced4a54ebb4dd317526018
- **Identifier**: range_300000_300499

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
url: http://127.0.0.1:33047/order/{{int(300000-300499)}}/receipt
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
      "body_size": 755,
      "duration_ms": 90,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300000/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300000/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1676201216.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/300000/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 168,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300001/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300001/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1558328415.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/300001/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 239,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300002/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300002/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3341420961.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/300002/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 108,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300003/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300003/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3378797150.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/300003/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 179,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300004/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300004/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:04:23 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result

... [truncated 882672 tokens, 2175822 bytes and 18288 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 | 200 | 755 | 201ms | excluded-size
284 | /order/300283/receipt | 200 | 755 | 178ms | excluded-size
285 | /order/300284/receipt | 200 | 755 | 231ms | excluded-size
286 | /order/300285/receipt | 200 | 755 | 181ms | excluded-size
287 | /order/300286/receipt | 200 | 755 | 186ms | excluded-size
288 | /order/300287/receipt | 200 | 755 | 179ms | excluded-size
289 | /order/300288/receipt | 200 | 755 | 207ms | excluded-size
290 | /order/300289/receipt | 200 | 755 | 168ms | excluded-size
291 | /order/300290/receipt | 200 | 755 | 194ms | excluded-size
292 | /order/300291/receipt | 200 | 755 | 176ms | excluded-size
293 | /order/300292/receipt | 200 | 755 | 160ms | excluded-size
294 | /order/300293/receipt | 200 | 755 | 159ms | excluded-size
295 | /order/300294/receipt | 200 | 755 | 194ms | excluded-size
296 | /order/300295/receipt | 200 | 755 | 187ms | excluded-size
297 | /order/300296/receipt | 200 | 755 | 214ms | excluded-size
298 | /order/300297/receipt | 200 | 755 | 145ms | excluded-size
299 | /order/300298/receipt | 200 | 755 | 146ms | excluded-size
300 | /order/300299/receipt | 200 | 755 | 141ms | excluded-size
301 | /order/300300/receipt | 200 | 755 | 162ms | excluded-size
302 | /order/300301/receipt | 200 | 755 | 136ms | excluded-size
303 | /order/300302/receipt | 200 | 755 | 153ms | excluded-size
304 | /order/300303/receipt | 200 | 755 | 184ms | excluded-size
305 | /order/300304/receipt | 200 | 755 | 153ms | excluded-size
306 | /order/300305/receipt | 200 | 755 | 213ms | excluded-size
307 | /order/300306/receipt | 200 | 755 | 227ms | excluded-size
308 | /order/300307/receipt | 200 | 755 | 146ms | excluded-size
309 | /order/300308/receipt | 200 | 755 | 197ms | excluded-size
310 | /order/300309/receipt | 200 | 755 | 169ms | excluded-size
311 | /order/300310/receipt | 200 | 755 | 218ms | excluded-size
312 | /order/300311/receipt | 200 | 755 | 187ms | excluded-size
313 | /order/300312/receipt | 200 | 755 | 264ms | excluded-size
314 | /order/300313/receipt | 200 | 755 | 229ms | excluded-size
315 | /order/300314/receipt | 200 | 755 | 204ms | excluded-size
316 | /order/300315/receipt | 200 | 755 | 226ms | excluded-size
317 | /order/300316/receipt | 200 | 755 | 223ms | excluded-size
318 | /order/300317/receipt | 200 | 755 | 218ms | excluded-size
319 | /order/300318/receipt | 200 | 755 | 238ms | excluded-size
320 | /order/300319/receipt | 200 | 755 | 237ms | excluded-size
321 | /order/300320/receipt | 200 | 755 | 212ms | excluded-size
322 | /order/300321/receipt | 200 | 755 | 225ms | excluded-size
323 | /order/300322/receipt | 200 | 755 | 217ms | excluded-size
324 | /order/300323/receipt | 200 | 755 | 230ms | excluded-size
325 | /order/300324/receipt | 200 | 755 | 202ms | excluded-size
326 | /order/300325/receipt | 200 | 755 | 184ms | excluded-size
327 | /order/300326/receipt | 200 | 755 | 170ms | excluded-size
328 | /order/300327/receipt | 200 | 981 | 152ms | 
329 | /order/300328/receipt | 200 | 755 | 174ms | excluded-size
330 | /order/300329/receipt | 200 | 755 | 152ms | excluded-size
331 | /order/300330/receipt | 200 | 755 | 146ms | excluded-size
332 | /order/300331/receipt | 200 | 755 | 144ms | excluded-size
333 | /order/300332/receipt | 200 | 755 | 122ms | excluded-size
334 | /order/300333/receipt | 200 | 755 | 123ms | excluded-size
335 | /order/300334/receipt | 200 | 755 | 142ms | excluded-size
336 | /order/300335/receipt | 200 | 755 | 139ms | excluded-size
337 | /order/300336/receipt | 200 | 755 | 121ms | excluded-size
338 | /order/300337/receipt | 200 | 755 | 150ms | excluded-size
339 | /order/300338/receipt | 200 | 755 | 134ms | excluded-size
340 | /order/300339/receipt | 200 | 755 | 126ms | excluded-size
341 | /order/300340/receipt | 200 | 755 | 128ms | excluded-size
342 | /order/300341/receipt | 200 | 755 | 132ms | excluded-size
343 | /order/300342/receipt | 200 | 755 | 114ms | excluded-size
344 | /order/300343/receipt | 200 | 755 | 128ms | excluded-size
345 | /order/300344/receipt | 200 | 755 | 115ms | excluded-size
346 | /order/300345/receipt | 200 | 755 | 126ms | excluded-size
347 | /order/300346/receipt | 200 | 755 | 123ms | excluded-size
348 | /order/300347/receipt | 200 | 755 | 131ms | excluded-size
349 | /order/300348/receipt | 200 | 755 | 122ms | excluded-size
350 | /order/300349/receipt | 200 | 755 | 115ms | excluded-size
351 | /order/300350/receipt | 200 | 755 | 135ms | excluded-size
352 | /order/300351/receipt | 200 | 755 | 149ms | excluded-size
353 | /order/300352/receipt | 200 | 755 | 147ms | excluded-size
354 | /order/300353/receipt | 200 | 755 | 118ms | excluded-size
355 | /order/300354/receipt | 200 | 755 | 133ms | excluded-size
356 | /order/300355/receipt | 200 | 755 | 138ms | excluded-size
357 | /order/300356/receipt | 200 | 755 | 125ms | excluded-size
358 | /order/300357/receipt | 200 | 755 | 149ms | excluded-size
359 | /order/300358/receipt | 200 | 755 | 165ms | excluded-size
360 | /order/300359/receipt | 200 | 755 | 170ms | excluded-size
361 | /order/300360/receipt | 200 | 755 | 142ms | excluded-size
362 | /order/300361/receipt | 200 | 755 | 157ms | excluded-size
363 | /order/300362/receipt | 200 | 755 | 161ms | excluded-size
364 | /order/300363/receipt | 200 | 755 | 167ms | excluded-size
365 | /order/300364/receipt | 200 | 755 | 172ms | excluded-size
366 | /order/300365/receipt | 200 | 755 | 182ms | excluded-size
367 | /order/300366/receipt | 200 | 755 | 212ms | excluded-size
368 | /order/300367/receipt | 200 | 755 | 191ms | excluded-size
369 | /order/300368/receipt | 200 | 755 | 209ms | excluded-size
370 | /order/300369/receipt | 200 | 755 | 204ms | excluded-size
371 | /order/300370/receipt | 200 | 755 | 194ms | excluded-size
372 | /order/300371/receipt | 200 | 755 | 191ms | excluded-size
373 | /order/300372/receipt | 200 | 755 | 200ms | excluded-size
374 | /order/300373/receipt | 200 | 755 | 217ms | excluded-size
375 | /order/300374/receipt | 200 | 755 | 206ms | excluded-size
376 | /order/300375/receipt | 200 | 755 | 210ms | excluded-size
377 | /order/300376/receipt | 200 | 755 | 235ms | excluded-size
378 | /order/300377/receipt | 200 | 755 | 197ms | excluded-size
379 | /order/300378/receipt | 200 | 755 | 190ms | excluded-size
380 | /order/300379/receipt | 200 | 755 | 184ms | excluded-size
381 | /order/300380/receipt | 200 | 755 | 188ms | excluded-size
382 | /order/300381/receipt | 200 | 755 | 208ms | excluded-size
383 | /order/300382/receipt | 200 | 755 | 190ms | excluded-size
384 | /order/300383/receipt | 200 | 755 | 182ms | excluded-size
385 | /order/300384/receipt | 200 | 755 | 178ms | excluded-size
386 | /order/300385/receipt | 200 | 755 | 177ms | excluded-size
387 | /order/300386/receipt | 200 | 755 | 161ms | excluded-size
388 | /order/300387/receipt | 200 | 755 | 150ms | excluded-size
389 | /order/300388/receipt | 200 | 755 | 163ms | excluded-size
390 | /order/300389/receipt | 200 | 755 | 166ms | excluded-size
391 | /order/300390/receipt | 200 | 755 | 161ms | excluded-size
392 | /order/300391/receipt | 200 | 755 | 150ms | excluded-size
393 | /order/300392/receipt | 200 | 755 | 167ms | excluded-size
394 | /order/300393/receipt | 200 | 755 | 156ms | excluded-size
395 | /order/300394/receipt | 200 | 755 | 187ms | excluded-size
396 | /order/300395/receipt | 200 | 755 | 189ms | excluded-size
397 | /order/300396/receipt | 200 | 755 | 180ms | excluded-size
398 | /order/300397/receipt | 200 | 755 | 151ms | excluded-size
399 | /order/300398/receipt | 200 | 755 | 189ms | excluded-size
400 | /order/300399/receipt | 200 | 755 | 160ms | excluded-size
401 | /order/300400/receipt | 200 | 755 | 159ms | excluded-size
402 | /order/300401/receipt | 200 | 803 | 170ms | 
403 | /order/300402/receipt | 200 | 755 | 188ms | excluded-size
404 | /order/300403/receipt | 200 | 755 | 173ms | excluded-size
405 | /order/300404/receipt | 200 | 755 | 159ms | excluded-size
406 | /order/300405/receipt | 200 | 755 | 181ms | excluded-size
407 | /order/300406/receipt | 200 | 755 | 168ms | excluded-size
408 | /order/300407/receipt | 200 | 755 | 187ms | excluded-size
409 | /order/300408/receipt | 200 | 755 | 162ms | excluded-size
410 | /order/300409/receipt | 200 | 755 | 164ms | excluded-size
411 | /order/300410/receipt | 200 | 755 | 186ms | excluded-size
412 | /order/300411/receipt | 200 | 755 | 190ms | excluded-size
413 | /order/300412/receipt | 200 | 755 | 187ms | excluded-size
414 | /order/300413/receipt | 200 | 755 | 157ms | excluded-size
415 | /order/300414/receipt | 200 | 755 | 164ms | excluded-size
416 | /order/300415/receipt | 200 | 755 | 153ms | excluded-size
417 | /order/300416/receipt | 200 | 755 | 176ms | excluded-size
418 | /order/300417/receipt | 200 | 755 | 171ms | excluded-size
419 | /order/300418/receipt | 200 | 755 | 141ms | excluded-size
420 | /order/300419/receipt | 200 | 755 | 155ms | excluded-size
421 | /order/300420/receipt | 200 | 755 | 155ms | excluded-size
422 | /order/300421/receipt | 200 | 755 | 150ms | excluded-size
423 | /order/300422/receipt | 200 | 755 | 160ms | excluded-size
424 | /order/300423/receipt | 200 | 755 | 150ms | excluded-size
425 | /order/300424/receipt | 200 | 755 | 154ms | excluded-size
426 | /order/300425/receipt | 200 | 755 | 156ms | excluded-size
427 | /order/300426/receipt | 200 | 755 | 170ms | excluded-size
428 | /order/300427/receipt | 200 | 755 | 143ms | excluded-size
429 | /order/300428/receipt | 200 | 755 | 156ms | excluded-size
430 | /order/300429/receipt | 200 | 755 | 153ms | excluded-size
431 | /order/300430/receipt | 200 | 755 | 160ms | excluded-size
432 | /order/300431/receipt | 200 | 755 | 156ms | excluded-size
433 | /order/300432/receipt | 200 | 755 | 154ms | excluded-size
434 | /order/300433/receipt | 200 | 755 | 151ms | excluded-size
435 | /order/300434/receipt | 200 | 755 | 181ms | excluded-size
436 | /order/300435/receipt | 200 | 755 | 197ms | excluded-size
437 | /order/300436/receipt | 200 | 755 | 166ms | excluded-size
438 | /order/300437/receipt | 200 | 755 | 172ms | excluded-size
439 | /order/300438/receipt | 200 | 755 | 165ms | excluded-size
440 | /order/300439/receipt | 200 | 755 | 180ms | excluded-size
441 | /order/300440/receipt | 200 | 755 | 164ms | excluded-size
442 | /order/300441/receipt | 200 | 755 | 173ms | excluded-size
443 | /order/300442/receipt | 200 | 755 | 211ms | excluded-size
444 | /order/300443/receipt | 200 | 755 | 195ms | excluded-size
445 | /order/300444/receipt | 200 | 755 | 210ms | excluded-size
446 | /order/300445/receipt | 200 | 755 | 205ms | excluded-size
447 | /order/300446/receipt | 200 | 755 | 194ms | excluded-size
448 | /order/300447/receipt | 200 | 755 | 257ms | excluded-size
449 | /order/300448/receipt | 200 | 755 | 200ms | excluded-size
450 | /order/300449/receipt | 200 | 755 | 237ms | excluded-size
451 | /order/300450/receipt | 200 | 755 | 215ms | excluded-size
452 | /order/300451/receipt | 200 | 755 | 230ms | excluded-size
453 | /order/300452/receipt | 200 | 755 | 229ms | excluded-size
454 | /order/300453/receipt | 200 | 755 | 233ms | excluded-size
455 | /order/300454/receipt | 200 | 755 | 213ms | excluded-size
456 | /order/300455/receipt | 200 | 755 | 203ms | excluded-size
457 | /order/300456/receipt | 200 | 755 | 221ms | excluded-size
458 | /order/300457/receipt | 200 | 755 | 211ms | excluded-size
459 | /order/300458/receipt | 200 | 755 | 211ms | excluded-size
460 | /order/300459/receipt | 200 | 755 | 220ms | excluded-size
461 | /order/300460/receipt | 200 | 755 | 206ms | excluded-size
462 | /order/300461/receipt | 200 | 755 | 214ms | excluded-size
463 | /order/300462/receipt | 200 | 755 | 173ms | excluded-size
464 | /order/300463/receipt | 200 | 755 | 169ms | excluded-size
465 | /order/300464/receipt | 200 | 755 | 222ms | excluded-size
466 | /order/300465/receipt | 200 | 755 | 249ms | excluded-size
467 | /order/300466/receipt | 200 | 755 | 220ms | excluded-size
468 | /order/300467/receipt | 200 | 755 | 194ms | excluded-size
469 | /order/300468/receipt | 200 | 755 | 198ms | excluded-size
470 | /order/300469/receipt | 200 | 755 | 238ms | excluded-size
471 | /order/300470/receipt | 200 | 755 | 186ms | excluded-size
472 | /order/300471/receipt | 200 | 755 | 206ms | excluded-size
473 | /order/300472/receipt | 200 | 755 | 192ms | excluded-size
474 | /order/300473/receipt | 200 | 755 | 188ms | excluded-size
475 | /order/300474/receipt | 200 | 755 | 194ms | excluded-size
476 | /order/300475/receipt | 200 | 755 | 196ms | excluded-size
477 | /order/300476/receipt | 200 | 755 | 192ms | excluded-size
478 | /order/300477/receipt | 200 | 755 | 202ms | excluded-size
479 | /order/300478/receipt | 200 | 755 | 193ms | excluded-size
480 | /order/300479/receipt | 200 | 755 | 181ms | excluded-size
481 | /order/300480/receipt | 200 | 755 | 208ms | excluded-size
482 | /order/300481/receipt | 200 | 913 | 213ms | 
483 | /order/300482/receipt | 200 | 755 | 215ms | excluded-size
484 | /order/300483/receipt | 200 | 755 | 202ms | excluded-size
485 | /order/300484/receipt | 200 | 755 | 171ms | excluded-size
486 | /order/300485/receipt | 200 | 755 | 160ms | excluded-size
487 | /order/300486/receipt | 200 | 755 | 155ms | excluded-size
488 | /order/300487/receipt | 200 | 755 | 150ms | excluded-size
489 | /order/300488/receipt | 200 | 755 | 165ms | excluded-size
490 | /order/300489/receipt | 200 | 755 | 170ms | excluded-size
491 | /order/300490/receipt | 200 | 755 | 138ms | excluded-size
492 | /order/300491/receipt | 200 | 755 | 163ms | excluded-size
493 | /order/300492/receipt | 200 | 755 | 150ms | excluded-size
494 | /order/300493/receipt | 200 | 755 | 169ms | excluded-size
495 | /order/300494/receipt | 200 | 755 | 138ms | excluded-size
496 | /order/300495/receipt | 200 | 755 | 140ms | excluded-size
497 | /order/300496/receipt | 200 | 755 | 155ms | excluded-size
498 | /order/300497/receipt | 200 | 755 | 132ms | excluded-size
499 | /order/300498/receipt | 200 | 755 | 135ms | excluded-size
500 | /order/300499/receipt | 200 | 755 | 130ms | excluded-size

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=495, errors=0, status=map[200:500]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/12_do_http_request_range_300000_300499/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/12_do_http_request_range_300000_300499/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/12_do_http_request_range_300000_300499/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/12_do_http_request_range_300000_300499/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/12_do_http_request_range_300000_300499/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/12_do_http_request_range_300000_300499/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/12_do_http_request_range_300000_300499/manifest.json)
