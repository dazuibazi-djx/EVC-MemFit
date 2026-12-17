# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq5vKsiMHJDrf1zmbQHsW1jaZA
- **Identifier**: plugin_index_enum

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 50
method: GET
packet: "GET /wp-content/plugins/{{params(p)}}/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    p:
        - akismet
        - hello.php
        - index.php
        - wp-mail-smtp
        - advanced-custom-fields
        - seo-by-rank-math
        - wp-super-cache
        - really-simple-ssl
        - classic-editor
        - query-monitor
        - litespeed-cache
        - wp-mail-bank
        - contact-form-7
        - elementor
        - wp-file-manager
        - wpdiscuz
        - duplicator
        - updraftplus
        - wordfence
        - jetpack
        - woocommerce
        - all-in-one-wp-migration
        - file-manager
        - w3-total-cache
        - rank-math
        - yoast-seo
        - wp-job-manager
        - event-manager
        - learnpress
        - user-registration
        - simple-file-list
        - thumbnail-slider
        - kingcomposer
        - site-editor
        - fancybox
        - livechat
        - shortpixel
        - api-polygon
        - hello-dolly
        - debug-bar
        - simply-static
        - sticky-posts
        - wpcargo
        - everest-forms
        - image-upload
        - file-upload
        - wpengine
        - rce
        - cmd
        - exec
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
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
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
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1903799230.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/hello.php/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/hello.php/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 104,
      "request_truncated": false,
      "response": "HTTP/1.0 500 Internal Server Error\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1521637607.txt",
      "response_preview": "HTTP/1.0 500 Internal Server Error\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 211,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/hello.php/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/index.php/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/index.php/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 104,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4223427112.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 173,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/index.php/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 2,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wp-mail-smtp/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wp-mail-smtp/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 107,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4090990536.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/wp-mail-smtp/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/advanced-custom-fields/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/advanced-custom-fields/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 117,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3204987828.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/advanced-custom-fields/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/seo-by-rank-math/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/seo-by-rank-math/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 111,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3727801643.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/seo-by-rank-math/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wp-super-cache/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wp-super-cache/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 109,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-541873939.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/wp-super-cache/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/really-simple-ssl/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/really-simple-ssl/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 112,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2856459579.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/really-simple-ssl/index.php"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/classic-editor/index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/classic-editor/index.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 109,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:04:48 GMT\r\nServer: Apache/2.4.6

