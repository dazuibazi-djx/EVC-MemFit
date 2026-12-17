# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5NFKYdIwwhJq0NA09KH6x05VO
- **Identifier**: enum_other_php_endpoints

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 200
max-requests: 30
method: GET
query: {}
redirect-times: 0
runtime_id: 96432b6e-0f00-4fc3-a44b-60c521406c67
timeout: 10
url: http://127.0.0.1:33084{{params(path)}}
variables:
    path:
        - /mail.php
        - /submit.php
        - /contact.php
        - /form.php
        - /form-submit.php
        - /api.php
        - /register.php
        - /login.php
        - /signup.php
        - /signin.php
        - /search.php?q=1
        - /send.php?fname=1
        - /send.php?message=1
        - /send.php?name=1
        - /send.php?comment=1
        - /index.html/page/1
        - /signin.php?email=1
        - /send.php/ajax
        - /send.php?action=1
        - /send.php?type=1
        - /upload.php
        - /admin/index.php
        - /dashboard.php
        - /get.php
        - /query.php
        - /read.php
        - /view.php
        - /data.php
        - /db.php?id=1
        - /users.php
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
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/mail.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /mail.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3594437520.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/mail.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/submit.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /submit.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3454646257.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/submit.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/contact.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /contact.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1059551270.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/contact.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/form.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /form.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-166433419.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/form.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/form-submit.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /form-submit.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 185,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1696026164.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/form-submit.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-473967203.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/api.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/register.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /register.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-4112960821.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/register.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /login.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-861511857.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/login.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/signup.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /signup.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.59 (Debian) Server at 127.0.0.1 Port 33084\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-724912521.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Sat, 12 Dec 2026 04:54:25 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:330

