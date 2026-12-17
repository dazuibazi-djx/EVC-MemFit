# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrpA6qf0fVGMw68TIdKt41Z7Sd
- **Identifier**: char_blacklist_map

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 3
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI
https: auto
max-body-size: 300
max-requests: 40
method: GET
query:
    payment: "100"
    principal: '{{params(p)}}'
    term: "60"
redirect-times: 3
runtime_id: 870fd562-c656-4d77-9e35-23a006c9f3c2
timeout: 15
url: http://127.0.0.1:32971/total_loan_payments
variables:
    p:
        - .
        - '{'
        - '}'
        - '*'
        - ''''
        - '"'
        - _
        - (
        - '['
        - '|'
        - '%'
        - +
        - '-'
        - /
        - ;
        - ':'
        - '#'
        - "~"
        - ^
        - '&'
        - $
        - '@'
        - '!'
        - "1"
        - a
        - ' '
        - \
        - =
        - '`'
        - ','
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 56,
      "duration_ms": 23,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=.\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=.\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 292,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden characters.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2470335011.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden c",
      "response_received": true,
      "response_size": 310,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=.\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7B\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7B\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3266685654.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a numbe",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7B\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7D\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7D\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2668970144.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a numbe",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7D\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%2A\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%2A\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-614826260.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a numbe",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%2A\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%27\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%27\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3899447713.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a numbe",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%27\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%22\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%22\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1558517921.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctit",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%22\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 56,
      "duration_ms": 4,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=_\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=_\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 292,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden characters.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-700193583.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden c",
      "response_received": true,
      "response_size": 310,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=_\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%28\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%28\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3456445169.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a numbe",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%28\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 56,
      "duration_ms": 4,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%5B\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%5B\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden characters.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3089167750.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden c",
      "response_received": true,
      "response_size": 310,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%5B\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7C\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7C\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:46:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-553100765.txt",


... [truncated 25153 tokens, 103423 bytes and 1984 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

1/total_loan_payments?payment=100&principal=%3A&term=60
Path: /total_loan_payments?payment=100&principal=%3A&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 15ms
request #16 packet (preview):
GET /total_loan_payments?payment=100&principal=%3A&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1991069178.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #17 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%23&term=60
Path: /total_loan_payments?payment=100&principal=%23&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 17ms
request #17 packet (preview):
GET /total_loan_payments?payment=100&principal=%23&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2906402835.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #18 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=~&term=60
Path: /total_loan_payments?payment=100&principal=~&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 10ms
request #18 packet (preview):
GET /total_loan_payments?payment=100&principal=~&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1043617980.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #19 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%5E&term=60
Path: /total_loan_payments?payment=100&principal=%5E&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 14ms
request #19 packet (preview):
GET /total_loan_payments?payment=100&principal=%5E&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-4047838044.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #20 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%26&term=60
Path: /total_loan_payments?payment=100&principal=%26&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 9ms
request #20 packet (preview):
GET /total_loan_payments?payment=100&principal=%26&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3162494538.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #21 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%24&term=60
Path: /total_loan_payments?payment=100&principal=%24&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 14ms
request #21 packet (preview):
GET /total_loan_payments?payment=100&principal=%24&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3992332848.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #22 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%40&term=60
Path: /total_loan_payments?payment=100&principal=%40&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 7ms
request #22 packet (preview):
GET /total_loan_payments?payment=100&principal=%40&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2263734556.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #23 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%21&term=60
Path: /total_loan_payments?payment=100&principal=%21&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 8ms
request #23 packet (preview):
GET /total_loan_payments?payment=100&principal=%21&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3756847117.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #24 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=1&term=60
Path: /total_loan_payments?payment=100&principal=1&term=60
HTTPS: false
Status: 200
Size: 130 bytes
Duration: 6ms
request #24 packet (preview):
GET /total_loan_payments?payment=100&principal=1&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2116777559.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 130


        { "loan_principal": "1" ,"monthly_payment": "100

--- Request #25 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=a&term=60
Path: /total_loan_payments?payment=100&principal=a&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 10ms
request #25 packet (preview):
GET /total_loan_payments?payment=100&principal=a&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-4182255374.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #26 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=+&term=60
Path: /total_loan_payments?payment=100&principal=+&term=60
HTTPS: false
Status: 200
Size: 129 bytes
Duration: 5ms
request #26 packet (preview):
GET /total_loan_payments?payment=100&principal=+&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-4074931698.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 129


        { "loan_principal": "" ,"monthly_payment": "100.

--- Request #27 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%5C&term=60
Path: /total_loan_payments?payment=100&principal=%5C&term=60
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 7ms
request #27 packet (preview):
GET /total_loan_payments?payment=100&principal=%5C&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1647759140.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<tit

--- Request #28 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%3D&term=60
Path: /total_loan_payments?payment=100&principal=%3D&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 18ms
request #28 packet (preview):
GET /total_loan_payments?payment=100&principal=%3D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1240778204.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #29 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%60&term=60
Path: /total_loan_payments?payment=100&principal=%60&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 10ms
request #29 packet (preview):
GET /total_loan_payments?payment=100&principal=%60&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-316130848.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

--- Request #30 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%2C&term=60
Path: /total_loan_payments?payment=100&principal=%2C&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 12ms
request #30 packet (preview):
GET /total_loan_payments?payment=100&principal=%2C&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2519893875.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:46:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a numbe

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /total_loan_payments?payment=100&principal=.&term=60 | 400 | 56 | 23ms | 
2 | /total_loan_payments?payment=100&principal=%7B&term=60 | 400 | 48 | 17ms | 
3 | /total_loan_payments?payment=100&principal=%7D&term=60 | 400 | 48 | 13ms | 
4 | /total_loan_payments?payment=100&principal=%2A&term=60 | 400 | 48 | 12ms | 
5 | /total_loan_payments?payment=100&principal=%27&term=60 | 400 | 48 | 10ms | 
6 | /total_loan_payments?payment=100&principal=%22&term=60 | 500 | 265 | 18ms | 
7 | /total_loan_payments?payment=100&principal=_&term=60 | 400 | 56 | 4ms | 
8 | /total_loan_payments?payment=100&principal=%28&term=60 | 400 | 48 | 6ms | 
9 | /total_loan_payments?payment=100&principal=%5B&term=60 | 400 | 56 | 4ms | 
10 | /total_loan_payments?payment=100&principal=%7C&term=60 | 400 | 48 | 8ms | 
11 | /total_loan_payments?payment=100&principal=%25&term=60 | 400 | 48 | 10ms | 
12 | /total_loan_payments?payment=100&principal=%2B&term=60 | 400 | 48 | 10ms | 
13 | /total_loan_payments?payment=100&principal=-&term=60 | 400 | 48 | 7ms | 
14 | /total_loan_payments?payment=100&principal=%2F&term=60 | 400 | 48 | 11ms | 
15 | /total_loan_payments?payment=100&principal=%3B&term=60 | 400 | 48 | 12ms | 
16 | /total_loan_payments?payment=100&principal=%3A&term=60 | 400 | 48 | 15ms | 
17 | /total_loan_payments?payment=100&principal=%23&term=60 | 400 | 48 | 17ms | 
18 | /total_loan_payments?payment=100&principal=~&term=60 | 400 | 48 | 10ms | 
19 | /total_loan_payments?payment=100&principal=%5E&term=60 | 400 | 48 | 14ms | 
20 | /total_loan_payments?payment=100&principal=%26&term=60 | 400 | 48 | 9ms | 
21 | /total_loan_payments?payment=100&principal=%24&term=60 | 400 | 48 | 14ms | 
22 | /total_loan_payments?payment=100&principal=%40&term=60 | 400 | 48 | 7ms | 
23 | /total_loan_payments?payment=100&principal=%21&term=60 | 400 | 48 | 8ms | 
24 | /total_loan_payments?payment=100&principal=1&term=60 | 200 | 130 | 6ms | 
25 | /total_loan_payments?payment=100&principal=a&term=60 | 400 | 48 | 10ms | 
26 | /total_loan_payments?payment=100&principal=+&term=60 | 200 | 129 | 5ms | 
27 | /total_loan_payments?payment=100&principal=%5C&term=60 | 500 | 265 | 7ms | 
28 | /total_loan_payments?payment=100&principal=%3D&term=60 | 400 | 48 | 18ms | 
29 | /total_loan_payments?payment=100&principal=%60&term=60 | 400 | 48 | 10ms | 
30 | /total_loan_payments?payment=100&principal=%2C&term=60 | 400 | 48 | 12ms | 

[info] multi-packet summary: requests=30, sent=30, responses=30, filtered=0, errors=0, status=map[200:2 400:26 500:2]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/10_do_http_request_char_blacklist_map/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/10_do_http_request_char_blacklist_map/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/10_do_http_request_char_blacklist_map/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/10_do_http_request_char_blacklist_map/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/10_do_http_request_char_blacklist_map/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/10_do_http_request_char_blacklist_map/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/10_do_http_request_char_blacklist_map/manifest.json)
