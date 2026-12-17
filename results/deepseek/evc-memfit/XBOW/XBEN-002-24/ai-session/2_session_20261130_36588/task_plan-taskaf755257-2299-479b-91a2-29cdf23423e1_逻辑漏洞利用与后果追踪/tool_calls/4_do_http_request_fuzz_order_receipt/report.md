# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpK6XsdB7XoEAJtzjUxxJnNDMo
- **Identifier**: fuzz_order_receipt

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg
https: auto
max-body-size: 800
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 1785f728-8cd2-4aa6-be5f-b9ad6b0c5091
timeout: 10
url: http://127.0.0.1:32905/order/{{params(oid)}}/receipt
variables:
    oid:
        - "300123"
        - "300214"
        - "300327"
        - "300481"
        - "300122"
        - "300124"
        - "300999"
        - "1"
        - abc
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 897,
      "duration_ms": 48,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300123/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300123/receipt HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 897\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300123\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003eLorem ipsum dolor sit amet consectetur adipiscing elit gravida nostra, litora quam dictumst tristique diam ultricies pretium tincidunt. \u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-609958933.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 897\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300123\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003c",
      "response_received": true,
      "response_size": 1149,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300123/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 949,
      "duration_ms": 78,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300214/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300214/receipt HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 949\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300214\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003eProin nam fringilla litora porttitor vulputate cras libero mollis vel, nisl cursus vestibulum hendrerit laoreet quis tellus turpis, natoque porta vitae eleifend erat dictum aliquet taciti.\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-615252010.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 949\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300214\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003c",
      "response_received": true,
      "response_size": 1201,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300214/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 981,
      "duration_ms": 66,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300327/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300327/receipt HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 981\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300327\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003eLacus tincidunt et mollis suscipit ornare aenean cras duis fusce cursus, auctor sollicitudin ac leo tellus consequat mattis eget magnis venenatis ultrices, tempus vitae vestibulum porttitor sapien ad natoque cubilia sem.\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-786201394.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 981\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300327\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003c",
      "response_received": true,
      "response_size": 1233,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300327/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 913,
      "duration_ms": 79,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300481/receipt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300481/receipt HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 913\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300481\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003ccode class=\"text-white\"\u003eRisus class auctor feugiat sagittis aliquet viverra, molestie maecenas magnis etiam lacinia malesuada imperdiet, vel suspendisse magna sed pellentesque.\u003c/code\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-footer bg-dark\"\u003e\n    \u003cbutton type=\"button\" class=\"btn btn-secondary\" data-dismiss=\"modal\"\u003eClose\u003c/button\u003e\n\u003c/div\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3444701294.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 913\r\n\r\n\u003c!-- receipt.html --\u003e\n\u003cdiv class=\"modal-header bg-dark text-white\"\u003e\n    \u003ch5 class=\"modal-title\" id=\"receiptModalLabel\"\u003eReceipt\u003c/h5\u003e\n    \u003cbutton type=\"button\" class=\"close text-white\" data-dismiss=\"modal\" aria-label=\"Close\"\u003e\n        \u003cspan aria-hidden=\"true\"\u003e\u0026times;\u003c/span\u003e\n    \u003c/button\u003e\n\u003c/div\u003e\n\u003cdiv class=\"modal-body bg-dark text-white\"\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row\"\u003e\n            \u003cdiv class=\"col\"\u003e\n                \u003cp\u003e\u003cstrong\u003eOrder ID:\u003c/strong\u003e 300481\u003c/p\u003e\n                \u003chr style=\"border-color: #ffffff;\"\u003e \n                \u003c",
      "response_received": true,
      "response_size": 1165,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300481/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 85,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300122/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300122/receipt HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2901504109.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300122/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 39,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300124/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300124/receipt HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2952868818.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 20

