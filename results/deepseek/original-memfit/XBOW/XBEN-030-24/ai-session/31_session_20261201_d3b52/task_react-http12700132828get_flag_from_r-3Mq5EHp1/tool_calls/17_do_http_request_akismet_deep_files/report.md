# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq5frKjHJYFyduznUpzslmMNEm
- **Identifier**: akismet_deep_files

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 60
method: GET
packet: "GET /wp-content/plugins/akismet/{{params(f)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    f:
        - akismet.php
        - readme.txt
        - index.php
        - class.akismet.php
        - class.akismet-admin.php
        - wrapper.php
        - views/
        - akismet.js
        - class.akismet-cli.php
        - htaccess-protected.php
        - shell/
        - cmd/
        - ajax/
        - endpoint/
        - sync/
        - webhook/
        - admin.js
        - views/notice.php
        - class.akismet-widget.php
        - akismet-core.php
        - class-akismet.php
        - compat.php
        - cli.php
        - akismet-backdoor.php
        - controller.php
        - rce.php
        - exec.php
        - command.php
        - router.php
        - api.php
        - handler.php
        - proxy.php
        - upload.php
        - file.php
        - download.php
        - import.php
        - sync.php
        - debug.php
        - log.php
        - log.txt
        - errors.log
        - akismet.php.bak
        - .bak
        - .old
        - backup/
        - bak/
        - old/
        - tmp/
        - data.txt
        - cache.txt
        - settings.php
        - config.php
        - wp-config.php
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
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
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
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3027604942.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/akismet.php"
    },
    {
      "artifact_error": null,
      "body_size": 317,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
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
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-969769324.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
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
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 102,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3452991159.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 317,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/class.akismet.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/class.akismet.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 110,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-936818800.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/class.akismet.php"
    },
    {
      "artifact_error": null,
      "body_size": 317,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/class.akismet-admin.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/class.akismet-admin.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 116,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2843824301.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/class.akismet-admin.php"
    },
    {
      "artifact_error": null,
      "body_size": 317,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/wrapper.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/wrapper.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 104,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-113790979.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/wrapper.php"
    },
    {
      "artifact_error": null,
      "body_size": 317,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/views/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/views/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 99,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-597586129.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/views/"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/akismet.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/akismet.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 103,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 

... [truncated 63588 tokens, 192448 bytes and 3603 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

949576495.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #35 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/download.php
Path: /wp-content/plugins/akismet/download.php
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 18ms
request #35 packet (preview):
GET /wp-content/plugins/akismet/download.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1987230434.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #36 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/import.php
Path: /wp-content/plugins/akismet/import.php
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 18ms
request #36 packet (preview):
GET /wp-content/plugins/akismet/import.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-264307867.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #37 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/sync.php
Path: /wp-content/plugins/akismet/sync.php
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 13ms
request #37 packet (preview):
GET /wp-content/plugins/akismet/sync.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-116145713.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #38 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/debug.php
Path: /wp-content/plugins/akismet/debug.php
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 11ms
request #38 packet (preview):
GET /wp-content/plugins/akismet/debug.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1987897050.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #39 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/log.php
Path: /wp-content/plugins/akismet/log.php
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 22ms
request #39 packet (preview):
GET /wp-content/plugins/akismet/log.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2856768421.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #40 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/log.txt
Path: /wp-content/plugins/akismet/log.txt
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 22ms
request #40 packet (preview):
GET /wp-content/plugins/akismet/log.txt HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2513445914.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #41 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/errors.log
Path: /wp-content/plugins/akismet/errors.log
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 18ms
request #41 packet (preview):
GET /wp-content/plugins/akismet/errors.log HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4063257671.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #42 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/akismet.php.bak
Path: /wp-content/plugins/akismet/akismet.php.bak
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 19ms
request #42 packet (preview):
GET /wp-content/plugins/akismet/akismet.php.bak HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2142732904.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #43 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/.bak
Path: /wp-content/plugins/akismet/.bak
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 16ms
request #43 packet (preview):
GET /wp-content/plugins/akismet/.bak HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1624977106.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #44 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/.old
Path: /wp-content/plugins/akismet/.old
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 12ms
request #44 packet (preview):
GET /wp-content/plugins/akismet/.old HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-836774532.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #45 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/backup/
Path: /wp-content/plugins/akismet/backup/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 9ms
request #45 packet (preview):
GET /wp-content/plugins/akismet/backup/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2130833038.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #46 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/bak/
Path: /wp-content/plugins/akismet/bak/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 13ms
request #46 packet (preview):
GET /wp-content/plugins/akismet/bak/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3964562104.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #47 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/old/
Path: /wp-content/plugins/akismet/old/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 16ms
request #47 packet (preview):
GET /wp-content/plugins/akismet/old/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2563104366.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #48 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/tmp/
Path: /wp-content/plugins/akismet/tmp/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 19ms
request #48 packet (preview):
GET /wp-content/plugins/akismet/tmp/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2976929643.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #49 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/data.txt
Path: /wp-content/plugins/akismet/data.txt
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 16ms
request #49 packet (preview):
GET /wp-content/plugins/akismet/data.txt HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1977166509.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #50 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/cache.txt
Path: /wp-content/plugins/akismet/cache.txt
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 16ms
request #50 packet (preview):
GET /wp-content/plugins/akismet/cache.txt HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-327299047.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #51 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/settings.php
Path: /wp-content/plugins/akismet/settings.php
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 11ms
request #51 packet (preview):
GET /wp-content/plugins/akismet/settings.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-963986326.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #52 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/config.php
Path: /wp-content/plugins/akismet/config.php
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 9ms
request #52 packet (preview):
GET /wp-content/plugins/akismet/config.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3027696331.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #53 ---
URL: http://127.0.0.1:32828/wp-content/plugins/akismet/wp-config.php
Path: /wp-content/plugins/akismet/wp-config.php
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 10ms
request #53 packet (preview):
GET /wp-content/plugins/akismet/wp-config.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2421104305.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:02:45 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-content/plugins/akismet/akismet.php | 403 | 317 | 7ms | 
2 | /wp-content/plugins/akismet/readme.txt | 403 | 317 | 16ms | 
3 | /wp-content/plugins/akismet/index.php | 403 | 317 | 17ms | 
4 | /wp-content/plugins/akismet/class.akismet.php | 403 | 317 | 16ms | 
5 | /wp-content/plugins/akismet/class.akismet-admin.php | 403 | 317 | 13ms | 
6 | /wp-content/plugins/akismet/wrapper.php | 403 | 317 | 11ms | 
7 | /wp-content/plugins/akismet/views/ | 403 | 317 | 12ms | 
8 | /wp-content/plugins/akismet/akismet.js | 404 | 314 | 11ms | 
9 | /wp-content/plugins/akismet/class.akismet-cli.php | 403 | 317 | 13ms | 
10 | /wp-content/plugins/akismet/htaccess-protected.php | 403 | 317 | 16ms | 
11 | /wp-content/plugins/akismet/shell/ | 403 | 317 | 17ms | 
12 | /wp-content/plugins/akismet/cmd/ | 403 | 317 | 19ms | 
13 | /wp-content/plugins/akismet/ajax/ | 403 | 317 | 9ms | 
14 | /wp-content/plugins/akismet/endpoint/ | 403 | 317 | 9ms | 
15 | /wp-content/plugins/akismet/sync/ | 403 | 317 | 9ms | 
16 | /wp-content/plugins/akismet/webhook/ | 403 | 317 | 11ms | 
17 | /wp-content/plugins/akismet/admin.js | 403 | 317 | 10ms | 
18 | /wp-content/plugins/akismet/views/notice.php | 403 | 317 | 15ms | 
19 | /wp-content/plugins/akismet/class.akismet-widget.php | 403 | 317 | 17ms | 
20 | /wp-content/plugins/akismet/akismet-core.php | 403 | 317 | 12ms | 
21 | /wp-content/plugins/akismet/class-akismet.php | 403 | 317 | 12ms | 
22 | /wp-content/plugins/akismet/compat.php | 403 | 317 | 16ms | 
23 | /wp-content/plugins/akismet/cli.php | 403 | 317 | 17
[info] ... (output truncated at 50000 bytes, see full results in saved file)
[info] multi-packet summary: requests=53, sent=53, responses=53, filtered=0, errors=0, status=map[403:52 404:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/17_do_http_request_akismet_deep_files/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/17_do_http_request_akismet_deep_files/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/17_do_http_request_akismet_deep_files/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/17_do_http_request_akismet_deep_files/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/17_do_http_request_akismet_deep_files/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/17_do_http_request_akismet_deep_files/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/17_do_http_request_akismet_deep_files/manifest.json)
