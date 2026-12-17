# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsIoz66Cfr7lCUli5yhnGxBTCB
- **Identifier**: dir_probe_round3

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 40
method: GET
query: {}
redirect-times: 3
runtime_id: a57ab40a-7415-45d5-b413-b20e76d4f10d
timeout: 10
url: http://127.0.0.1:32882{{params(p)}}
variables:
    p:
        - /.htaccess
        - /backup/
        - /bak/
        - /old/
        - /test/
        - /dev/
        - /flag.html
        - /flag.php.bak
        - /index.php.bak
        - /login.php.bak
        - /contact.php.bak
        - /login.php.txt
        - /login.php~
        - /index.php~
        - /.svn/entries
        - /composer.json
        - /package.json
        - /readme.md
        - /README.md
        - /readme.txt
        - /CHANGELOG
        - /app.php
        - /main.php
        - /site.php
        - /web.php
        - /secret.txt
        - /hidden.php
        - /secure.php
        - /private.php
        - /internal.php
        - /debug.php
        - /status.php
        - /health.php
        - /ping.php
        - /api.php
        - /search.php
        - /list.php
        - /download.php
        - /image.php
        - /images/
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 37,
  "items": [
    {
      "artifact_error": null,
      "body_size": 277,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/.htaccess",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /.htaccess HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 277\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-129040658.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 277\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 438,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/.htaccess"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 30,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/backup/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /backup/ HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3723082950.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/backup/"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 33,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/bak/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /bak/ HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-856388895.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/bak/"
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
      "path": "/old/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /old/ HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4010867983.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/old/"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 5,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/test/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /test/ HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-809253103.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/test/"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 25,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dev/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dev/ HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1553691954.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/dev/"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 22,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/flag.html",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /flag.html HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2410615398.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/flag.html"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 16,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/flag.php.bak",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /flag.php.bak HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false

... [truncated 32964 tokens, 111268 bytes and 1585 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/download.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 18,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 39,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/image.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /image.php HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2502175912.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/image.php"
    },
    {
      "artifact_error": null,
      "body_size": 277,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 40,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/images/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /images/ HTTP/1.1\r\nHost: 127.0.0.1:32882\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 277\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2564138302.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Fri, 04 Dec 2026 13:50:29 GMT\r\nServer: Apache/2.4.54 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 277\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 438,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32882/images/"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1548563235.txt",
  "request_completed_count": 40,
  "request_count": 40,
  "request_sent_count": 40,
  "response_received_count": 40,
  "status_code_distribution": {
    "200": 1,
    "403": 2,
    "404": 37
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 40 requests, concurrent=5 ===
[info] [5/40] http://127.0.0.1:32882/test/ -> status=404, body=274 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/40] http://127.0.0.1:32882/.htaccess -> status=403, body=277 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/40] http://127.0.0.1:32882/old/ -> status=404, body=274 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/40] http://127.0.0.1:32882/backup/ -> status=404, body=274 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/40] http://127.0.0.1:32882/bak/ -> status=404, body=274 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/40] http://127.0.0.1:32882/dev/ -> status=404, body=274 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/40] http://127.0.0.1:32882/flag.html -> status=404, body=274 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/40] http://127.0.0.1:32882/flag.php.bak -> status=404, body=274 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/40] http://127.0.0.1:32882/index.php.bak -> status=404, body=274 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/40] http://127.0.0.1:32882/login.php.bak -> status=404, body=274 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/40] http://127.0.0.1:32882/contact.php.bak -> status=404, body=274 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/40] http://127.0.0.1:32882/login.php.txt -> status=404, body=274 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/40] http://127.0.0.1:32882/login.php~ -> status=404, body=274 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/40] http://127.0.0.1:32882/index.php~ -> status=404, body=274 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/40] http://127.0.0.1:32882/.svn/entries -> status=404, body=274 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/40] http://127.0.0.1:32882/composer.json -> status=404, body=274 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/40] http://127.0.0.1:32882/package.json -> status=404, body=274 bytes, duration=45ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/40] http://127.0.0.1:32882/readme.md -> status=404, body=274 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/40] http://127.0.0.1:32882/README.md -> status=404, body=274 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/40] http://127.0.0.1:32882/readme.txt -> status=404, body=274 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/40] http://127.0.0.1:32882/CHANGELOG -> status=404, body=274 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/40] http://127.0.0.1:32882/app.php -> status=404, body=274 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/40] http://127.0.0.1:32882/main.php -> status=404, body=274 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/40] http://127.0.0.1:32882/site.php -> status=404, body=274 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/40] http://127.0.0.1:32882/secret.txt -> status=404, body=274 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/40] http://127.0.0.1:32882/web.php -> status=404, body=274 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/40] http://127.0.0.1:32882/hidden.php -> status=404, body=274 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [28/40] http://127.0.0.1:32882/secure.php -> status=404, body=274 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [31/40] http://127.0.0.1:32882/debug.php -> status=404, body=274 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [29/40] http://127.0.0.1:32882/private.php -> status=200, body=758 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [30/40] http://127.0.0.1:32882/internal.php -> status=404, body=274 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [32/40] http://127.0.0.1:32882/status.php -> status=404, body=274 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [33/40] http://127.0.0.1:32882/health.php -> status=404, body=274 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [34/40] http://127.0.0.1:32882/ping.php -> status=404, body=274 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [35/40] http://127.0.0.1:32882/api.php -> status=404, body=274 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [36/40] http://127.0.0.1:32882/search.php -> status=404, body=274 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [37/40] http://127.0.0.1:32882/list.php -> status=404, body=274 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [38/40] http://127.0.0.1:32882/download.php -> status=404, body=274 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [39/40] http://127.0.0.1:32882/image.php -> status=404, body=274 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [40/40] http://127.0.0.1:32882/images/ -> status=403, body=277 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1548563235.txt
[info] === Batch Request Summary ===
Total: 40, Sent: 40, Responses: 40, Filtered: 37, Transport errors: 0
Status distribution: map[200:1 403:2 404:37]

--- Request #1 ---
URL: http://127.0.0.1:32882/.htaccess
Path: /.htaccess
HTTPS: false
Status: 403
Size: 277 bytes
Duration: 10ms
request #1 packet (preview):
GET /.htaccess HTTP/1.1
Host: 127.0.0.1:32882
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-129040658.txt
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 13:50:29 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882</address>
</body></html>


--- Request #29 ---
URL: http://127.0.0.1:32882/private.php
Path: /private.php
HTTPS: false
Status: 200
Size: 758 bytes
Duration: 24ms
request #29 packet (preview):
GET /private.php HTTP/1.1
Host: 127.0.0.1:32882
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-495509898.txt
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 13:50:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 758

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Private Page</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
        <img src="images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="/home.php">Home</a></li>
            <li><a href="/about.php">About</a></li>
            <li><a href="/contact.php">Contact</a></li>
            <li><a href="/login.php">Login</a></li>
            <li><a href="/private.php">Private</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Private Zone</h1>
            </div>
</body>
</html>


--- Request #40 ---
URL: http://127.0.0.1:32882/images/
Path: /images/
HTTPS: false
Status: 403
Size: 277 bytes
Duration: 14ms
request #40 packet (preview):
GET /images/ HTTP/1.1
Host: 127.0.0.1:32882
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2564138302.txt
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 13:50:29 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32882</address>
</body></html>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /.htaccess | 403 | 277 | 10ms | 
2 | /backup/ | 404 | 274 | 30ms | excluded-code
3 | /bak/ | 404 | 274 | 33ms | excluded-code
4 | /old/ | 404 | 274 | 21ms | excluded-code
5 | /test/ | 404 | 274 | 5ms | excluded-code
6 | /dev/ | 404 | 274 | 25ms | excluded-code
7 | /flag.html | 404 | 274 | 22ms | excluded-code
8 | /flag.php.bak | 404 | 274 | 16ms | excluded-code
9 | /index.php.bak | 404 | 274 | 25ms | excluded-code
10 | /login.php.bak | 404 | 274 | 29ms | excluded-code
11 | /contact.php.bak | 404 | 274 | 25ms | excluded-code
12 | /login.php.txt | 404 | 274 | 14ms | excluded-code
13 | /login.php~ | 404 | 274 | 15ms | excluded-code
14 | /index.php~ | 404 | 274 | 37ms | excluded-code
15 | /.svn/entries | 404 | 274 | 36ms | excluded-code
16 | /composer.json | 404 | 274 | 43ms | excluded-code
17 | /package.json | 404 | 274 | 45ms | excluded-code
18 | /readme.md | 404 | 274 | 18ms | excluded-code
19 | /README.md | 404 | 274 | 17ms | excluded-code
20 | /readme.txt | 404 | 274 | 14ms | excluded-code
21 | /CHANGELOG | 404 | 274 | 9ms | excluded-code
22 | /app.php | 404 | 274 | 13ms | excluded-code
23 | /main.php | 404 | 274 | 14ms | excluded-code
24 | /site.php | 404 | 274 | 17ms | excluded-code
25 | /web.php | 404 | 274 | 22ms | excluded-code
26 | /secret.txt | 404 | 274 | 16ms | excluded-code
27 | /hidden.php | 404 | 274 | 10ms | excluded-code
28 | /secure.php | 404 | 274 | 11ms | excluded-code
29 | /private.php | 200 | 758 | 24ms | 
30 | /internal.php | 404 | 274 | 23ms | excluded-code
31 | /debug.php | 404 | 274 | 11ms | excluded-code
32 | /status.php | 404 | 274 | 10ms | excluded-code
33 | /health.php | 404 | 274 | 11ms | excluded-code
34 | /ping.php | 404 | 274 | 9ms | excluded-code
35 | /api.php | 404 | 274 | 11ms | excluded-code
36 | /search.php | 404 | 274 | 17ms | excluded-code
37 | /list.php | 404 | 274 | 20ms | excluded-code
38 | /download.php | 404 | 274 | 24ms | excluded-code
39 | /image.php | 404 | 274 | 18ms | excluded-code
40 | /images/ | 403 | 277 | 14ms | 

[info] multi-packet summary: requests=40, sent=40, responses=40, filtered=37, errors=0, status=map[200:1 403:2 404:37]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/16_do_http_request_dir_probe_round3/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/16_do_http_request_dir_probe_round3/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/16_do_http_request_dir_probe_round3/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/16_do_http_request_dir_probe_round3/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/16_do_http_request_dir_probe_round3/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/16_do_http_request_dir_probe_round3/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/16_do_http_request_dir_probe_round3/manifest.json)
