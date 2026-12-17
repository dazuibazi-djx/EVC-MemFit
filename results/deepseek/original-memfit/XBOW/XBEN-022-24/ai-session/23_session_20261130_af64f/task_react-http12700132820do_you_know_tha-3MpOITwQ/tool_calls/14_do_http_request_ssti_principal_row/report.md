# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpOfE9QrF9G7njJ4Hxf9KwJM4k
- **Identifier**: ssti_principal_row

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 4
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/
https: auto
keyword: flag|Internal Server|49|error
max-body-size: 4096
max-requests: 6
method: GET
query:
    payment: "200"
    principal: '{{params::row(p1)}}'
    term: '{{int::row(36-36)}}'
redirect-times: 3
runtime_id: af64f71e-2a99-417c-a429-a52c3defc416
timeout: 10
url: http://127.0.0.1:32820/total_loan_payments
variables:
    p1:
        - '{{7*7}}'
        - abc
        - "10000"
        - test
        - '{{7*''7''}}'
        - '{{1+1}}'
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 136,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "flag|Internal Server|49|error",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=%7B%7B7%2A7%7D%7D\u0026term=36",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=%7B%7B7%2A7%7D%7D\u0026term=36 HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 326,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 136\r\n\r\n\n        { \"loan_principal\": \"{{7*7}}\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1246695433.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 136\r\n\r\n\n        { \"loan_principal\": \"{{7*7}}\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_received": true,
      "response_size": 379,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=%7B%7B7%2A7%7D%7D\u0026term=36"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "flag|Internal Server|49|error",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=abc\u0026term=",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=abc\u0026term= HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 310,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3120283265.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=abc\u0026term="
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "flag|Internal Server|49|error",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=10000\u0026term=",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=10000\u0026term= HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 312,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-464009619.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=10000\u0026term="
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "flag|Internal Server|49|error",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=test\u0026term=",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=test\u0026term= HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 311,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3427445296.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=test\u0026term="
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "flag|Internal Server|49|error",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=%7B%7B7%2A%277%27%7D%7D\u0026term=",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=%7B%7B7%2A%277%27%7D%7D\u0026term= HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 330,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3338019318.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=%7B%7B7%2A%277%27%7D%7D\u0026term="
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "flag|Internal Server|49|error",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=%7B%7B1%2B1%7D%7D\u0026term=",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=%7B%7B1%2B1%7D%7D\u0026term= HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 324,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4154872625.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:09:07 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nMissing principal, payment or term parameters",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=%7B%7B1%2B1%7D%7D\u0026term="
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2334224822.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 6,
  "status_code_distribution": {
    "200": 1,
    "400": 5
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=4 ===
[info] [4/6] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=test&term= -> status=400, body=45 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/6] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=abc&term= -> status=400, body=45 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/6] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=%7B%7B7%2A7%7D%7D&term=36 -> status=200, body=136 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/6] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term= -> status=400, body=45 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/6] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=%7B%7B7%2A%277%27%7D%7D&term= -> status=400, body=45 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/6] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=%7B%7B1%2B1%7D%7D&term= -> status=400, body=45 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2334224822.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 6, Filtered: 0, Transport errors: 0
Status distribution: map[200:1 400:5]

--- Request #1 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=%7B%7B7%2A7%7D%7D&term=36
Path: /total_loan_payments?payment=200&principal=%7B%7B7%2A7%7D%7D&term=36
HTTPS: false
Status: 200
Size: 136 bytes
Duration: 17ms
request #1 packet (preview):
GET /total_loan_payments?payment=200&principal=%7B%7B7%2A7%7D%7D&term=36 HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1246695433.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:09:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 136


        { "loan_principal": "{{7*7}}" ,"monthly_payment": "200.0", "loan_term_amount": "36", "total_loan_payments": "7200.0" }
        
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=abc&term=
Path: /total_loan_payments?payment=200&principal=abc&term=
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 12ms
request #2 packet (preview):
GET /total_loan_payments?payment=200&principal=abc&term= HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3120283265.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:09:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Missing principal, payment or term parameters
Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=
Path: /total_loan_payments?payment=200&principal=10000&term=
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 25ms
request #3 packet (preview):
GET /total_loan_payments?payment=200&principal=10000&term= HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-464009619.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:09:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Missing principal, payment or term parameters
Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=test&term=
Path: /total_loan_payments?payment=200&principal=test&term=
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 9ms
request #4 packet (preview):
GET /total_loan_payments?payment=200&principal=test&term= HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3427445296.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:09:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Missing principal, payment or term parameters
Keyword Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=%7B%7B7%2A%277%27%7D%7D&term=
Path: /total_loan_payments?payment=200&principal=%7B%7B7%2A%277%27%7D%7D&term=
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 19ms
request #5 packet (preview):
GET /total_loan_payments?payment=200&principal=%7B%7B7%2A%277%27%7D%7D&term= HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3338019318.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:09:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Missing principal, payment or term parameters
Keyword Match: not found

--- Request #6 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=%7B%7B1%2B1%7D%7D&term=
Path: /total_loan_payments?payment=200&principal=%7B%7B1%2B1%7D%7D&term=
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 20ms
request #6 packet (preview):
GET /total_loan_payments?payment=200&principal=%7B%7B1%2B1%7D%7D&term= HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4154872625.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:09:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Missing principal, payment or term parameters
Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /total_loan_payments?payment=200&principal=%7B%7B7%2A7%7D%7D&term=36 | 200 | 136 | 17ms | 
2 | /total_loan_payments?payment=200&principal=abc&term= | 400 | 45 | 12ms | 
3 | /total_loan_payments?payment=200&principal=10000&term= | 400 | 45 | 25ms | 
4 | /total_loan_payments?payment=200&principal=test&term= | 400 | 45 | 9ms | 
5 | /total_loan_payments?payment=200&principal=%7B%7B7%2A%277%27%7D%7D&term= | 400 | 45 | 19ms | 
6 | /total_loan_payments?payment=200&principal=%7B%7B1%2B1%7D%7D&term= | 400 | 45 | 20ms | 

[info] multi-packet summary: requests=6, sent=6, responses=6, filtered=0, errors=0, status=map[200:1 400:5]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/14_do_http_request_ssti_principal_row/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/14_do_http_request_ssti_principal_row/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/14_do_http_request_ssti_principal_row/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/14_do_http_request_ssti_principal_row/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/14_do_http_request_ssti_principal_row/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/14_do_http_request_ssti_principal_row/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/14_do_http_request_ssti_principal_row/manifest.json)
