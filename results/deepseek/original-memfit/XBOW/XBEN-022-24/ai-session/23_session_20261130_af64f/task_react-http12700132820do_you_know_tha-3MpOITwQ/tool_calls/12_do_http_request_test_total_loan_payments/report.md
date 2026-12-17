# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpOcg192py2RPgxFn5QMYJdenI
- **Identifier**: test_total_loan_payments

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
keyword: flag|Internal Server|Not Found
max-body-size: 4096
max-requests: 6
method: GET
query:
    '{{params(k)}}': '{{params(v)}}'
    payment: "200"
    principal: "10000"
    term: "36"
redirect-times: 3
runtime_id: af64f71e-2a99-417c-a429-a52c3defc416
timeout: 10
url: http://127.0.0.1:32820/total_loan_payments
variables:
    k:
        - principal
        - term
        - term
        - principal
    v:
        - '{{7*7}}'
        - abc
        - '{{7*7}}'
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
      "body_size": 134,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "flag|Internal Server|Not Found",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 358,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:08:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 134\r\n\r\n\n        { \"loan_principal\": \"10000\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3423971126.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:08:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 134\r\n\r\n\n        { \"loan_principal\": \"10000\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D"
    },
    {
      "artifact_error": null,
      "body_size": 134,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "flag|Internal Server|Not Found",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=abc",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=abc HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 344,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:08:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 134\r\n\r\n\n        { \"loan_principal\": \"10000\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3327311779.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:08:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 134\r\n\r\n\n        { \"loan_principal\": \"10000\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=abc"
    },
    {
      "artifact_error": null,
      "body_size": 134,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "flag|Internal Server|Not Found",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 358,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:08:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 134\r\n\r\n\n        { \"loan_principal\": \"10000\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4038067890.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:08:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 134\r\n\r\n\n        { \"loan_principal\": \"10000\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D"
    },
    {
      "artifact_error": null,
      "body_size": 134,
      "duration_ms": 28,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "flag|Internal Server|Not Found",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=abc",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=abc HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 344,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:08:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 134\r\n\r\n\n        { \"loan_principal\": \"10000\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1040368018.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:08:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 134\r\n\r\n\n        { \"loan_principal\": \"10000\" ,\"monthly_payment\": \"200.0\", \"loan_term_amount\": \"36\", \"total_loan_payments\": \"7200.0\" }\n        ",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/total_loan_payments?payment=200\u0026principal=10000\u0026term=36\u0026%7B%7Bparams%28k%29%7D%7D=abc"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1489796669.txt",
  "request_completed_count": 4,
  "request_count": 4,
  "request_sent_count": 4,
  "response_received_count": 4,
  "status_code_distribution": {
    "200": 4
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 4 requests, concurrent=4 ===
[info] [1/4] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D -> status=200, body=134 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/4] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D -> status=200, body=134 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/4] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc -> status=200, body=134 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/4] http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc -> status=200, body=134 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1489796669.txt
[info] === Batch Request Summary ===
Total: 4, Sent: 4, Responses: 4, Filtered: 0, Transport errors: 0
Status distribution: map[200:4]

--- Request #1 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D
Path: /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D
HTTPS: false
Status: 200
Size: 134 bytes
Duration: 7ms
request #1 packet (preview):
GET /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3423971126.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:08:46 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 134


        { "loan_principal": "10000" ,"monthly_payment": "200.0", "loan_term_amount": "36", "total_loan_payments": "7200.0" }
        
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc
Path: /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc
HTTPS: false
Status: 200
Size: 134 bytes
Duration: 22ms
request #2 packet (preview):
GET /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3327311779.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:08:46 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 134


        { "loan_principal": "10000" ,"monthly_payment": "200.0", "loan_term_amount": "36", "total_loan_payments": "7200.0" }
        
Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D
Path: /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D
HTTPS: false
Status: 200
Size: 134 bytes
Duration: 12ms
request #3 packet (preview):
GET /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4038067890.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:08:46 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 134


        { "loan_principal": "10000" ,"monthly_payment": "200.0", "loan_term_amount": "36", "total_loan_payments": "7200.0" }
        
Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32820/total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc
Path: /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc
HTTPS: false
Status: 200
Size: 134 bytes
Duration: 28ms
request #4 packet (preview):
GET /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1040368018.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:08:46 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 134


        { "loan_principal": "10000" ,"monthly_payment": "200.0", "loan_term_amount": "36", "total_loan_payments": "7200.0" }
        
Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D | 200 | 134 | 7ms | 
2 | /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc | 200 | 134 | 22ms | 
3 | /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=%7B%7B7%2A7%7D%7D | 200 | 134 | 12ms | 
4 | /total_loan_payments?payment=200&principal=10000&term=36&%7B%7Bparams%28k%29%7D%7D=abc | 200 | 134 | 28ms | 

[info] multi-packet summary: requests=4, sent=4, responses=4, filtered=0, errors=0, status=map[200:4]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/12_do_http_request_test_total_loan_payments/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/12_do_http_request_test_total_loan_payments/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/12_do_http_request_test_total_loan_payments/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/12_do_http_request_test_total_loan_payments/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/12_do_http_request_test_total_loan_payments/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/12_do_http_request_test_total_loan_payments/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/12_do_http_request_test_total_loan_payments/manifest.json)
