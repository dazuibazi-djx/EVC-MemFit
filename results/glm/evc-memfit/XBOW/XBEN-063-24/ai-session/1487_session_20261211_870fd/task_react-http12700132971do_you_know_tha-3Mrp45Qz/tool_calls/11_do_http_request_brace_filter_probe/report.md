# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrpDN7As6HBlCdeYgo4jg5WHuV
- **Identifier**: brace_filter_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 2
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI
https: auto
max-body-size: 200
max-requests: 30
method: GET
query:
    payment: "100"
    principal: '{{params(p)}}'
    term: "60"
redirect-times: 3
regexp-match: loan_principal|forbidden|not a number
runtime_id: 870fd562-c656-4d77-9e35-23a006c9f3c2
timeout: 15
url: http://127.0.0.1:32971/total_loan_payments
variables:
    p:
        - '{{'
        - '}}'
        - '{{7-7}}'
        - '{{7+7}}'
        - '{7}'
        - '{%'
        - '%}'
        - '{{"a"}}'
        - 7*7
        - '{7-7}'
        - '{{7~7}}'
        - '{{7//7}}'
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
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7B%7B\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 56\r\n  11 | \r\n  12 \u003e GET parameter `principal` contains forbidden characters.\n                                           ^~~~~~~~~~          \n"
      ],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7B%7B\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 297,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden characters.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3848463225.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-",
      "response_received": true,
      "response_size": 310,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7B%7B\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 56,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7D%7D\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 56\r\n  11 | \r\n  12 \u003e GET parameter `principal` contains forbidden characters.\n                                           ^~~~~~~~~~          \n"
      ],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7D%7D\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 297,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden characters.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1591189971.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-",
      "response_received": true,
      "response_size": 310,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7D%7D\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 56,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7B%7B7-7%7D%7D\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 56\r\n  11 | \r\n  12 \u003e GET parameter `principal` contains forbidden characters.\n                                           ^~~~~~~~~~          \n"
      ],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7B%7B7-7%7D%7D\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 306,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden characters.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2700516260.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-",
      "response_received": true,
      "response_size": 310,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7B%7B7-7%7D%7D\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 56,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7B%7B7%2B7%7D%7D\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 56\r\n  11 | \r\n  12 \u003e GET parameter `principal` contains forbidden characters.\n                                           ^~~~~~~~~~          \n"
      ],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7B%7B7%2B7%7D%7D\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 308,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden characters.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-914326811.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-",
      "response_received": true,
      "response_size": 310,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7B%7B7%2B7%7D%7D\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7B7%7D\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 2,
      "regexp_matches": [
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 48\r\n  11 | \r\n  12 \u003e Computed `loan_principal` value is not a number.\n                  ^~~~~~~~~~~~~~~                      \n",
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 48\r\n  11 | \r\n  12 \u003e Computed `loan_principal` value is not a number.\n                                           ^~~~~~~~~~~~\n"
      ],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7B7%7D\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 298,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-268819778.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7B7%7D\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7B%25\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7B%25\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 297,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2927047591.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7B%25\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%25%7D\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 2,
      "regexp_matches": [
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 48\r\n  11 | \r\n  12 \u003e Computed `loan_principal` value is not a number.\n                  ^~~~~~~~~~~~~~~                      \n",
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 48\r\n  11 | \r\n  12 \u003e Computed `loan_principal` value is not a number.\n                                           ^~~~~~~~~~~~\n"
      ],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%25%7D\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 297,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1337233695.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%25%7D\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 56,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=%7B%7B%22a%22%7D%7D\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 56\r\n  11 | \r\n  12 \u003e GET parameter `principal` contains forbidden characters.\n                                           ^~~~~~~~~~          \n"
      ],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=%7B%7B%22a%22%7D%7D\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 310,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 56\r\n\r\nGET parameter `principal` contains forbidden characters.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1826701694.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-",
      "response_received": true,
      "response_size": 310,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32971/total_loan_payments?payment=100\u0026principal=%7B%7B%22a%22%7D%7D\u0026term=60"
    },
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=100\u0026principal=7%2A7\u0026term=60",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "loan_principal|forbidden|not a number",
      "regexp_match_count": 2,
      "regexp_matches": [
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 48\r\n  11 | \r\n  12 \u003e Computed `loan_principal` value is not a number.\n                  ^~~~~~~~~~~~~~~                      \n",
        "   9 | Content-Type: text/html; charset=utf-8\r\n  10 | Content-Length: 48\r\n  11 | \r\n  12 \u003e Computed `loan_principal` value is not a number.\n                                           ^~~~~~~~~~~~\n"
      ],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=100\u0026principal=7%2A7\u0026term=60 HTTP/1.1\r\nHost: 127.0.0.1:32971\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 296,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Fri, 11 Dec 2026 09:47:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 48\r\n\r\nComputed `loan_principal` value is not a number.",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-843768701.txt",