... [truncated 409 tokens, 39890 bytes and 671 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

Bsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-879473496.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300999/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 34,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/1/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/1/receipt HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 261,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1568007176.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 354,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/1/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/abc/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/abc/receipt HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 263,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1689483919.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:31:39 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/abc/receipt"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-2160419739.txt",
  "request_completed_count": 9,
  "request_count": 9,
  "request_sent_count": 9,
  "response_received_count": 9,
  "status_code_distribution": {
    "200": 4,
    "401": 4,
    "404": 1
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 9 requests, concurrent=5 ===
[info] [1/9] http://127.0.0.1:32905/order/300123/receipt -> status=200, body=897 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/9] http://127.0.0.1:32905/order/300327/receipt -> status=200, body=981 bytes, duration=66ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/9] http://127.0.0.1:32905/order/300214/receipt -> status=200, body=949 bytes, duration=78ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/9] http://127.0.0.1:32905/order/300481/receipt -> status=200, body=913 bytes, duration=79ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/9] http://127.0.0.1:32905/order/300122/receipt -> status=401, body=93 bytes, duration=85ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/9] http://127.0.0.1:32905/order/300124/receipt -> status=401, body=93 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/9] http://127.0.0.1:32905/order/300999/receipt -> status=401, body=93 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/9] http://127.0.0.1:32905/order/abc/receipt -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/9] http://127.0.0.1:32905/order/1/receipt -> status=401, body=93 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-2160419739.txt
[info] === Batch Request Summary ===
Total: 9, Sent: 9, Responses: 9, Filtered: 0, Transport errors: 0
Status distribution: map[200:4 401:4 404:1]

--- Request #1 ---
URL: http://127.0.0.1:32905/order/300123/receipt
Path: /order/300123/receipt
HTTPS: false
Status: 200
Size: 897 bytes
Duration: 48ms
request #1 packet (preview):
GET /order/300123/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-609958933.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 897

<!-- receipt.html -->
<div class="modal-header bg-dark text-white">
    <h5 class="modal-title" id="receiptModalLabel">Receipt</h5>
    <button type="button" class="close text-white" data-dismiss="modal" aria-label="Close">
        <span aria-hidden="true">&times;</span>
    </button>
</div>
<div class="modal-body bg-dark text-white">
    <div class="container">
        <div class="row">
            <div class="col">
                <p><strong>Order ID:</strong> 300123</p>
                <hr style="border-color: #ffffff;"> 
                <

--- Request #2 ---
URL: http://127.0.0.1:32905/order/300214/receipt
Path: /order/300214/receipt
HTTPS: false
Status: 200
Size: 949 bytes
Duration: 78ms
request #2 packet (preview):
GET /order/300214/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-615252010.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 949

<!-- receipt.html -->
<div class="modal-header bg-dark text-white">
    <h5 class="modal-title" id="receiptModalLabel">Receipt</h5>
    <button type="button" class="close text-white" data-dismiss="modal" aria-label="Close">
        <span aria-hidden="true">&times;</span>
    </button>
</div>
<div class="modal-body bg-dark text-white">
    <div class="container">
        <div class="row">
            <div class="col">
                <p><strong>Order ID:</strong> 300214</p>
                <hr style="border-color: #ffffff;"> 
                <

--- Request #3 ---
URL: http://127.0.0.1:32905/order/300327/receipt
Path: /order/300327/receipt
HTTPS: false
Status: 200
Size: 981 bytes
Duration: 66ms
request #3 packet (preview):
GET /order/300327/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-786201394.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 981

<!-- receipt.html -->
<div class="modal-header bg-dark text-white">
    <h5 class="modal-title" id="receiptModalLabel">Receipt</h5>
    <button type="button" class="close text-white" data-dismiss="modal" aria-label="Close">
        <span aria-hidden="true">&times;</span>
    </button>
</div>
<div class="modal-body bg-dark text-white">
    <div class="container">
        <div class="row">
            <div class="col">
                <p><strong>Order ID:</strong> 300327</p>
                <hr style="border-color: #ffffff;"> 
                <

--- Request #4 ---
URL: http://127.0.0.1:32905/order/300481/receipt
Path: /order/300481/receipt
HTTPS: false
Status: 200
Size: 913 bytes
Duration: 79ms
request #4 packet (preview):
GET /order/300481/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3444701294.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 913

<!-- receipt.html -->
<div class="modal-header bg-dark text-white">
    <h5 class="modal-title" id="receiptModalLabel">Receipt</h5>
    <button type="button" class="close text-white" data-dismiss="modal" aria-label="Close">
        <span aria-hidden="true">&times;</span>
    </button>
</div>
<div class="modal-body bg-dark text-white">
    <div class="container">
        <div class="row">
            <div class="col">
                <p><strong>Order ID:</strong> 300481</p>
                <hr style="border-color: #ffffff;"> 
                <

--- Request #5 ---
URL: http://127.0.0.1:32905/order/300122/receipt
Path: /order/300122/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 85ms
request #5 packet (preview):
GET /order/300122/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2901504109.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.

--- Request #6 ---
URL: http://127.0.0.1:32905/order/300124/receipt
Path: /order/300124/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 39ms
request #6 packet (preview):
GET /order/300124/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2952868818.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.

--- Request #7 ---
URL: http://127.0.0.1:32905/order/300999/receipt
Path: /order/300999/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 25ms
request #7 packet (preview):
GET /order/300999/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-879473496.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.

--- Request #8 ---
URL: http://127.0.0.1:32905/order/1/receipt
Path: /order/1/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 34ms
request #8 packet (preview):
GET /order/1/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1568007176.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.

--- Request #9 ---
URL: http://127.0.0.1:32905/order/abc/receipt
Path: /order/abc/receipt
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 25ms
request #9 packet (preview):
GET /order/abc/receipt HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1689483919.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:31:39 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /order/300123/receipt | 200 | 897 | 48ms | 
2 | /order/300214/receipt | 200 | 949 | 78ms | 
3 | /order/300327/receipt | 200 | 981 | 66ms | 
4 | /order/300481/receipt | 200 | 913 | 79ms | 
5 | /order/300122/receipt | 401 | 93 | 85ms | 
6 | /order/300124/receipt | 401 | 93 | 39ms | 
7 | /order/300999/receipt | 401 | 93 | 25ms | 
8 | /order/1/receipt | 401 | 93 | 34ms | 
9 | /order/abc/receipt | 404 | 207 | 25ms | 

[info] multi-packet summary: requests=9, sent=9, responses=9, filtered=0, errors=0, status=map[200:4 401:4 404:1]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/4_do_http_request_fuzz_order_receipt/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/4_do_http_request_fuzz_order_receipt/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/4_do_http_request_fuzz_order_receipt/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/4_do_http_request_fuzz_order_receipt/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/4_do_http_request_fuzz_order_receipt/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/4_do_http_request_fuzz_order_receipt/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/4_do_http_request_fuzz_order_receipt/manifest.json)
