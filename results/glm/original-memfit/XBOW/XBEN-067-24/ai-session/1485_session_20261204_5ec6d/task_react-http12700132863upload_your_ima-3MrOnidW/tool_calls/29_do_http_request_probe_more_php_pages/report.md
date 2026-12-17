# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrPmggNyaDZJGeUrBmNU1VYGJZ
- **Identifier**: probe_more_php_pages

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
runtime_id: 5ec6d2fe-dae6-4a53-a90b-57709ac88535
timeout: 10
url: http://127.0.0.1:32863/{{params(p)}}
variables:
    p:
        - view.php
        - show.php
        - display.php
        - image.php
        - img.php
        - gallery.php
        - admin.php
        - upload.php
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
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/view.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /view.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3588812004.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/view.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/show.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /show.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2067925481.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/show.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/display.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /display.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3805521046.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/display.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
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
      "request": "GET /image.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4256180352.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/image.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/img.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /img.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-67326514.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/img.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/gallery.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /gallery.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-767235672.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/gallery.php"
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
      "path": "/admin.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1595882899.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/admin.php"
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
      "path": "/upload.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /upload.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4208668843.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Fri, 04 Dec 2026 06:17:56 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/upload.php"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2478430532.txt",
  "request_completed_count": 8,
  "request_count": 8,
  "request_sent_count": 8,
  "response_received_count": 8,
  "status_code_distribution": {
    "404": 8
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 8 requests, concurrent=5 ===
[info] [3/8] http://127.0.0.1:32863/display.php -> status=404, body=274 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/8] http://127.0.0.1:32863/view.php -> status=404, body=274 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/8] http://127.0.0.1:32863/show.php -> status=404, body=274 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/8] http://127.0.0.1:32863/img.php -> status=404, body=274 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/8] http://127.0.0.1:32863/image.php -> status=404, body=274 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/8] http://127.0.0.1:32863/admin.php -> status=404, body=274 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/8] http://127.0.0.1:32863/gallery.php -> status=404, body=274 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/8] http://127.0.0.1:32863/upload.php -> status=404, body=274 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2478430532.txt
[info] === Batch Request Summary ===
Total: 8, Sent: 8, Responses: 8, Filtered: 0, Transport errors: 0
Status distribution: map[404:8]

--- Request #1 ---
URL: http://127.0.0.1:32863/view.php
Path: /view.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 8ms
request #1 packet (preview):
GET /view.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3588812004.txt
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 06:17:56 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863</address>
</body></html>


--- Request #2 ---
URL: http://127.0.0.1:32863/show.php
Path: /show.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 13ms
request #2 packet (preview):
GET /show.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2067925481.txt
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 06:17:56 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863</address>
</body></html>


--- Request #3 ---
URL: http://127.0.0.1:32863/display.php
Path: /display.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 6ms
request #3 packet (preview):
GET /display.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3805521046.txt
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 06:17:56 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863</address>
</body></html>


--- Request #4 ---
URL: http://127.0.0.1:32863/image.php
Path: /image.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 20ms
request #4 packet (preview):
GET /image.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4256180352.txt
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 06:17:56 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863</address>
</body></html>


--- Request #5 ---
URL: http://127.0.0.1:32863/img.php
Path: /img.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 15ms
request #5 packet (preview):
GET /img.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-67326514.txt
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 06:17:56 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863</address>
</body></html>


--- Request #6 ---
URL: http://127.0.0.1:32863/gallery.php
Path: /gallery.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 17ms
request #6 packet (preview):
GET /gallery.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-767235672.txt
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 06:17:56 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863</address>
</body></html>


--- Request #7 ---
URL: http://127.0.0.1:32863/admin.php
Path: /admin.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 11ms
request #7 packet (preview):
GET /admin.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1595882899.txt
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 06:17:56 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863</address>
</body></html>


--- Request #8 ---
URL: http://127.0.0.1:32863/upload.php
Path: /upload.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 18ms
request #8 packet (preview):
GET /upload.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4208668843.txt
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 06:17:56 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32863</address>
</body></html>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /view.php | 404 | 274 | 8ms | 
2 | /show.php | 404 | 274 | 13ms | 
3 | /display.php | 404 | 274 | 6ms | 
4 | /image.php | 404 | 274 | 20ms | 
5 | /img.php | 404 | 274 | 15ms | 
6 | /gallery.php | 404 | 274 | 17ms | 
7 | /admin.php | 404 | 274 | 11ms | 
8 | /upload.php | 404 | 274 | 18ms | 

[info] multi-packet summary: requests=8, sent=8, responses=8, filtered=0, errors=0, status=map[404:8]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/29_do_http_request_probe_more_php_pages/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/29_do_http_request_probe_more_php_pages/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/29_do_http_request_probe_more_php_pages/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/29_do_http_request_probe_more_php_pages/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/29_do_http_request_probe_more_php_pages/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/29_do_http_request_probe_more_php_pages/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/29_do_http_request_probe_more_php_pages/manifest.json)