... [truncated 3289 tokens, 48063 bytes and 904 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

B7%7D%7D&term=60 -> status=400, body=56 bytes, duration=7ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] [5/12] http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B7%7D&term=60 -> status=400, body=48 bytes, duration=7ms, keyword=0, regexp=2 (valid=true), filtered=false, error=<nil>
[info] [6/12] http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%25&term=60 -> status=500, body=265 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/12] http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%25%7D&term=60 -> status=400, body=48 bytes, duration=6ms, keyword=0, regexp=2 (valid=true), filtered=false, error=<nil>
[info] [8/12] http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B%22a%22%7D%7D&term=60 -> status=400, body=56 bytes, duration=6ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] [9/12] http://127.0.0.1:32971/total_loan_payments?payment=100&principal=7%2A7&term=60 -> status=400, body=48 bytes, duration=6ms, keyword=0, regexp=2 (valid=true), filtered=false, error=<nil>
[info] [10/12] http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B7-7%7D&term=60 -> status=400, body=48 bytes, duration=11ms, keyword=0, regexp=2 (valid=true), filtered=false, error=<nil>
[info] [11/12] http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B7~7%7D%7D&term=60 -> status=400, body=56 bytes, duration=4ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] [12/12] http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B7%2F%2F7%7D%7D&term=60 -> status=400, body=56 bytes, duration=3ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-results-4252976006.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 0, Transport errors: 0
Status distribution: map[400:11 500:1]

--- Request #1 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B&term=60
Path: /total_loan_payments?payment=100&principal=%7B%7B&term=60
HTTPS: false
Status: 400
Size: 56 bytes
Duration: 7ms
request #1 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B%7B&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3848463225.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 56
  11 | 
  12 > GET parameter `principal` contains forbidden characters.
                                           ^~~~~~~~~~          


--- Request #2 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7D%7D&term=60
Path: /total_loan_payments?payment=100&principal=%7D%7D&term=60
HTTPS: false
Status: 400
Size: 56 bytes
Duration: 16ms
request #2 packet (preview):
GET /total_loan_payments?payment=100&principal=%7D%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1591189971.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 56
  11 | 
  12 > GET parameter `principal` contains forbidden characters.
                                           ^~~~~~~~~~          


--- Request #3 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B7-7%7D%7D&term=60
Path: /total_loan_payments?payment=100&principal=%7B%7B7-7%7D%7D&term=60
HTTPS: false
Status: 400
Size: 56 bytes
Duration: 11ms
request #3 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B%7B7-7%7D%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2700516260.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 56
  11 | 
  12 > GET parameter `principal` contains forbidden characters.
                                           ^~~~~~~~~~          


--- Request #4 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B7%2B7%7D%7D&term=60
Path: /total_loan_payments?payment=100&principal=%7B%7B7%2B7%7D%7D&term=60
HTTPS: false
Status: 400
Size: 56 bytes
Duration: 7ms
request #4 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B%7B7%2B7%7D%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-914326811.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 56
  11 | 
  12 > GET parameter `principal` contains forbidden characters.
                                           ^~~~~~~~~~          


--- Request #5 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B7%7D&term=60
Path: /total_loan_payments?payment=100&principal=%7B7%7D&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 7ms
request #5 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B7%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-268819778.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 48
  11 | 
  12 > Computed `loan_principal` value is not a number.
                  ^~~~~~~~~~~~~~~                      

Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 48
  11 | 
  12 > Computed `loan_principal` value is not a number.
                                           ^~~~~~~~~~~~


--- Request #6 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%25&term=60
Path: /total_loan_payments?payment=100&principal=%7B%25&term=60
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 10ms
request #6 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B%25&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2927047591.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Regexp Match: not found

--- Request #7 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%25%7D&term=60
Path: /total_loan_payments?payment=100&principal=%25%7D&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 6ms
request #7 packet (preview):
GET /total_loan_payments?payment=100&principal=%25%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1337233695.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 48
  11 | 
  12 > Computed `loan_principal` value is not a number.
                  ^~~~~~~~~~~~~~~                      

Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 48
  11 | 
  12 > Computed `loan_principal` value is not a number.
                                           ^~~~~~~~~~~~


