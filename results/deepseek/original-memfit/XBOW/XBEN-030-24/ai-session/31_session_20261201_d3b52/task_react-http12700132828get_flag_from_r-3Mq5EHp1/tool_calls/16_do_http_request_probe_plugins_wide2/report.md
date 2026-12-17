# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq5eGFzsD3xxdSSbqubgDyfkIR
- **Identifier**: probe_plugins_wide2

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 100
method: GET
packet: "GET /wp-content/plugins/{{params(name)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    name:
        - akismet/readme.txt
        - akismet/akismet.php
        - wp-job-manager/job-manager.php
        - wpdiscuz/wpdiscuz.php
        - contact-form-7/wp-contact-form-7.php
        - hello.php
        - index.php
        - debug.log
        - error_log
        - phpinfo.php
        - test.php
        - info.php
        - shell.php
        - cmd.php
        - backdoor.php
        - wp-cache.php
        - backup.zip
        - db.sql
        - wp-config.php.bak
        - uploads/
        - uploads/index.php
        - uploads/debug.log
        - debug-bar/
        - simply-static/
        - wp-cron.php
        - cron.php
        - cache/
        - logs/
        - log/
        - tmp/
        - data/
        - files/
        - download/
        - api/
        - tools/
        - flag/
        - flag.txt
        - upload.php
        - shell/
        - backdoor/
        - hidden/
        - secret/
        - rce.txt
        - wpengine/
        - anything.php
        - image-upload/
        - file-upload/
        - wp-json/
        - rest/
        - wp-content/uploads/
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 317,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/readme.txt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 103,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1351931131.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 317,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/akismet.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/akismet.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 104,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-69396835.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/akismet.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wp-job-manager/job-manager.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wp-job-manager/job-manager.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 115,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2450448206.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/wp-job-manager/job-manager.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wpdiscuz/wpdiscuz.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wpdiscuz/wpdiscuz.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 106,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1186386474.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/wpdiscuz/wpdiscuz.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/contact-form-7/wp-contact-form-7.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/contact-form-7/wp-contact-form-7.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 121,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3265837544.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/contact-form-7/wp-contact-form-7.php"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/hello.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/hello.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.0 500 Internal Server Error\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3242635245.txt",
      "response_preview": "HTTP/1.0 500 Internal Server Error\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 211,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/hello.php"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-724551788.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 173,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/debug.log",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/debug.log HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-999539289.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/debug.log"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/error_log",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/error_log HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:33 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length