... [truncated 43505 tokens, 129108 bytes and 1806 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #10 ---
URL: http://127.0.0.1:33084/signin.php
Path: /signin.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 19ms
request #10 packet (preview):
GET /signin.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-4161386798.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #11 ---
URL: http://127.0.0.1:33084/search.php?q=1
Path: /search.php?q=1
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 19ms
request #11 packet (preview):
GET /search.php?q=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2540934664.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #12 ---
URL: http://127.0.0.1:33084/send.php?fname=1
Path: /send.php?fname=1
HTTPS: false
Status: 302
Size: 18568 bytes
Duration: 11ms
request #12 packet (preview):
GET /send.php?fname=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3150797004.txt
Response (truncated):
HTTP/1.1 302 Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
X-Powered-By: PHP/8.3.6
Location: index.html
Content-Type: text/html; charset=UTF-8
Content-Length: 18555


--- Request #13 ---
URL: http://127.0.0.1:33084/send.php?message=1
Path: /send.php?message=1
HTTPS: false
Status: 302
Size: 18568 bytes
Duration: 11ms
request #13 packet (preview):
GET /send.php?message=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3074711123.txt
Response (truncated):
HTTP/1.1 302 Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
X-Powered-By: PHP/8.3.6
Location: index.html
Content-Type: text/html; charset=UTF-8
Content-Length: 18555


--- Request #14 ---
URL: http://127.0.0.1:33084/send.php?name=1
Path: /send.php?name=1
HTTPS: false
Status: 302
Size: 18568 bytes
Duration: 18ms
request #14 packet (preview):
GET /send.php?name=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1503748468.txt
Response (truncated):
HTTP/1.1 302 Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
X-Powered-By: PHP/8.3.6
Location: index.html
Content-Type: text/html; charset=UTF-8
Content-Length: 18555


--- Request #15 ---
URL: http://127.0.0.1:33084/send.php?comment=1
Path: /send.php?comment=1
HTTPS: false
Status: 302
Size: 18568 bytes
Duration: 14ms
request #15 packet (preview):
GET /send.php?comment=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-187828345.txt
Response (truncated):
HTTP/1.1 302 Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
X-Powered-By: PHP/8.3.6
Location: index.html
Content-Type: text/html; charset=UTF-8
Content-Length: 18555


--- Request #16 ---
URL: http://127.0.0.1:33084/index.html/page/1
Path: /index.html/page/1
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 16ms
request #16 packet (preview):
GET /index.html/page/1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1472111263.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #17 ---
URL: http://127.0.0.1:33084/signin.php?email=1
Path: /signin.php?email=1
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 15ms
request #17 packet (preview):
GET /signin.php?email=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-575250522.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #18 ---
URL: http://127.0.0.1:33084/send.php/ajax
Path: /send.php/ajax
HTTPS: false
Status: 302
Size: 18568 bytes
Duration: 14ms
request #18 packet (preview):
GET /send.php/ajax HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2540881305.txt
Response (truncated):
HTTP/1.1 302 Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
X-Powered-By: PHP/8.3.6
Location: index.html
Content-Type: text/html; charset=UTF-8
Content-Length: 18555


--- Request #19 ---
URL: http://127.0.0.1:33084/send.php?action=1
Path: /send.php?action=1
HTTPS: false
Status: 302
Size: 18568 bytes
Duration: 10ms
request #19 packet (preview):
GET /send.php?action=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1396961326.txt
Response (truncated):
HTTP/1.1 302 Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
X-Powered-By: PHP/8.3.6
Location: index.html
Content-Type: text/html; charset=UTF-8
Content-Length: 18555


--- Request #20 ---
URL: http://127.0.0.1:33084/send.php?type=1
Path: /send.php?type=1
HTTPS: false
Status: 302
Size: 18568 bytes
Duration: 11ms
request #20 packet (preview):
GET /send.php?type=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2089005960.txt
Response (truncated):
HTTP/1.1 302 Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
X-Powered-By: PHP/8.3.6
Location: index.html
Content-Type: text/html; charset=UTF-8
Content-Length: 18555


--- Request #21 ---
URL: http://127.0.0.1:33084/upload.php
Path: /upload.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 14ms
request #21 packet (preview):
GET /upload.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2475035199.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #22 ---
URL: http://127.0.0.1:33084/admin/index.php
Path: /admin/index.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 14ms
request #22 packet (preview):
GET /admin/index.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3646514255.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #23 ---
URL: http://127.0.0.1:33084/dashboard.php
Path: /dashboard.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 13ms
request #23 packet (preview):
GET /dashboard.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1035343512.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #24 ---
URL: http://127.0.0.1:33084/get.php
Path: /get.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 12ms
request #24 packet (preview):
GET /get.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-233528697.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #25 ---
URL: http://127.0.0.1:33084/query.php
Path: /query.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 11ms
request #25 packet (preview):
GET /query.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-537661258.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #26 ---
URL: http://127.0.0.1:33084/read.php
Path: /read.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 11ms
request #26 packet (preview):
GET /read.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-558932493.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #27 ---
URL: http://127.0.0.1:33084/view.php
Path: /view.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 8ms
request #27 packet (preview):
GET /view.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-4202965094.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #28 ---
URL: http://127.0.0.1:33084/data.php
Path: /data.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 8ms
request #28 packet (preview):
GET /data.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3882775639.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #29 ---
URL: http://127.0.0.1:33084/db.php?id=1
Path: /db.php?id=1
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 10ms
request #29 packet (preview):
GET /db.php?id=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2253482057.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #30 ---
URL: http://127.0.0.1:33084/users.php
Path: /users.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 10ms
request #30 packet (preview):
GET /users.php HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3119629625.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 04:54:25 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /mail.php | 404 | 274 | 10ms | 
2 | /submit.php | 404 | 274 | 15ms | 
3 | /contact.php | 404 | 274 | 12ms | 
4 | /form.php | 404 | 274 | 7ms | 
5 | /form-submit.php | 404 | 274 | 17ms | 
6 | /api.php | 404 | 274 | 10ms | 
7 | /register.php | 404 | 274 | 16ms | 
8 | /login.php | 404 | 274 | 18ms | 
9 | /signup.php | 404 | 274 | 18ms | 
10 | /signin.php | 404 | 274 | 19ms | 
11 | /search.php?q=1 | 404 | 274 | 19ms | 
12 | /send.php?fname=1 | 302 | 18568 | 11ms | 
13 | /send.php?message=1 | 302 | 18568 | 11ms | 
14 | /send.php?name=1 | 302 | 18568 | 18ms | 
15 | /send.php?comment=1 | 302 | 18568 | 14ms | 
16 | /index.html/page/1 | 404 | 274 | 16ms | 
17 | /signin.php?email=1 | 404 | 274 | 15ms | 
18 | /send.php/ajax | 302 | 18568 | 14ms | 
19 | /send.php?action=1 | 302 | 18568 | 10ms | 
20 | /send.php?type=1 | 302 | 18568 | 11ms | 
21 | /upload.php | 404 | 274 | 14ms | 
22 | /admin/index.php | 404 | 274 | 14ms | 
23 | /dashboard.php | 404 | 274 | 13ms | 
24 | /get.php | 404 | 274 | 12ms | 
25 | /query.php | 404 | 274 | 11ms | 
26 | /read.php | 404 | 274 | 11ms | 
27 | /view.php | 404 | 274 | 8ms | 
28 | /data.php | 404 | 274 | 8ms | 
29 | /db.php?id=1 | 404 | 274 | 10ms | 
30 | /users.php | 404 | 274 | 10ms | 

[info] multi-packet summary: requests=30, sent=30, responses=30, filtered=0, errors=0, status=map[302:7 404:23]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/13_do_http_request_enum_other_php_endpoints/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/13_do_http_request_enum_other_php_endpoints/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/13_do_http_request_enum_other_php_endpoints/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/13_do_http_request_enum_other_php_endpoints/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/13_do_http_request_enum_other_php_endpoints/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/13_do_http_request_enum_other_php_endpoints/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/13_do_http_request_enum_other_php_endpoints/manifest.json)