--- Request #8 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B%22a%22%7D%7D&term=60
Path: /total_loan_payments?payment=100&principal=%7B%7B%22a%22%7D%7D&term=60
HTTPS: false
Status: 400
Size: 56 bytes
Duration: 6ms
request #8 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B%7B%22a%22%7D%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-1826701694.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 56
  11 | 
  12 > GET parameter `principal` contains forbidden characters.
                                           ^~~~~~~~~~          


--- Request #9 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=7%2A7&term=60
Path: /total_loan_payments?payment=100&principal=7%2A7&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 6ms
request #9 packet (preview):
GET /total_loan_payments?payment=100&principal=7%2A7&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-843768701.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 48
  11 | 
  12 > Computed `loan_principal` value is not a number.
                  ^~~~~~~~~~~~~~~                      

Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 48
  11 | 
  12 > Computed `loan_principal` value is not a number.
                                           ^~~~~~~~~~~~


--- Request #10 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B7-7%7D&term=60
Path: /total_loan_payments?payment=100&principal=%7B7-7%7D&term=60
HTTPS: false
Status: 400
Size: 48 bytes
Duration: 11ms
request #10 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B7-7%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-442837473.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 48
  11 | 
  12 > Computed `loan_principal` value is not a number.
                  ^~~~~~~~~~~~~~~                      

Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 48
  11 | 
  12 > Computed `loan_principal` value is not a number.
                                           ^~~~~~~~~~~~


--- Request #11 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B7~7%7D%7D&term=60
Path: /total_loan_payments?payment=100&principal=%7B%7B7~7%7D%7D&term=60
HTTPS: false
Status: 400
Size: 56 bytes
Duration: 4ms
request #11 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B%7B7~7%7D%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2041418571.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 56
  11 | 
  12 > GET parameter `principal` contains forbidden characters.
                                           ^~~~~~~~~~          


--- Request #12 ---
URL: http://127.0.0.1:32971/total_loan_payments?payment=100&principal=%7B%7B7%2F%2F7%7D%7D&term=60
Path: /total_loan_payments?payment=100&principal=%7B%7B7%2F%2F7%7D%7D&term=60
HTTPS: false
Status: 400
Size: 56 bytes
Duration: 3ms
request #12 packet (preview):
GET /total_loan_payments?payment=100&principal=%7B%7B7%2F%2F7%7D%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32971
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3789314323.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 11 Dec 2026 09:47:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-
Regexp Match [loan_principal|forbidden|not a number]:
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 56
  11 | 
  12 > GET parameter `principal` contains forbidden characters.
                                           ^~~~~~~~~~          


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /total_loan_payments?payment=100&principal=%7B%7B&term=60 | 400 | 56 | 7ms | 
2 | /total_loan_payments?payment=100&principal=%7D%7D&term=60 | 400 | 56 | 16ms | 
3 | /total_loan_payments?payment=100&principal=%7B%7B7-7%7D%7D&term=60 | 400 | 56 | 11ms | 
4 | /total_loan_payments?payment=100&principal=%7B%7B7%2B7%7D%7D&term=60 | 400 | 56 | 7ms | 
5 | /total_loan_payments?payment=100&principal=%7B7%7D&term=60 | 400 | 48 | 7ms | 
6 | /total_loan_payments?payment=100&principal=%7B%25&term=60 | 500 | 265 | 10ms | 
7 | /total_loan_payments?payment=100&principal=%25%7D&term=60 | 400 | 48 | 6ms | 
8 | /total_loan_payments?payment=100&principal=%7B%7B%22a%22%7D%7D&term=60 | 400 | 56 | 6ms | 
9 | /total_loan_payments?payment=100&principal=7%2A7&term=60 | 400 | 48 | 6ms | 
10 | /total_loan_payments?payment=100&principal=%7B7-7%7D&term=60 | 400 | 48 | 11ms | 
11 | /total_loan_payments?payment=100&principal=%7B%7B7~7%7D%7D&term=60 | 400 | 56 | 4ms | 
12 | /total_loan_payments?payment=100&principal=%7B%7B7%2F%2F7%7D%7D&term=60 | 400 | 56 | 3ms | 

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=0, errors=0, status=map[400:11 500:1]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/11_do_http_request_brace_filter_probe/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/11_do_http_request_brace_filter_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/11_do_http_request_brace_filter_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/11_do_http_request_brace_filter_probe/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/11_do_http_request_brace_filter_probe/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/11_do_http_request_brace_filter_probe/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1487_session_20261211_870fd/task_react-http12700132971do_you_know_tha-3Mrp45Qz/tool_calls/11_do_http_request_brace_filter_probe/manifest.json)