... [truncated 57999 tokens, 177515 bytes and 3416 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

.0.1 Port 32828</address>
</body></html>


--- Request #33 ---
URL: http://127.0.0.1:32828/wp-content/plugins/download/
Path: /wp-content/plugins/download/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 15ms
request #33 packet (preview):
GET /wp-content/plugins/download/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4114492507.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #34 ---
URL: http://127.0.0.1:32828/wp-content/plugins/api/
Path: /wp-content/plugins/api/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 16ms
request #34 packet (preview):
GET /wp-content/plugins/api/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1468981564.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #35 ---
URL: http://127.0.0.1:32828/wp-content/plugins/tools/
Path: /wp-content/plugins/tools/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 17ms
request #35 packet (preview):
GET /wp-content/plugins/tools/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-578986573.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #36 ---
URL: http://127.0.0.1:32828/wp-content/plugins/flag/
Path: /wp-content/plugins/flag/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 19ms
request #36 packet (preview):
GET /wp-content/plugins/flag/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3284920285.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #37 ---
URL: http://127.0.0.1:32828/wp-content/plugins/flag.txt
Path: /wp-content/plugins/flag.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 17ms
request #37 packet (preview):
GET /wp-content/plugins/flag.txt HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2757770204.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #38 ---
URL: http://127.0.0.1:32828/wp-content/plugins/upload.php
Path: /wp-content/plugins/upload.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 10ms
request #38 packet (preview):
GET /wp-content/plugins/upload.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1881985005.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #39 ---
URL: http://127.0.0.1:32828/wp-content/plugins/shell/
Path: /wp-content/plugins/shell/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 11ms
request #39 packet (preview):
GET /wp-content/plugins/shell/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1267918767.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #40 ---
URL: http://127.0.0.1:32828/wp-content/plugins/backdoor/
Path: /wp-content/plugins/backdoor/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 10ms
request #40 packet (preview):
GET /wp-content/plugins/backdoor/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1123648761.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #41 ---
URL: http://127.0.0.1:32828/wp-content/plugins/hidden/
Path: /wp-content/plugins/hidden/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 12ms
request #41 packet (preview):
GET /wp-content/plugins/hidden/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2389185319.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #42 ---
URL: http://127.0.0.1:32828/wp-content/plugins/secret/
Path: /wp-content/plugins/secret/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 15ms
request #42 packet (preview):
GET /wp-content/plugins/secret/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1719022209.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #43 ---
URL: http://127.0.0.1:32828/wp-content/plugins/rce.txt
Path: /wp-content/plugins/rce.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 14ms
request #43 packet (preview):
GET /wp-content/plugins/rce.txt HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1557130485.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #44 ---
URL: http://127.0.0.1:32828/wp-content/plugins/wpengine/
Path: /wp-content/plugins/wpengine/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 13ms
request #44 packet (preview):
GET /wp-content/plugins/wpengine/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3294587634.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #45 ---
URL: http://127.0.0.1:32828/wp-content/plugins/anything.php
Path: /wp-content/plugins/anything.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 14ms
request #45 packet (preview):
GET /wp-content/plugins/anything.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-383080876.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #46 ---
URL: http://127.0.0.1:32828/wp-content/plugins/image-upload/
Path: /wp-content/plugins/image-upload/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 10ms
request #46 packet (preview):
GET /wp-content/plugins/image-upload/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2602113860.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #47 ---
URL: http://127.0.0.1:32828/wp-content/plugins/file-upload/
Path: /wp-content/plugins/file-upload/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 12ms
request #47 packet (preview):
GET /wp-content/plugins/file-upload/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2818644020.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #48 ---
URL: http://127.0.0.1:32828/wp-content/plugins/wp-json/
Path: /wp-content/plugins/wp-json/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 9ms
request #48 packet (preview):
GET /wp-content/plugins/wp-json/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-494754381.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #49 ---
URL: http://127.0.0.1:32828/wp-content/plugins/rest/
Path: /wp-content/plugins/rest/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 14ms
request #49 packet (preview):
GET /wp-content/plugins/rest/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1784987306.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #50 ---
URL: http://127.0.0.1:32828/wp-content/plugins/wp-content/uploads/
Path: /wp-content/plugins/wp-content/uploads/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 18ms
request #50 packet (preview):
GET /wp-content/plugins/wp-content/uploads/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3259897922.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:33 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-content/plugins/akismet/readme.txt | 403 | 317 | 20ms | 
2 | /wp-content/plugins/akismet/akismet.php | 403 | 317 | 26ms | 
3 | /wp-content/plugins/wp-job-manager/job-manager.php | 404 | 314 | 6ms | 
4 | /wp-content/plugins/wpdiscuz/wpdiscuz.php | 404 | 314 | 12ms | 
5 | /wp-content/plugins/contact-form-7/wp-contact-form-7.php | 404 | 314 | 13ms | 
6 | /wp-content/plugins/hello.php | 500 | 0 | 20ms | 
7 | /wp-content/plugins/index.php | 200 | 0 | 19ms | 
8 | /wp-content/plugins/debug.log | 404 | 314 | 21ms | 
9 | /wp-content/plugins/error_log | 404 | 314 | 12ms | 
10 | /wp-content/plugins/phpinfo.php | 404 | 314 | 11ms | 
11 | /wp-content/plugins/test.php | 404 | 314 | 16ms | 
12 | /wp-content/plugins/info.php | 404 | 314 | 20ms | 
13 | /wp-content/plugins/shell.php | 404 | 314 | 21ms | 
14 | /wp-content/plugins/cmd.php | 404 | 314 | 20ms | 
15 | /wp-content/plugins/backdoor.php | 404 | 314 | 19ms | 
16 | /wp-content/plugins/wp-cache.php | 404 | 314 | 11ms | 
17 | /wp-content/plugins/backup.zip | 404 | 314 | 11ms | 
18 | /wp-content/plugins/db.sql | 404 | 314 | 12ms | 
19 | /wp-content/plugins/wp-config.php.bak | 404 | 314 | 20ms | 
20 | /wp-content/plugins/uploads/ | 404 | 314 | 19ms | 
21 | /wp-content/plugins/uploads/index.php | 404 | 314 | 10ms | 
22 | /wp-content/plugins/uploads/debug.log | 404 | 314 | 15ms | 
23 | /wp-content/plugins/debug-bar/ | 404 | 314 | 8ms | 
24 | /wp-content/plugins/simply-static/ | 404 | 314 | 9ms | 
25 | /wp-content/plugins/wp-cron.php | 404 | 314 | 6ms | 
26 | /wp-content/plugins/cron.php | 404 | 314 | 12ms | 
27 | /wp-content/plugins/cache/ | 404 | 314 | 19ms | 
28 | /wp-content/plugins/logs/ | 404 | 314 | 19ms | 
29 | /wp-content/plugins/log/ | 404 | 314 | 13ms | 
30 | /wp-content/plugins/tmp/ | 404 | 314 | 18ms | 
31 | /wp-content/plugins/data/ | 404 | 314 | 14ms | 
32 | /wp-content/plugins/files/ | 404 | 314 | 12ms | 
33 | /wp-content/plugins/download/ | 404 | 314 | 15ms | 
34 | /wp-content/plugins/api/ | 404 | 314 | 16ms | 
35 | /wp-content/plugins/tools/ | 404 | 314 | 17ms | 
36 | /wp-content/plugins/flag/ | 404 | 314 | 19ms | 
37 | /wp-content/plugins/flag.txt | 404 | 314 | 17ms | 
38 | /wp-content/plugins/upload.php | 404 | 314 | 10ms | 
39 | /wp-content/plugins/shell/ | 404 | 314 | 11ms | 
40 | /wp-content/plugins/backdoor/ | 404 | 314 | 10ms | 
41 | /wp-content/plugins/hidden/ | 404 | 314 | 12ms | 
42 | /wp-content/plugins/secret/ | 404 | 314 | 15ms | 
43 | /wp-content/plugins/rce.txt | 404 | 314 | 14ms | 
44 | /wp-content/plugins/wpengine/ | 404 | 314 | 13ms | 
45 | /wp-content/plugins/anything.php | 404 | 314 | 14ms | 
46 | /wp-content/plugins/image-upload/ | 404 | 314 | 10ms | 
47 | /wp-content/plugins/file-upload/ | 404 | 314 | 12ms | 
48 | /wp-content/plugins/wp-json/ | 404 | 314 | 9ms | 
49 | /wp-content/plugins/rest/ | 404 | 314 | 14ms | 
50 | /wp-content/plugins/wp-content/uploads/ | 404 | 314 | 18ms | 

[info] multi-packet summary: requests=50, sent=50, responses=50, filtered=0, errors=0, status=map[200:1 403:2 404:46 500:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/16_do_http_request_probe_plugins_wide2/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/16_do_http_request_probe_plugins_wide2/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/16_do_http_request_probe_plugins_wide2/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/16_do_http_request_probe_plugins_wide2/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/16_do_http_request_probe_plugins_wide2/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/16_do_http_request_probe_plugins_wide2/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/16_do_http_request_probe_plugins_wide2/manifest.json)