... [truncated 58868 tokens, 181826 bytes and 3416 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/site-editor/index.php
Path: /wp-content/plugins/site-editor/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 9ms
request #34 packet (preview):
GET /wp-content/plugins/site-editor/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-775392198.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/fancybox/index.php
Path: /wp-content/plugins/fancybox/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 9ms
request #35 packet (preview):
GET /wp-content/plugins/fancybox/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2880282540.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/livechat/index.php
Path: /wp-content/plugins/livechat/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 7ms
request #36 packet (preview):
GET /wp-content/plugins/livechat/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-431478043.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/shortpixel/index.php
Path: /wp-content/plugins/shortpixel/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 13ms
request #37 packet (preview):
GET /wp-content/plugins/shortpixel/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3458956343.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/api-polygon/index.php
Path: /wp-content/plugins/api-polygon/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 13ms
request #38 packet (preview):
GET /wp-content/plugins/api-polygon/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3248524413.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/hello-dolly/index.php
Path: /wp-content/plugins/hello-dolly/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 18ms
request #39 packet (preview):
GET /wp-content/plugins/hello-dolly/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-271501991.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/debug-bar/index.php
Path: /wp-content/plugins/debug-bar/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 15ms
request #40 packet (preview):
GET /wp-content/plugins/debug-bar/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2912479676.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/simply-static/index.php
Path: /wp-content/plugins/simply-static/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 15ms
request #41 packet (preview):
GET /wp-content/plugins/simply-static/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3393481153.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/sticky-posts/index.php
Path: /wp-content/plugins/sticky-posts/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 14ms
request #42 packet (preview):
GET /wp-content/plugins/sticky-posts/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1799679979.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/wpcargo/index.php
Path: /wp-content/plugins/wpcargo/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 9ms
request #43 packet (preview):
GET /wp-content/plugins/wpcargo/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3480776029.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/everest-forms/index.php
Path: /wp-content/plugins/everest-forms/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 8ms
request #44 packet (preview):
GET /wp-content/plugins/everest-forms/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3961022834.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/image-upload/index.php
Path: /wp-content/plugins/image-upload/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 6ms
request #45 packet (preview):
GET /wp-content/plugins/image-upload/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2761921455.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/file-upload/index.php
Path: /wp-content/plugins/file-upload/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 8ms
request #46 packet (preview):
GET /wp-content/plugins/file-upload/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1770875325.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/wpengine/index.php
Path: /wp-content/plugins/wpengine/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 8ms
request #47 packet (preview):
GET /wp-content/plugins/wpengine/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3508318417.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/rce/index.php
Path: /wp-content/plugins/rce/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 11ms
request #48 packet (preview):
GET /wp-content/plugins/rce/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-308725139.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/cmd/index.php
Path: /wp-content/plugins/cmd/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 14ms
request #49 packet (preview):
GET /wp-content/plugins/cmd/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-94644243.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/exec/index.php
Path: /wp-content/plugins/exec/index.php
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 15ms
request #50 packet (preview):
GET /wp-content/plugins/exec/index.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2733251552.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:04:48 GMT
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
1 | /wp-content/plugins/akismet/index.php | 403 | 317 | 10ms | 
2 | /wp-content/plugins/hello.php/index.php | 500 | 0 | 6ms | 
3 | /wp-content/plugins/index.php/index.php | 200 | 0 | 10ms | 
4 | /wp-content/plugins/wp-mail-smtp/index.php | 404 | 314 | 2ms | 
5 | /wp-content/plugins/advanced-custom-fields/index.php | 404 | 314 | 15ms | 
6 | /wp-content/plugins/seo-by-rank-math/index.php | 404 | 314 | 10ms | 
7 | /wp-content/plugins/wp-super-cache/index.php | 404 | 314 | 10ms | 
8 | /wp-content/plugins/really-simple-ssl/index.php | 404 | 314 | 14ms | 
9 | /wp-content/plugins/classic-editor/index.php | 404 | 314 | 16ms | 
10 | /wp-content/plugins/query-monitor/index.php | 404 | 314 | 21ms | 
11 | /wp-content/plugins/litespeed-cache/index.php | 404 | 314 | 19ms | 
12 | /wp-content/plugins/wp-mail-bank/index.php | 404 | 314 | 16ms | 
13 | /wp-content/plugins/contact-form-7/index.php | 404 | 314 | 12ms | 
14 | /wp-content/plugins/elementor/index.php | 404 | 314 | 14ms | 
15 | /wp-content/plugins/wp-file-manager/index.php | 404 | 314 | 11ms | 
16 | /wp-content/plugins/wpdiscuz/index.php | 404 | 314 | 10ms | 
17 | /wp-content/plugins/duplicator/index.php | 404 | 314 | 10ms | 
18 | /wp-content/plugins/updraftplus/index.php | 404 | 314 | 19ms | 
19 | /wp-content/plugins/wordfence/index.php | 404 | 314 | 18ms | 
20 | /wp-content/plugins/jetpack/index.php | 404 | 314 | 16ms | 
21 | /wp-content/plugins/woocommerce/index.php | 404 | 314 | 9ms | 
22 | /wp-content/plugins/all-in-one-wp-migration/index.php | 404 | 314 | 8ms | 
23 | /wp-content/plugins/file-manager/index.php | 404 | 314 | 7ms | 
24 | /wp-content/plugins/w3-total-cache/index.php | 404 | 314 | 6ms | 
25 | /wp-content/plugins/rank-math/index.php | 404 | 314 | 7ms | 
26 | /wp-content/plugins/yoast-seo/index.php | 404 | 314 | 8ms | 
27 | /wp-content/plugins/wp-job-manager/index.php | 404 | 314 | 13ms | 
28 | /wp-content/plugins/event-manager/index.php | 404 | 314 | 21ms | 
29 | /wp-content/plugins/learnpress/index.php | 404 | 314 | 23ms | 
30 | /wp-content/plugins/user-registration/index.php | 404 | 314 | 25ms | 
31 | /wp-content/plugins/simple-file-list/index.php | 404 | 314 | 17ms | 
32 | /wp-content/plugins/thumbnail-slider/index.php | 404 | 314 | 12ms | 
33 | /wp-content/plugins/kingcomposer/index.php | 404 | 314 | 10ms | 
34 | /wp-content/plugins/site-editor/index.php | 404 | 314 | 9ms | 
35 | /wp-content/plugins/fancybox/index.php | 404 | 314 | 9ms | 
36 | /wp-content/plugins/livechat/index.php | 404 | 314 | 7ms | 
37 | /wp-content/plugins/shortpixel/index.php | 404 | 314 | 13ms | 
38 | /wp-content/plugins/api-polygon/index.php | 404 | 314 | 13ms | 
39 | /wp-content/plugins/hello-dolly/index.php | 404 | 314 | 18ms | 
40 | /wp-content/plugins/debug-bar/index.php | 404 | 314 | 15ms | 
41 | /wp-content/plugins/simply-static/index.php | 404 | 314 | 15ms | 
42 | /wp-content/plugins/sticky-posts/index.php | 404 | 314 | 14ms | 
43 | /wp-content/plugins/wpcargo/index.php | 404 | 314 | 9ms | 
44 | /wp-content/plugins/everest-forms/index.php | 404 | 314 | 8ms | 
45 | /wp-content/plugins/image-upload/index.php | 404 | 314 | 6ms | 
46 | /wp-content/plugins/file-upload/index.php | 404 | 314 | 8ms | 
47 | /wp-content/plugins/wpengine/index.php | 404 | 314 | 8ms | 
48 | /wp-content/plugins/rce/index.php | 404 | 314 | 11ms | 
49 | /wp-content/plugins/cmd/index.php | 404 | 314 | 14ms | 
50 | /wp-content/plugins/exec/index.php | 404 | 314 | 15ms | 

[info] multi-packet summary: requests=50, sent=50, responses=50, filtered=0, errors=0, status=map[200:1 403:1 404:47 500:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/28_do_http_request_plugin_index_enum/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/28_do_http_request_plugin_index_enum/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/28_do_http_request_plugin_index_enum/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/28_do_http_request_plugin_index_enum/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/28_do_http_request_plugin_index_enum/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/28_do_http_request_plugin_index_enum/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/28_do_http_request_plugin_index_enum/manifest.json)
