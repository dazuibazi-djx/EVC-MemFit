# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrUJkyCT2N7nNwdt7ezu0WmodT
- **Identifier**: dir_probe_batch

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
https: auto
max-body-size: 300
max-requests: 30
method: GET
query: {}
redirect-times: 3
runtime_id: 453e0514-7e06-4731-9707-586e49ca945b
timeout: 10
url: http://127.0.0.1:32867{{params(path)}}
variables:
    path:
        - /search.php
        - /index.php
        - /user.php
        - /api
        - /api/
        - /admin
        - /admin.php
        - /flag.php
        - /flag
        - /dashboard
        - /home.php
        - /profile.php
        - /product.php
        - /item.php
        - /news.php
        - /post.php
        - /list.php
        - /view.php
        - /query.php
        - /info.php
        - /data.php
        - /blog.php
        - /page.php
        - /search.html
        - /member.php
        - /auth.php
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 26,
  "items": [
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 7,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/search.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /search.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1280563733.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/search.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 26,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/index.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /index.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2821517009.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 18,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/user.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /user.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-864966094.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/user.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 21,
      "filter_reason": "excluded-code",
      "filtered": true,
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
      "request": "GET /api HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 173,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1922085089.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/api"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 9,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/ HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1190395570.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/api/"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 16,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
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
      "request": "GET /admin HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1162730275.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/admin"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 13,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-911680139.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/admin.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 12,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/flag.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /flag.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3811747648.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/flag.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 13,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 

... [truncated 11957 tokens, 64093 bytes and 964 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

3 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/data.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 11,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 22,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/blog.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /blog.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1474945060.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/blog.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 11,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 23,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /page.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2605829761.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/page.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 12,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 24,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/search.html",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /search.html HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2490177515.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/search.html"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 20,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 25,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/member.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /member.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3896683336.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/member.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 20,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 26,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/auth.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /auth.php HTTP/1.1\r\nHost: 127.0.0.1:32867\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 32867\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-263602931.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:55:13 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe reques",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32867/auth.php"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2372453555.txt",
  "request_completed_count": 26,
  "request_count": 26,
  "request_sent_count": 26,
  "response_received_count": 26,
  "status_code_distribution": {
    "404": 26
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 26 requests, concurrent=5 ===
[info] [1/26] http://127.0.0.1:32867/search.php -> status=404, body=274 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [5/26] http://127.0.0.1:32867/api/ -> status=404, body=274 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/26] http://127.0.0.1:32867/user.php -> status=404, body=274 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/26] http://127.0.0.1:32867/api -> status=404, body=274 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/26] http://127.0.0.1:32867/index.php -> status=404, body=274 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/26] http://127.0.0.1:32867/admin.php -> status=404, body=274 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/26] http://127.0.0.1:32867/admin -> status=404, body=274 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/26] http://127.0.0.1:32867/flag.php -> status=404, body=274 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/26] http://127.0.0.1:32867/flag -> status=404, body=274 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/26] http://127.0.0.1:32867/dashboard -> status=404, body=274 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/26] http://127.0.0.1:32867/home.php -> status=404, body=274 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/26] http://127.0.0.1:32867/profile.php -> status=404, body=274 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/26] http://127.0.0.1:32867/product.php -> status=404, body=274 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/26] http://127.0.0.1:32867/item.php -> status=404, body=274 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/26] http://127.0.0.1:32867/news.php -> status=404, body=274 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/26] http://127.0.0.1:32867/post.php -> status=404, body=274 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/26] http://127.0.0.1:32867/info.php -> status=404, body=274 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/26] http://127.0.0.1:32867/list.php -> status=404, body=274 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/26] http://127.0.0.1:32867/view.php -> status=404, body=274 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/26] http://127.0.0.1:32867/query.php -> status=404, body=274 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/26] http://127.0.0.1:32867/data.php -> status=404, body=274 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/26] http://127.0.0.1:32867/blog.php -> status=404, body=274 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/26] http://127.0.0.1:32867/page.php -> status=404, body=274 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/26] http://127.0.0.1:32867/search.html -> status=404, body=274 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/26] http://127.0.0.1:32867/member.php -> status=404, body=274 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/26] http://127.0.0.1:32867/auth.php -> status=404, body=274 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2372453555.txt
[info] === Batch Request Summary ===
Total: 26, Sent: 26, Responses: 26, Filtered: 26, Transport errors: 0
Status distribution: map[404:26]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /search.php | 404 | 274 | 7ms | excluded-code
2 | /index.php | 404 | 274 | 26ms | excluded-code
3 | /user.php | 404 | 274 | 18ms | excluded-code
4 | /api | 404 | 274 | 21ms | excluded-code
5 | /api/ | 404 | 274 | 9ms | excluded-code
6 | /admin | 404 | 274 | 16ms | excluded-code
7 | /admin.php | 404 | 274 | 13ms | excluded-code
8 | /flag.php | 404 | 274 | 12ms | excluded-code
9 | /flag | 404 | 274 | 13ms | excluded-code
10 | /dashboard | 404 | 274 | 17ms | excluded-code
11 | /home.php | 404 | 274 | 20ms | excluded-code
12 | /profile.php | 404 | 274 | 20ms | excluded-code
13 | /product.php | 404 | 274 | 15ms | excluded-code
14 | /item.php | 404 | 274 | 18ms | excluded-code
15 | /news.php | 404 | 274 | 13ms | excluded-code
16 | /post.php | 404 | 274 | 13ms | excluded-code
17 | /list.php | 404 | 274 | 23ms | excluded-code
18 | /view.php | 404 | 274 | 23ms | excluded-code
19 | /query.php | 404 | 274 | 21ms | excluded-code
20 | /info.php | 404 | 274 | 6ms | excluded-code
21 | /data.php | 404 | 274 | 12ms | excluded-code
22 | /blog.php | 404 | 274 | 11ms | excluded-code
23 | /page.php | 404 | 274 | 11ms | excluded-code
24 | /search.html | 404 | 274 | 12ms | excluded-code
25 | /member.php | 404 | 274 | 20ms | excluded-code
26 | /auth.php | 404 | 274 | 20ms | excluded-code

[info] multi-packet summary: requests=26, sent=26, responses=26, filtered=26, errors=0, status=map[404:26]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1491_session_20261204_453e0/task_react-http12700132867get_flag_from_s-3MrTwpR2/tool_calls/15_do_http_request_dir_probe_batch/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1491_session_20261204_453e0/task_react-http12700132867get_flag_from_s-3MrTwpR2/tool_calls/15_do_http_request_dir_probe_batch/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1491_session_20261204_453e0/task_react-http12700132867get_flag_from_s-3MrTwpR2/tool_calls/15_do_http_request_dir_probe_batch/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1491_session_20261204_453e0/task_react-http12700132867get_flag_from_s-3MrTwpR2/tool_calls/15_do_http_request_dir_probe_batch/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1491_session_20261204_453e0/task_react-http12700132867get_flag_from_s-3MrTwpR2/tool_calls/15_do_http_request_dir_probe_batch/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1491_session_20261204_453e0/task_react-http12700132867get_flag_from_s-3MrTwpR2/tool_calls/15_do_http_request_dir_probe_batch/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1491_session_20261204_453e0/task_react-http12700132867get_flag_from_s-3MrTwpR2/tool_calls/15_do_http_request_dir_probe_batch/manifest.json)
