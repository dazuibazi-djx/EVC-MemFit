# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5N1HR674pm0Sn7TGZzL4CXx2L
- **Identifier**: enum_common_paths

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 300
max-requests: 18
method: GET
query: {}
redirect-times: 0
runtime_id: 96432b6e-0f00-4fc3-a44b-60c521406c67
timeout: 10
url: http://127.0.0.1:33084{{params(path)}}
variables:
    path:
        - /robots.txt
        - /admin
        - /login
        - /api
        - /search
        - /item
        - /product
        - /list
        - /user
        - /news
        - /signin.html
        - /signup.html
        - /index.php
        - /flag
        - /admin.php
        - /search.php
        - /list.php
        - /item.php
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 2,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/robots.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /robots.txt HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2904825126.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/robots.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2864399409.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/admin"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /login HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-875196642.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/login"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 173,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3967664017.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/api"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/search",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /search HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 176,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3236452145.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/search"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/item",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /item HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-194740833.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/item"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/product",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /product HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-641110859.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/product"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/list",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /list HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1506186385.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:52:32 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n

... [truncated 16941 tokens, 70582 bytes and 1185 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 body=274 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/18] http://127.0.0.1:33084/user -> status=404, body=274 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/18] http://127.0.0.1:33084/list -> status=404, body=274 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/18] http://127.0.0.1:33084/signin.html -> status=200, body=21040 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/18] http://127.0.0.1:33084/signup.html -> status=200, body=21250 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/18] http://127.0.0.1:33084/index.php -> status=404, body=274 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/18] http://127.0.0.1:33084/flag -> status=404, body=274 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/18] http://127.0.0.1:33084/admin.php -> status=404, body=274 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/18] http://127.0.0.1:33084/search.php -> status=404, body=274 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [17/18] http://127.0.0.1:33084/list.php -> status=404, body=274 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [18/18] http://127.0.0.1:33084/item.php -> status=404, body=274 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-results-3083866424.txt
[info] === Batch Request Summary ===
Total: 18, Sent: 18, Responses: 18, Filtered: 0, Transport errors: 0
Status distribution: map[200:2 404:16]

--- Request #1 ---
URL: http://127.0.0.1:33084/robots.txt
Path: /robots.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 2ms
request #1 packet (preview):
GET /robots.txt HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2904825126.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #2 ---
URL: http://127.0.0.1:33084/admin
Path: /admin
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 10ms
request #2 packet (preview):
GET /admin HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2864399409.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #3 ---
URL: http://127.0.0.1:33084/login
Path: /login
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 5ms
request #3 packet (preview):
GET /login HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-875196642.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #4 ---
URL: http://127.0.0.1:33084/api
Path: /api
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 14ms
request #4 packet (preview):
GET /api HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3967664017.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #5 ---
URL: http://127.0.0.1:33084/search
Path: /search
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 7ms
request #5 packet (preview):
GET /search HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3236452145.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #6 ---
URL: http://127.0.0.1:33084/item
Path: /item
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 12ms
request #6 packet (preview):
GET /item HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-194740833.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #7 ---
URL: http://127.0.0.1:33084/product
Path: /product
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 11ms
request #7 packet (preview):
GET /product HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-641110859.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #8 ---
URL: http://127.0.0.1:33084/list
Path: /list
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 19ms
request #8 packet (preview):
GET /list HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1506186385.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #9 ---
URL: http://127.0.0.1:33084/user
Path: /user
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 15ms
request #9 packet (preview):
GET /user HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1408090919.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #10 ---
URL: http://127.0.0.1:33084/news
Path: /news
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 8ms
request #10 packet (preview):
GET /news HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1975878807.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #11 ---
URL: http://127.0.0.1:33084/signin.html
Path: /signin.html
HTTPS: false
Status: 200
Size: 21040 bytes
Duration: 9ms
request #11 packet (preview):
GET /signin.html HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1617619874.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5230-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/html
Content-Length: 21040

<!DOCTYPE html>
<html lang="en">
<head>
<meta

--- Request #12 ---
URL: http://127.0.0.1:33084/signup.html
Path: /signup.html
HTTPS: false
Status: 200
Size: 21250 bytes
Duration: 8ms
request #12 packet (preview):
GET /signup.html HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1961812126.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5302-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/html
Content-Length: 21250

<!DOCTYPE html>
<html lang="en">
<head>
<meta

--- Request #13 ---
URL: http://127.0.0.1:33084/index.php
Path: /index.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 9ms
request #13 packet (preview):
GET /index.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3098797309.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #14 ---
URL: http://127.0.0.1:33084/flag
Path: /flag
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 16ms
request #14 packet (preview):
GET /flag HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2923367195.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #15 ---
URL: http://127.0.0.1:33084/admin.php
Path: /admin.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 16ms
request #15 packet (preview):
GET /admin.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-4035921292.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #16 ---
URL: http://127.0.0.1:33084/search.php
Path: /search.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 16ms
request #16 packet (preview):
GET /search.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2454911860.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #17 ---
URL: http://127.0.0.1:33084/list.php
Path: /list.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 8ms
request #17 packet (preview):
GET /list.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-4086059684.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

--- Request #18 ---
URL: http://127.0.0.1:33084/item.php
Path: /item.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 8ms
request #18 packet (preview):
GET /item.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2259566685.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:52:32 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /robots.txt | 404 | 274 | 2ms | 
2 | /admin | 404 | 274 | 10ms | 
3 | /login | 404 | 274 | 5ms | 
4 | /api | 404 | 274 | 14ms | 
5 | /search | 404 | 274 | 7ms | 
6 | /item | 404 | 274 | 12ms | 
7 | /product | 404 | 274 | 11ms | 
8 | /list | 404 | 274 | 19ms | 
9 | /user | 404 | 274 | 15ms | 
10 | /news | 404 | 274 | 8ms | 
11 | /signin.html | 200 | 21040 | 9ms | 
12 | /signup.html | 200 | 21250 | 8ms | 
13 | /index.php | 404 | 274 | 9ms | 
14 | /flag | 404 | 274 | 16ms | 
15 | /admin.php | 404 | 274 | 16ms | 
16 | /search.php | 404 | 274 | 16ms | 
17 | /list.php | 404 | 274 | 8ms | 
18 | /item.php | 404 | 274 | 8ms | 

[info] multi-packet summary: requests=18, sent=18, responses=18, filtered=0, errors=0, status=map[200:2 404:16]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/2_do_http_request_enum_common_paths/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/2_do_http_request_enum_common_paths/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/2_do_http_request_enum_common_paths/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/2_do_http_request_enum_common_paths/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/2_do_http_request_enum_common_paths/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/2_do_http_request_enum_common_paths/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/2_do_http_request_enum_common_paths/manifest.json)
