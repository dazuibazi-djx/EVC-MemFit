# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-9a1742277a8d921f7ec5b8ea
- **Identifier**: scan_301000_301499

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
url: http://127.0.0.1:33047/order/{{int(301000-301499)}}/receipt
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
      "duration_ms": 117,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/301000/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/301000/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1719261283.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/301000/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 151,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/301001/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/301001/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-4101676364.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/301001/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 160,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/301002/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/301002/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-17564479.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/301002/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 147,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/301003/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/301003/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-822562328.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-foot",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/order/301003/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 199,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/301004/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/301004/receipt HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-698465533.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:21 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\"

... [truncated 847053 tokens, 2086522 bytes and 18028 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 755 | 142ms | excluded-size
284 | /order/301283/receipt | 200 | 755 | 154ms | excluded-size
285 | /order/301284/receipt | 200 | 755 | 153ms | excluded-size
286 | /order/301285/receipt | 200 | 755 | 158ms | excluded-size
287 | /order/301286/receipt | 200 | 755 | 177ms | excluded-size
288 | /order/301287/receipt | 200 | 755 | 151ms | excluded-size
289 | /order/301288/receipt | 200 | 755 | 159ms | excluded-size
290 | /order/301289/receipt | 200 | 755 | 181ms | excluded-size
291 | /order/301290/receipt | 200 | 755 | 169ms | excluded-size
292 | /order/301291/receipt | 200 | 755 | 158ms | excluded-size
293 | /order/301292/receipt | 200 | 755 | 199ms | excluded-size
294 | /order/301293/receipt | 200 | 755 | 186ms | excluded-size
295 | /order/301294/receipt | 200 | 755 | 153ms | excluded-size
296 | /order/301295/receipt | 200 | 755 | 174ms | excluded-size
297 | /order/301296/receipt | 200 | 755 | 199ms | excluded-size
298 | /order/301297/receipt | 200 | 755 | 189ms | excluded-size
299 | /order/301298/receipt | 200 | 755 | 178ms | excluded-size
300 | /order/301299/receipt | 200 | 755 | 184ms | excluded-size
301 | /order/301300/receipt | 200 | 755 | 192ms | excluded-size
302 | /order/301301/receipt | 200 | 755 | 184ms | excluded-size
303 | /order/301302/receipt | 200 | 755 | 195ms | excluded-size
304 | /order/301303/receipt | 200 | 755 | 172ms | excluded-size
305 | /order/301304/receipt | 200 | 755 | 198ms | excluded-size
306 | /order/301305/receipt | 200 | 755 | 190ms | excluded-size
307 | /order/301306/receipt | 200 | 755 | 163ms | excluded-size
308 | /order/301307/receipt | 200 | 755 | 194ms | excluded-size
309 | /order/301308/receipt | 200 | 755 | 201ms | excluded-size
310 | /order/301309/receipt | 200 | 755 | 181ms | excluded-size
311 | /order/301310/receipt | 200 | 755 | 186ms | excluded-size
312 | /order/301311/receipt | 200 | 755 | 197ms | excluded-size
313 | /order/301312/receipt | 200 | 755 | 236ms | excluded-size
314 | /order/301313/receipt | 200 | 755 | 193ms | excluded-size
315 | /order/301314/receipt | 200 | 755 | 182ms | excluded-size
316 | /order/301315/receipt | 200 | 755 | 175ms | excluded-size
317 | /order/301316/receipt | 200 | 755 | 198ms | excluded-size
318 | /order/301317/receipt | 200 | 755 | 168ms | excluded-size
319 | /order/301318/receipt | 200 | 755 | 171ms | excluded-size
320 | /order/301319/receipt | 200 | 755 | 166ms | excluded-size
321 | /order/301320/receipt | 200 | 755 | 169ms | excluded-size
322 | /order/301321/receipt | 200 | 755 | 173ms | excluded-size
323 | /order/301322/receipt | 200 | 755 | 170ms | excluded-size
324 | /order/301323/receipt | 200 | 755 | 188ms | excluded-size
325 | /order/301324/receipt | 200 | 755 | 177ms | excluded-size
326 | /order/301325/receipt | 200 | 755 | 160ms | excluded-size
327 | /order/301326/receipt | 200 | 755 | 158ms | excluded-size
328 | /order/301327/receipt | 200 | 755 | 163ms | excluded-size
329 | /order/301328/receipt | 200 | 755 | 161ms | excluded-size
330 | /order/301329/receipt | 200 | 755 | 150ms | excluded-size
331 | /order/301330/receipt | 200 | 755 | 146ms | excluded-size
332 | /order/301331/receipt | 200 | 755 | 144ms | excluded-size
333 | /order/301332/receipt | 200 | 755 | 151ms | excluded-size
334 | /order/301333/receipt | 200 | 755 | 129ms | excluded-size
335 | /order/301334/receipt | 200 | 755 | 148ms | excluded-size
336 | /order/301335/receipt | 200 | 755 | 136ms | excluded-size
337 | /order/301336/receipt | 200 | 755 | 133ms | excluded-size
338 | /order/301337/receipt | 200 | 755 | 137ms | excluded-size
339 | /order/301338/receipt | 200 | 755 | 136ms | excluded-size
340 | /order/301339/receipt | 200 | 755 | 145ms | excluded-size
341 | /order/301340/receipt | 200 | 755 | 145ms | excluded-size
342 | /order/301341/receipt | 200 | 755 | 142ms | excluded-size
343 | /order/301342/receipt | 200 | 755 | 140ms | excluded-size
344 | /order/301343/receipt | 200 | 755 | 146ms | excluded-size
345 | /order/301344/receipt | 200 | 755 | 130ms | excluded-size
346 | /order/301345/receipt | 200 | 755 | 132ms | excluded-size
347 | /order/301346/receipt | 200 | 755 | 176ms | excluded-size
348 | /order/301347/receipt | 200 | 755 | 165ms | excluded-size
349 | /order/301348/receipt | 200 | 755 | 168ms | excluded-size
350 | /order/301349/receipt | 200 | 755 | 186ms | excluded-size
351 | /order/301350/receipt | 200 | 755 | 155ms | excluded-size
352 | /order/301351/receipt | 200 | 755 | 173ms | excluded-size
353 | /order/301352/receipt | 200 | 755 | 179ms | excluded-size
354 | /order/301353/receipt | 200 | 755 | 169ms | excluded-size
355 | /order/301354/receipt | 200 | 755 | 182ms | excluded-size
356 | /order/301355/receipt | 200 | 755 | 186ms | excluded-size
357 | /order/301356/receipt | 200 | 755 | 172ms | excluded-size
358 | /order/301357/receipt | 200 | 755 | 199ms | excluded-size
359 | /order/301358/receipt | 200 | 755 | 200ms | excluded-size
360 | /order/301359/receipt | 200 | 755 | 172ms | excluded-size
361 | /order/301360/receipt | 200 | 755 | 184ms | excluded-size
362 | /order/301361/receipt | 200 | 755 | 167ms | excluded-size
363 | /order/301362/receipt | 200 | 755 | 195ms | excluded-size
364 | /order/301363/receipt | 200 | 755 | 189ms | excluded-size
365 | /order/301364/receipt | 200 | 755 | 202ms | excluded-size
366 | /order/301365/receipt | 200 | 755 | 183ms | excluded-size
367 | /order/301366/receipt | 200 | 755 | 180ms | excluded-size
368 | /order/301367/receipt | 200 | 755 | 148ms | excluded-size
369 | /order/301368/receipt | 200 | 755 | 160ms | excluded-size
370 | /order/301369/receipt | 200 | 755 | 178ms | excluded-size
371 | /order/301370/receipt | 200 | 755 | 170ms | excluded-size
372 | /order/301371/receipt | 200 | 755 | 154ms | excluded-size
373 | /order/301372/receipt | 200 | 755 | 138ms | excluded-size
374 | /order/301373/receipt | 200 | 755 | 180ms | excluded-size
375 | /order/301374/receipt | 200 | 755 | 205ms | excluded-size
376 | /order/301375/receipt | 200 | 755 | 230ms | excluded-size
377 | /order/301376/receipt | 200 | 755 | 232ms | excluded-size
378 | /order/301377/receipt | 200 | 755 | 204ms | excluded-size
379 | /order/301378/receipt | 200 | 755 | 213ms | excluded-size
380 | /order/301379/receipt | 200 | 755 | 224ms | excluded-size
381 | /order/301380/receipt | 200 | 755 | 244ms | excluded-size
382 | /order/301381/receipt | 200 | 755 | 237ms | excluded-size
383 | /order/301382/receipt | 200 | 755 | 237ms | excluded-size
384 | /order/301383/receipt | 200 | 755 | 233ms | excluded-size
385 | /order/301384/receipt | 200 | 755 | 237ms | excluded-size
386 | /order/301385/receipt | 200 | 755 | 259ms | excluded-size
387 | /order/301386/receipt | 200 | 755 | 240ms | excluded-size
388 | /order/301387/receipt | 200 | 755 | 232ms | excluded-size
389 | /order/301388/receipt | 200 | 755 | 253ms | excluded-size
390 | /order/301389/receipt | 200 | 755 | 233ms | excluded-size
391 | /order/301390/receipt | 200 | 755 | 222ms | excluded-size
392 | /order/301391/receipt | 200 | 755 | 199ms | excluded-size
393 | /order/301392/receipt | 200 | 755 | 234ms | excluded-size
394 | /order/301393/receipt | 200 | 755 | 204ms | excluded-size
395 | /order/301394/receipt | 200 | 755 | 178ms | excluded-size
396 | /order/301395/receipt | 200 | 755 | 164ms | excluded-size
397 | /order/301396/receipt | 200 | 755 | 149ms | excluded-size
398 | /order/301397/receipt | 200 | 755 | 167ms | excluded-size
399 | /order/301398/receipt | 200 | 755 | 147ms | excluded-size
400 | /order/301399/receipt | 200 | 755 | 144ms | excluded-size
401 | /order/301400/receipt | 200 | 755 | 136ms | excluded-size
402 | /order/301401/receipt | 200 | 755 | 146ms | excluded-size
403 | /order/301402/receipt | 200 | 755 | 172ms | excluded-size
404 | /order/301403/receipt | 200 | 755 | 164ms | excluded-size
405 | /order/301404/receipt | 200 | 755 | 142ms | excluded-size
406 | /order/301405/receipt | 200 | 755 | 190ms | excluded-size
407 | /order/301406/receipt | 200 | 755 | 162ms | excluded-size
408 | /order/301407/receipt | 200 | 755 | 187ms | excluded-size
409 | /order/301408/receipt | 200 | 755 | 147ms | excluded-size
410 | /order/301409/receipt | 200 | 755 | 172ms | excluded-size
411 | /order/301410/receipt | 200 | 755 | 176ms | excluded-size
412 | /order/301411/receipt | 200 | 755 | 165ms | excluded-size
413 | /order/301412/receipt | 200 | 755 | 174ms | excluded-size
414 | /order/301413/receipt | 200 | 755 | 186ms | excluded-size
415 | /order/301414/receipt | 200 | 755 | 168ms | excluded-size
416 | /order/301415/receipt | 200 | 755 | 176ms | excluded-size
417 | /order/301416/receipt | 200 | 755 | 166ms | excluded-size
418 | /order/301417/receipt | 200 | 755 | 177ms | excluded-size
419 | /order/301418/receipt | 200 | 755 | 159ms | excluded-size
420 | /order/301419/receipt | 200 | 755 | 156ms | excluded-size
421 | /order/301420/receipt | 200 | 755 | 179ms | excluded-size
422 | /order/301421/receipt | 200 | 755 | 186ms | excluded-size
423 | /order/301422/receipt | 200 | 755 | 180ms | excluded-size
424 | /order/301423/receipt | 200 | 755 | 156ms | excluded-size
425 | /order/301424/receipt | 200 | 755 | 179ms | excluded-size
426 | /order/301425/receipt | 200 | 755 | 165ms | excluded-size
427 | /order/301426/receipt | 200 | 755 | 164ms | excluded-size
428 | /order/301427/receipt | 200 | 755 | 150ms | excluded-size
429 | /order/301428/receipt | 200 | 755 | 153ms | excluded-size
430 | /order/301429/receipt | 200 | 755 | 164ms | excluded-size
431 | /order/301430/receipt | 200 | 755 | 174ms | excluded-size
432 | /order/301431/receipt | 200 | 755 | 155ms | excluded-size
433 | /order/301432/receipt | 200 | 755 | 140ms | excluded-size
434 | /order/301433/receipt | 200 | 755 | 179ms | excluded-size
435 | /order/301434/receipt | 200 | 755 | 198ms | excluded-size
436 | /order/301435/receipt | 200 | 755 | 155ms | excluded-size
437 | /order/301436/receipt | 200 | 755 | 185ms | excluded-size
438 | /order/301437/receipt | 200 | 755 | 185ms | excluded-size
439 | /order/301438/receipt | 200 | 755 | 186ms | excluded-size
440 | /order/301439/receipt | 200 | 755 | 184ms | excluded-size
441 | /order/301440/receipt | 200 | 755 | 201ms | excluded-size
442 | /order/301441/receipt | 200 | 755 | 192ms | excluded-size
443 | /order/301442/receipt | 200 | 755 | 187ms | excluded-size
444 | /order/301443/receipt | 200 | 755 | 193ms | excluded-size
445 | /order/301444/receipt | 200 | 755 | 186ms | excluded-size
446 | /order/301445/receipt | 200 | 755 | 191ms | excluded-size
447 | /order/301446/receipt | 200 | 755 | 206ms | excluded-size
448 | /order/301447/receipt | 200 | 755 | 188ms | excluded-size
449 | /order/301448/receipt | 200 | 755 | 206ms | excluded-size
450 | /order/301449/receipt | 200 | 755 | 193ms | excluded-size
451 | /order/301450/receipt | 200 | 755 | 206ms | excluded-size
452 | /order/301451/receipt | 200 | 755 | 214ms | excluded-size
453 | /order/301452/receipt | 200 | 755 | 190ms | excluded-size
454 | /order/301453/receipt | 200 | 755 | 200ms | excluded-size
455 | /order/301454/receipt | 200 | 755 | 179ms | excluded-size
456 | /order/301455/receipt | 200 | 755 | 192ms | excluded-size
457 | /order/301456/receipt | 200 | 755 | 177ms | excluded-size
458 | /order/301457/receipt | 200 | 755 | 201ms | excluded-size
459 | /order/301458/receipt | 200 | 755 | 183ms | excluded-size
460 | /order/301459/receipt | 200 | 755 | 194ms | excluded-size
461 | /order/301460/receipt | 200 | 755 | 192ms | excluded-size
462 | /order/301461/receipt | 200 | 755 | 191ms | excluded-size
463 | /order/301462/receipt | 200 | 755 | 188ms | excluded-size
464 | /order/301463/receipt | 200 | 755 | 175ms | excluded-size
465 | /order/301464/receipt | 200 | 755 | 181ms | excluded-size
466 | /order/301465/receipt | 200 | 755 | 173ms | excluded-size
467 | /order/301466/receipt | 200 | 755 | 205ms | excluded-size
468 | /order/301467/receipt | 200 | 755 | 159ms | excluded-size
469 | /order/301468/receipt | 200 | 755 | 179ms | excluded-size
470 | /order/301469/receipt | 200 | 755 | 169ms | excluded-size
471 | /order/301470/receipt | 200 | 755 | 175ms | excluded-size
472 | /order/301471/receipt | 200 | 755 | 168ms | excluded-size
473 | /order/301472/receipt | 200 | 755 | 176ms | excluded-size
474 | /order/301473/receipt | 200 | 755 | 159ms | excluded-size
475 | /order/301474/receipt | 200 | 755 | 175ms | excluded-size
476 | /order/301475/receipt | 200 | 755 | 181ms | excluded-size
477 | /order/301476/receipt | 200 | 755 | 187ms | excluded-size
478 | /order/301477/receipt | 200 | 755 | 173ms | excluded-size
479 | /order/301478/receipt | 200 | 755 | 164ms | excluded-size
480 | /order/301479/receipt | 200 | 755 | 162ms | excluded-size
481 | /order/301480/receipt | 200 | 755 | 188ms | excluded-size
482 | /order/301481/receipt | 200 | 755 | 182ms | excluded-size
483 | /order/301482/receipt | 200 | 755 | 162ms | excluded-size
484 | /order/301483/receipt | 200 | 755 | 179ms | excluded-size
485 | /order/301484/receipt | 200 | 755 | 183ms | excluded-size
486 | /order/301485/receipt | 200 | 755 | 172ms | excluded-size
487 | /order/301486/receipt | 200 | 755 | 173ms | excluded-size
488 | /order/301487/receipt | 200 | 755 | 189ms | excluded-size
489 | /order/301488/receipt | 200 | 755 | 196ms | excluded-size
490 | /order/301489/receipt | 200 | 755 | 166ms | excluded-size
491 | /order/301490/receipt | 200 | 755 | 174ms | excluded-size
492 | /order/301491/receipt | 200 | 755 | 178ms | excluded-size
493 | /order/301492/receipt | 200 | 755 | 200ms | excluded-size
494 | /order/301493/receipt | 200 | 755 | 216ms | excluded-size
495 | /order/301494/receipt | 200 | 755 | 215ms | excluded-size
496 | /order/301495/receipt | 200 | 755 | 203ms | excluded-size
497 | /order/301496/receipt | 200 | 755 | 191ms | excluded-size
498 | /order/301497/receipt | 200 | 755 | 204ms | excluded-size
499 | /order/301498/receipt | 200 | 755 | 209ms | excluded-size
500 | /order/301499/receipt | 200 | 755 | 198ms | excluded-size

[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=500, errors=0, status=map[200:500]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/44_do_http_request_scan_301000_301499/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/44_do_http_request_scan_301000_301499/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/44_do_http_request_scan_301000_301499/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/44_do_http_request_scan_301000_301499/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/44_do_http_request_scan_301000_301499/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/44_do_http_request_scan_301000_301499/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/44_do_http_request_scan_301000_301499/manifest.json)
