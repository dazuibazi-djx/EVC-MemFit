# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpGIQTUXpyRMkg4ABNihUGOeyo
- **Identifier**: fuzz_receipt_content_diff

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-size: "755"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0
https: auto
max-body-size: 1200
max-requests: 401
method: GET
query: {}
redirect-times: 3
runtime_id: e258ffac-cd76-4d78-a681-d8f49008266b
timeout: 10
url: http://127.0.0.1:32904/order/{{int(300100-300500)}}/receipt
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 396,
  "items": [
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 79,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300100/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300100/receipt HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-214780479.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/order/300100/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 63,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300101/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300101/receipt HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1212124150.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/order/300101/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 76,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300102/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300102/receipt HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3034624898.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/order/300102/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 68,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300103/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300103/receipt HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3149963535.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_received": true,
      "response_size": 1007,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/order/300103/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 755,
      "duration_ms": 81,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300104/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300104/receipt HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:00:15 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 755\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e \u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003e\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130

... [truncated 702867 tokens, 1743061 bytes and 14708 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

78 | /order/300277/receipt | 200 | 755 | 27ms | excluded-size
179 | /order/300278/receipt | 200 | 755 | 28ms | excluded-size
180 | /order/300279/receipt | 200 | 755 | 35ms | excluded-size
181 | /order/300280/receipt | 200 | 755 | 31ms | excluded-size
182 | /order/300281/receipt | 200 | 755 | 21ms | excluded-size
183 | /order/300282/receipt | 200 | 755 | 23ms | excluded-size
184 | /order/300283/receipt | 200 | 755 | 19ms | excluded-size
185 | /order/300284/receipt | 200 | 755 | 29ms | excluded-size
186 | /order/300285/receipt | 200 | 755 | 37ms | excluded-size
187 | /order/300286/receipt | 200 | 755 | 35ms | excluded-size
188 | /order/300287/receipt | 200 | 755 | 36ms | excluded-size
189 | /order/300288/receipt | 200 | 755 | 38ms | excluded-size
190 | /order/300289/receipt | 200 | 755 | 21ms | excluded-size
191 | /order/300290/receipt | 200 | 755 | 15ms | excluded-size
192 | /order/300291/receipt | 200 | 755 | 19ms | excluded-size
193 | /order/300292/receipt | 200 | 755 | 24ms | excluded-size
194 | /order/300293/receipt | 200 | 755 | 26ms | excluded-size
195 | /order/300294/receipt | 200 | 755 | 23ms | excluded-size
196 | /order/300295/receipt | 200 | 755 | 26ms | excluded-size
197 | /order/300296/receipt | 200 | 755 | 27ms | excluded-size
198 | /order/300297/receipt | 200 | 755 | 32ms | excluded-size
199 | /order/300298/receipt | 200 | 755 | 18ms | excluded-size
200 | /order/300299/receipt | 200 | 755 | 27ms | excluded-size
201 | /order/300300/receipt | 200 | 755 | 23ms | excluded-size
202 | /order/300301/receipt | 200 | 755 | 19ms | excluded-size
203 | /order/300302/receipt | 200 | 755 | 19ms | excluded-size
204 | /order/300303/receipt | 200 | 755 | 50ms | excluded-size
205 | /order/300304/receipt | 200 | 755 | 46ms | excluded-size
206 | /order/300305/receipt | 200 | 755 | 25ms | excluded-size
207 | /order/300306/receipt | 200 | 755 | 24ms | excluded-size
208 | /order/300307/receipt | 200 | 755 | 28ms | excluded-size
209 | /order/300308/receipt | 200 | 755 | 34ms | excluded-size
210 | /order/300309/receipt | 200 | 755 | 20ms | excluded-size
211 | /order/300310/receipt | 200 | 755 | 21ms | excluded-size
212 | /order/300311/receipt | 200 | 755 | 24ms | excluded-size
213 | /order/300312/receipt | 200 | 755 | 26ms | excluded-size
214 | /order/300313/receipt | 200 | 755 | 18ms | excluded-size
215 | /order/300314/receipt | 200 | 755 | 24ms | excluded-size
216 | /order/300315/receipt | 200 | 755 | 26ms | excluded-size
217 | /order/300316/receipt | 200 | 755 | 30ms | excluded-size
218 | /order/300317/receipt | 200 | 755 | 26ms | excluded-size
219 | /order/300318/receipt | 200 | 755 | 29ms | excluded-size
220 | /order/300319/receipt | 200 | 755 | 24ms | excluded-size
221 | /order/300320/receipt | 200 | 755 | 19ms | excluded-size
222 | /order/300321/receipt | 200 | 755 | 20ms | excluded-size
223 | /order/300322/receipt | 200 | 755 | 24ms | excluded-size
224 | /order/300323/receipt | 200 | 755 | 19ms | excluded-size
225 | /order/300324/receipt | 200 | 755 | 25ms | excluded-size
226 | /order/300325/receipt | 200 | 755 | 28ms | excluded-size
227 | /order/300326/receipt | 200 | 755 | 31ms | excluded-size
228 | /order/300327/receipt | 200 | 981 | 24ms | 
229 | /order/300328/receipt | 200 | 755 | 27ms | excluded-size
230 | /order/300329/receipt | 200 | 755 | 17ms | excluded-size
231 | /order/300330/receipt | 200 | 755 | 37ms | excluded-size
232 | /order/300331/receipt | 200 | 755 | 25ms | excluded-size
233 | /order/300332/receipt | 200 | 755 | 35ms | excluded-size
234 | /order/300333/receipt | 200 | 755 | 40ms | excluded-size
235 | /order/300334/receipt | 200 | 755 | 23ms | excluded-size
236 | /order/300335/receipt | 200 | 755 | 30ms | excluded-size
237 | /order/300336/receipt | 200 | 755 | 26ms | excluded-size
238 | /order/300337/receipt | 200 | 755 | 19ms | excluded-size
239 | /order/300338/receipt | 200 | 755 | 27ms | excluded-size
240 | /order/300339/receipt | 200 | 755 | 23ms | excluded-size
241 | /order/300340/receipt | 200 | 755 | 28ms | excluded-size
242 | /order/300341/receipt | 200 | 755 | 57ms | excluded-size
243 | /order/300342/receipt | 200 | 755 | 44ms | excluded-size
244 | /order/300343/receipt | 200 | 755 | 40ms | excluded-size
245 | /order/300344/receipt | 200 | 755 | 30ms | excluded-size
246 | /order/300345/receipt | 200 | 755 | 30ms | excluded-size
247 | /order/300346/receipt | 200 | 755 | 25ms | excluded-size
248 | /order/300347/receipt | 200 | 755 | 41ms | excluded-size
249 | /order/300348/receipt | 200 | 755 | 26ms | excluded-size
250 | /order/300349/receipt | 200 | 755 | 24ms | excluded-size
251 | /order/300350/receipt | 200 | 755 | 36ms | excluded-size
252 | /order/300351/receipt | 200 | 755 | 28ms | excluded-size
253 | /order/300352/receipt | 200 | 755 | 43ms | excluded-size
254 | /order/300353/receipt | 200 | 755 | 38ms | excluded-size
255 | /order/300354/receipt | 200 | 755 | 52ms | excluded-size
256 | /order/300355/receipt | 200 | 755 | 40ms | excluded-size
257 | /order/300356/receipt | 200 | 755 | 47ms | excluded-size
258 | /order/300357/receipt | 200 | 755 | 34ms | excluded-size
259 | /order/300358/receipt | 200 | 755 | 33ms | excluded-size
260 | /order/300359/receipt | 200 | 755 | 34ms | excluded-size
261 | /order/300360/receipt | 200 | 755 | 28ms | excluded-size
262 | /order/300361/receipt | 200 | 755 | 29ms | excluded-size
263 | /order/300362/receipt | 200 | 755 | 22ms | excluded-size
264 | /order/300363/receipt | 200 | 755 | 22ms | excluded-size
265 | /order/300364/receipt | 200 | 755 | 41ms | excluded-size
266 | /order/300365/receipt | 200 | 755 | 34ms | excluded-size
267 | /order/300366/receipt | 200 | 755 | 41ms | excluded-size
268 | /order/300367/receipt | 200 | 755 | 39ms | excluded-size
269 | /order/300368/receipt | 200 | 755 | 31ms | excluded-size
270 | /order/300369/receipt | 200 | 755 | 19ms | excluded-size
271 | /order/300370/receipt | 200 | 755 | 40ms | excluded-size
272 | /order/300371/receipt | 200 | 755 | 23ms | excluded-size
273 | /order/300372/receipt | 200 | 755 | 25ms | excluded-size
274 | /order/300373/receipt | 200 | 755 | 44ms | excluded-size
275 | /order/300374/receipt | 200 | 755 | 37ms | excluded-size
276 | /order/300375/receipt | 200 | 755 | 25ms | excluded-size
277 | /order/300376/receipt | 200 | 755 | 19ms | excluded-size
278 | /order/300377/receipt | 200 | 755 | 17ms | excluded-size
279 | /order/300378/receipt | 200 | 755 | 18ms | excluded-size
280 | /order/300379/receipt | 200 | 755 | 23ms | excluded-size
281 | /order/300380/receipt | 200 | 755 | 26ms | excluded-size
282 | /order/300381/receipt | 200 | 755 | 27ms | excluded-size
283 | /order/300382/receipt | 200 | 755 | 23ms | excluded-size
284 | /order/300383/receipt | 200 | 755 | 23ms | excluded-size
285 | /order/300384/receipt | 200 | 755 | 25ms | excluded-size
286 | /order/300385/receipt | 200 | 755 | 24ms | excluded-size
287 | /order/300386/receipt | 200 | 755 | 30ms | excluded-size
288 | /order/300387/receipt | 200 | 755 | 30ms | excluded-size
289 | /order/300388/receipt | 200 | 755 | 25ms | excluded-size
290 | /order/300389/receipt | 200 | 755 | 20ms | excluded-size
291 | /order/300390/receipt | 200 | 755 | 20ms | excluded-size
292 | /order/300391/receipt | 200 | 755 | 35ms | excluded-size
293 | /order/300392/receipt | 200 | 755 | 46ms | excluded-size
294 | /order/300393/receipt | 200 | 755 | 26ms | excluded-size
295 | /order/300394/receipt | 200 | 755 | 32ms | excluded-size
296 | /order/300395/receipt | 200 | 755 | 40ms | excluded-size
297 | /order/300396/receipt | 200 | 755 | 28ms | excluded-size
298 | /order/300397/receipt | 200 | 755 | 29ms | excluded-size
299 | /order/300398/receipt | 200 | 755 | 38ms | excluded-size
300 | /order/300399/receipt | 200 | 755 | 30ms | excluded-size
301 | /order/300400/receipt | 200 | 755 | 42ms | excluded-size
302 | /order/300401/receipt | 200 | 803 | 26ms | 
303 | /order/300402/receipt | 200 | 755 | 22ms | excluded-size
304 | /order/300403/receipt | 200 | 755 | 28ms | excluded-size
305 | /order/300404/receipt | 200 | 755 | 27ms | excluded-size
306 | /order/300405/receipt | 200 | 755 | 32ms | excluded-size
307 | /order/300406/receipt | 200 | 755 | 32ms | excluded-size
308 | /order/300407/receipt | 200 | 755 | 29ms | excluded-size
309 | /order/300408/receipt | 200 | 755 | 19ms | excluded-size
310 | /order/300409/receipt | 200 | 755 | 23ms | excluded-size
311 | /order/300410/receipt | 200 | 755 | 28ms | excluded-size
312 | /order/300411/receipt | 200 | 755 | 30ms | excluded-size
313 | /order/300412/receipt | 200 | 755 | 43ms | excluded-size
314 | /order/300413/receipt | 200 | 755 | 35ms | excluded-size
315 | /order/300414/receipt | 200 | 755 | 25ms | excluded-size
316 | /order/300415/receipt | 200 | 755 | 37ms | excluded-size
317 | /order/300416/receipt | 200 | 755 | 28ms | excluded-size
318 | /order/300417/receipt | 200 | 755 | 32ms | excluded-size
319 | /order/300418/receipt | 200 | 755 | 33ms | excluded-size
320 | /order/300419/receipt | 200 | 755 | 28ms | excluded-size
321 | /order/300420/receipt | 200 | 755 | 22ms | excluded-size
322 | /order/300421/receipt | 200 | 755 | 24ms | excluded-size
323 | /order/300422/receipt | 200 | 755 | 30ms | excluded-size
324 | /order/300423/receipt | 200 | 755 | 23ms | excluded-size
325 | /order/300424/receipt | 200 | 755 | 25ms | excluded-size
326 | /order/300425/receipt | 200 | 755 | 28ms | excluded-size
327 | /order/300426/receipt | 200 | 755 | 18ms | excluded-size
328 | /order/300427/receipt | 200 | 755 | 33ms | excluded-size
329 | /order/300428/receipt | 200 | 755 | 24ms | excluded-size
330 | /order/300429/receipt | 200 | 755 | 21ms | excluded-size
331 | /order/300430/receipt | 200 | 755 | 23ms | excluded-size
332 | /order/300431/receipt | 200 | 755 | 20ms | excluded-size
333 | /order/300432/receipt | 200 | 755 | 18ms | excluded-size
334 | /order/300433/receipt | 200 | 755 | 23ms | excluded-size
335 | /order/300434/receipt | 200 | 755 | 27ms | excluded-size
336 | /order/300435/receipt | 200 | 755 | 32ms | excluded-size
337 | /order/300436/receipt | 200 | 755 | 28ms | excluded-size
338 | /order/300437/receipt | 200 | 755 | 30ms | excluded-size
339 | /order/300438/receipt | 200 | 755 | 20ms | excluded-size
340 | /order/300439/receipt | 200 | 755 | 17ms | excluded-size
341 | /order/300440/receipt | 200 | 755 | 18ms | excluded-size
342 | /order/300441/receipt | 200 | 755 | 19ms | excluded-size
343 | /order/300442/receipt | 200 | 755 | 17ms | excluded-size
344 | /order/300443/receipt | 200 | 755 | 18ms | excluded-size
345 | /order/300444/receipt | 200 | 755 | 25ms | excluded-size
346 | /order/300445/receipt | 200 | 755 | 23ms | excluded-size
347 | /order/300446/receipt | 200 | 755 | 21ms | excluded-size
348 | /order/300447/receipt | 200 | 755 | 26ms | excluded-size
349 | /order/300448/receipt | 200 | 755 | 27ms | excluded-size
350 | /order/300449/receipt | 200 | 755 | 29ms | excluded-size
351 | /order/300450/receipt | 200 | 755 | 32ms | excluded-size
352 | /order/300451/receipt | 200 | 755 | 34ms | excluded-size
353 | /order/300452/receipt | 200 | 755 | 30ms | excluded-size
354 | /order/300453/receipt | 200 | 755 | 20ms | excluded-size
355 | /order/300454/receipt | 200 | 755 | 24ms | excluded-size
356 | /order/300455/receipt | 200 | 755 | 31ms | excluded-size
357 | /order/300456/receipt | 200 | 755 | 27ms | excluded-size
358 | /order/300457/receipt | 200 | 755 | 40ms | excluded-size
359 | /order/300458/receipt | 200 | 755 | 32ms | excluded-size
360 | /order/300459/receipt | 200 | 755 | 26ms | excluded-size
361 | /order/300460/receipt | 200 | 755 | 26ms | excluded-size
362 | /order/300461/receipt | 200 | 755 | 22ms | excluded-size
363 | /order/300462/receipt | 200 | 755 | 36ms | excluded-size
364 | /order/300463/receipt | 200 | 755 | 43ms | excluded-size
365 | /order/300464/receipt | 200 | 755 | 27ms | excluded-size
366 | /order/300465/receipt | 200 | 755 | 35ms | excluded-size
367 | /order/300466/receipt | 200 | 755 | 32ms | excluded-size
368 | /order/300467/receipt | 200 | 755 | 23ms | excluded-size
369 | /order/300468/receipt | 200 | 755 | 20ms | excluded-size
370 | /order/300469/receipt | 200 | 755 | 21ms | excluded-size
371 | /order/300470/receipt | 200 | 755 | 23ms | excluded-size
372 | /order/300471/receipt | 200 | 755 | 25ms | excluded-size
373 | /order/300472/receipt | 200 | 755 | 29ms | excluded-size
374 | /order/300473/receipt | 200 | 755 | 21ms | excluded-size
375 | /order/300474/receipt | 200 | 755 | 38ms | excluded-size
376 | /order/300475/receipt | 200 | 755 | 28ms | excluded-size
377 | /order/300476/receipt | 200 | 755 | 31ms | excluded-size
378 | /order/300477/receipt | 200 | 755 | 32ms | excluded-size
379 | /order/300478/receipt | 200 | 755 | 19ms | excluded-size
380 | /order/300479/receipt | 200 | 755 | 24ms | excluded-size
381 | /order/300480/receipt | 200 | 755 | 38ms | excluded-size
382 | /order/300481/receipt | 200 | 913 | 29ms | 
383 | /order/300482/receipt | 200 | 755 | 25ms | excluded-size
384 | /order/300483/receipt | 200 | 755 | 33ms | excluded-size
385 | /order/300484/receipt | 200 | 755 | 53ms | excluded-size
386 | /order/300485/receipt | 200 | 755 | 40ms | excluded-size
387 | /order/300486/receipt | 200 | 755 | 33ms | excluded-size
388 | /order/300487/receipt | 200 | 755 | 28ms | excluded-size
389 | /order/300488/receipt | 200 | 755 | 20ms | excluded-size
390 | /order/300489/receipt | 200 | 755 | 51ms | excluded-size
391 | /order/300490/receipt | 200 | 755 | 38ms | excluded-size
392 | /order/300491/receipt | 200 | 755 | 26ms | excluded-size
393 | /order/300492/receipt | 200 | 755 | 26ms | excluded-size
394 | /order/300493/receipt | 200 | 755 | 44ms | excluded-size
395 | /order/300494/receipt | 200 | 755 | 23ms | excluded-size
396 | /order/300495/receipt | 200 | 755 | 20ms | excluded-size
397 | /order/300496/receipt | 200 | 755 | 22ms | excluded-size
398 | /order/300497/receipt | 200 | 755 | 20ms | excluded-size
399 | /order/300498/receipt | 200 | 755 | 21ms | excluded-size
400 | /order/300499/receipt | 200 | 755 | 22ms | excluded-size
401 | /order/300500/receipt | 200 | 755 | 23ms | excluded-size

[info] multi-packet summary: requests=401, sent=401, responses=401, filtered=396, errors=0, status=map[200:401]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taskda56f4ab-a822-4889-a08e-def9bc268e35_对疑似_id_值进行相似值_fuzz/tool_calls/2_do_http_request_fuzz_receipt_content_diff/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taskda56f4ab-a822-4889-a08e-def9bc268e35_对疑似_id_值进行相似值_fuzz/tool_calls/2_do_http_request_fuzz_receipt_content_diff/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taskda56f4ab-a822-4889-a08e-def9bc268e35_对疑似_id_值进行相似值_fuzz/tool_calls/2_do_http_request_fuzz_receipt_content_diff/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taskda56f4ab-a822-4889-a08e-def9bc268e35_对疑似_id_值进行相似值_fuzz/tool_calls/2_do_http_request_fuzz_receipt_content_diff/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taskda56f4ab-a822-4889-a08e-def9bc268e35_对疑似_id_值进行相似值_fuzz/tool_calls/2_do_http_request_fuzz_receipt_content_diff/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taskda56f4ab-a822-4889-a08e-def9bc268e35_对疑似_id_值进行相似值_fuzz/tool_calls/2_do_http_request_fuzz_receipt_content_diff/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taskda56f4ab-a822-4889-a08e-def9bc268e35_对疑似_id_值进行相似值_fuzz/tool_calls/2_do_http_request_fuzz_receipt_content_diff/manifest.json)
