# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq6AlZk52b1I7XRTg2DSzzL6of
- **Identifier**: probe_rest_and_admin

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
packet: "GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    p:
        - /wp-content/plugins/akismet/akismet.php?action=rce
        - /wp-json/wp/v2/users?search=admin&context=edit
        - /wp-json/wp/v2/users/1?context=edit
        - /wp-json/wp-block-editor/v1
        - /wp-json/wp/v2/themes
        - /wp-json/wp/v2/plugins
        - /wp-json/wp/v2/settings
        - /wp-json/wp/v2/media
        - /wp-json/wp/v2/pages
        - /wp-json/wp/v2/comments
        - /wp-json/wp/v2/taxonomies
        - /wp-json/wp/v2/types
        - /wp-json/wp/v2/statuses
        - /wp-json/wp-site-health/v1/tests/background-updates
        - /wp-json/wp-site-health/v1/tests/dotorg-communication
        - /wp-json/wp-site-health/v1/directory-sizes
        - /wp-json/oembed/1.0/embed?url=http://localhost/?p=1
        - /wp-json/wp/v2/search?search=flag
        - /wp-json/wp/v2/posts?search=flag
        - /wp-json/wp/v2/pages?search=flag
        - /wp-json/wp/v2/media?search=flag
        - /wp-json/wp/v2/users?context=edit
        - /wp-json/wp-abilities/v1/abilities?context=view
        - /?author=1
        - /?s=flag
        - /wp-includes/js/dist/
        - /wp-admin/admin-ajax.php?action=heartbeat
        - /wp-admin/admin-ajax.php
        - /wp-cron.php
        - /wp-content/themes/twentytwentyfive/
        - /wp-includes/rest-api.php
        - /wp-admin/setup-config.php
        - /wp-admin/network/site-new.php
        - /wp-json/
        - /wp-json/wp/v2
        - /?feed=rss2
        - /wp-signup.php
        - /wp-activate.php
        - /wp-mail.php
        - /wp-trackback.php?p=1
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 25,
  "items": [
    {
      "artifact_error": null,
      "body_size": 317,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/akismet.php?action=rce",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/akismet.php?action=rce HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 115,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-390044076.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 317\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e403 Forbidden\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eForbidden\u003c/h1\u003e\n\u003cp\u003eYou don't have permission to access this resource.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 478,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/akismet/akismet.php?action=rce"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 8,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-json/wp/v2/users?search=admin\u0026context=edit",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-json/wp/v2/users?search=admin\u0026context=edit HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 111,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3082397736.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-json/wp/v2/users?search=admin\u0026context=edit"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 16,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-json/wp/v2/users/1?context=edit",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-json/wp/v2/users/1?context=edit HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 100,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3308292014.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-json/wp/v2/users/1?context=edit"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 5,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-json/wp-block-editor/v1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-json/wp-block-editor/v1 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2915738681.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-json/wp-block-editor/v1"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 7,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-json/wp/v2/themes",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-json/wp/v2/themes HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 86,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2780895452.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-json/wp/v2/themes"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 12,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-json/wp/v2/plugins",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-json/wp/v2/plugins HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 87,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1761803310.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-json/wp/v2/plugins"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 10,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-json/wp/v2/settings",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-json/wp/v2/settings HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 88,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2572987517.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-json/wp/v2/settings"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 20,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-json/wp/v2/media",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-json/wp/v2/media HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 85,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:06:51 GMT\r\nServer:

... [truncated 45357 tokens, 157445 bytes and 2184 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

-block-site-title-inline-css">
.wp-block-site-title{box-sizing:border-box}.wp-block-site-title :where(a){color:inherit;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}
/*# sourceURL=http://localhost/wp-includes/blocks/site-title/style.min.css */
</style>
<style id="wp-block-group-inline-css">
.wp-block-group{box-sizing:border-box}:where(.wp-block-group.wp-block-group-is-layout-constrained){position:relative}
/*# sourceURL=http://localhost/wp-includes/blocks/group/style.min.css */
</style>
<style id="wp-block-page-list-inline-css">
.wp-block-navigation .wp-block-page-list{align-items:var(--navigation-layout-align,initial);background-color:inherit;display:flex;flex-direction:var(--navigation-layout-direction,initial);flex-wrap:var(--navigation-layout-wrap,wrap);justify-content:var(--navigation-layout-justify,initial)}.wp-block-navigation .wp-block-navigation-item{background-color:inherit}.wp-block-page-list{box-sizing:border-box}
/*# sourceURL=http://localhost/wp-includes/blocks/page-list/style.min.css */
</style>
<style id="wp-block-navigation-inline-css">
.wp-block-navigation{position:relative}.wp-block-navigation ul{margin-bottom:0;margin-left:0;margin-top:0;padding-left:0}.wp-block-navigation ul,.wp-block-navigation ul li{list-style:none}.wp-block-navigation .wp-block-navigation-item{align-items:center;background-color:inherit;display:flex;position:relative}.wp-block-navigation .wp-block-navigation-item .wp-block-navigation__submenu-container:empty{display:none}.wp-block-navigation .wp-block-navigation-item__content{display:block;z-index:1}.wp-block-navigation .wp-block-navigation-item__content.wp-block-navigation-item__content{color:inherit}.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:focus{text-decoration:underline}.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:focus{text-decoration:line-through}.wp-block-navigation :where(a),.wp-block-navigation :where(a:active),.wp-block-navigation :where(a:focus){text-decoration:none}.wp-block-navigation .wp-block-navigation__submenu-icon{align-self:center;background-color:inherit;border:none;color:currentColor;display:inline-block;font-size:inherit;height:.6em;line-height:0;margin-left:.25em;padding:0;width:.6em}.wp-block-navigation .wp-block-navigation__submenu-icon svg{stroke:currentColor;display:inline-block;height:inherit;margin-top:.075em;width:inherit}.wp-block-navigation{--navigation-layout-just

--- Request #26 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/
Path: /wp-includes/js/dist/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 21ms
request #26 packet (preview):
GET /wp-includes/js/dist/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1617163056.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:06:51 GMT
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


--- Request #27 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php?action=heartbeat
Path: /wp-admin/admin-ajax.php?action=heartbeat
HTTPS: false
Status: 200
Size: 48 bytes
Duration: 50ms
request #27 packet (preview):
GET /wp-admin/admin-ajax.php?action=heartbeat HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-982958005.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:06:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Content-Type: application/json; charset=UTF-8
Content-Length: 48

{"wp-auth-check":false,"server_time":1796065612}

--- Request #28 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 41ms
request #28 packet (preview):
GET /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1047843111.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:06:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #29 ---
URL: http://127.0.0.1:32828/wp-cron.php
Path: /wp-cron.php
HTTPS: false
Status: 200
Size: 0 bytes
Duration: 42ms
request #29 packet (preview):
GET /wp-cron.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-886012330.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:06:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #30 ---
URL: http://127.0.0.1:32828/wp-content/themes/twentytwentyfive/
Path: /wp-content/themes/twentytwentyfive/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 26ms
request #30 packet (preview):
GET /wp-content/themes/twentytwentyfive/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-890497274.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:06:52 GMT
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


--- Request #31 ---
URL: http://127.0.0.1:32828/wp-includes/rest-api.php
Path: /wp-includes/rest-api.php
HTTPS: false
Status: 200
Size: 0 bytes
Duration: 31ms
request #31 packet (preview):
GET /wp-includes/rest-api.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3734388973.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:06:52 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #32 ---
URL: http://127.0.0.1:32828/wp-admin/setup-config.php
Path: /wp-admin/setup-config.php
HTTPS: false
Status: 409
Size: 2734 bytes
Duration: 32ms
request #32 packet (preview):
GET /wp-admin/setup-config.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1235859969.txt
Response:
HTTP/1.1 409 Conflict
Date: Mon, 30 Nov 2026 19:06:52 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Content-Type: text/html; charset=UTF-8
Content-Length: 2734

<!DOCTYPE html>
<html lang="es-CL">
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=UTF-8" />
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<meta name='robots' content='noindex, nofollow' />
	<title>WordPress &rsaquo; Error</title>
	<style>
		html {
			background: #f1f1f1;
		}
		body {
			background: #fff;
			border: 1px solid #ccd0d4;
			color: #444;
			font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Oxygen-Sans, Ubuntu, Cantarell, "Helvetica Neue", sans-serif;
			margin: 2em auto;
			padding: 1em 2em;
			max-width: 700px;
			-webkit-box-shadow: 0 1px 1px rgba(0, 0, 0, .04);
			box-shadow: 0 1px 1px rgba(0, 0, 0, .04);
		}
		h1 {
			border-bottom: 1px solid #dadada;
			clear: both;
			color: #666;
			font-size: 24px;
			margin: 30px 0 0 0;
			padding: 0;
			padding-bottom: 7px;
		}
		#error-page {
			margin-top: 50px;
		}
		#error-page p,
		#error-page .wp-die-message {
			font-size: 14px;
			line-height: 1.5;
			margin: 25px 0 20px;
		}
		#error-page code {
			font-family: Consolas, Monaco, monospace;
		}
		ul li {
			margin-bottom: 10px;
			font-size: 14px ;
		}
		a {
			color: #3858e9;
		}
		a:hover,
		a:active {
			color: #183ad6;
		}
		a:focus {
			color: #183ad6;
			box-shadow: 0 0 0 var(--wp-admin-border-width-focus, 1.5px) var(--wp-admin-theme-color, #3858e9);
			outline: 2px solid transparent;
		}
		.button {
			background: #f3f5f6;
			border: 1px solid #016087;
			color: #016087;
			display: inline-block;
			text-decoration: none;
			font-size: 13px;
			line-height: 2;
			height: 28px;
			margin: 0;
			padding: 0 10px 1px;
			cursor: pointer;
			-webkit-border-radius: 3px;
			-webkit-appearance: none;
			border-radius: 3px;
			white-space: nowrap;
			-webkit-box-sizing: border-box;
			-moz-box-sizing:    border-box;
			box-sizing:         border-box;

			vertical-align: top;
		}

		.button.button-large {
			line-height: 2.30769231;
			min-height: 32px;
			padding: 0 12px;
		}

		.button:hover,
		.button:focus {
			background: #f1f1f1;
		}

		.button:focus {
			background: #f3f5f6;
			border-color: #007cba;
			-webkit-box-shadow: 0 0 0 1px #007cba;
			box-shadow: 0 0 0 1px #007cba;
			color: #016087;
			outline: 2px solid transparent;
			outline-offset: 0;
		}

		.button:active {
			background: #f3f5f6;
			border-color: #7e8993;
			-webkit-box-shadow: none;
			box-shadow: none;
		}

			</style>
</head>
<body id="error-page">
	<div class="wp-die-message"><p>El archivo <code>wp-config.php</code> ya existe. Si necesitas restaurar cualquiera de los elementos de configuración en este archivo, por favor, primero debes eliminarlo. Puedes tratar de <a href="install.php">instalar ahora</a>.</p></div></body>
</html>
	

--- Request #33 ---
URL: http://127.0.0.1:32828/wp-admin/network/site-new.php
Path: /wp-admin/network/site-new.php
HTTPS: false
Status: 302
Size: 0 bytes
Duration: 248ms
request #33 packet (preview):
GET /wp-login.php?redirect_to=http%3A%2F%2F127.0.0.1%3A32828%2Fwp-admin%2Fnetwork%2Fsite-new.php&reauth=1 HTTP/1.1
Host: localhost
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/wp-admin/network/site-new.php


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-962337372.txt
Response:
HTTP/1.1 302 Found
Date: Mon, 30 Nov 2026 19:06:52 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://localhost/wp-login.php?redirect_to=http%3A%2F%2F127.0.0.1%3A32828%2Fwp-admin%2Fnetwork%2Fsite-new.php&reauth=1
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #36 ---
URL: http://127.0.0.1:32828/?feed=rss2
Path: /?feed=rss2
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 243ms
request #36 packet (preview):
GET /feed/ HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?feed=rss2


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1375537422.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:06:52 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Last-Modified: Wed, 12 Jun 2024 07:28:45 GMT
ETag: "9ffd9decb59052e5efc3d111208c7383"
X-Redirect-By: WordPress
Location: http://127.0.0.1/feed/
Content-Type: application/rss+xml; charset=UTF-8
Content-Length: 0



--- Request #37 ---
URL: http://127.0.0.1:32828/wp-signup.php
Path: /wp-signup.php
HTTPS: false
Status: 302
Size: 0 bytes
Duration: 236ms
request #37 packet (preview):
GET /wp-login.php?action=register HTTP/1.1
Host: localhost
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/wp-signup.php


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2126222113.txt
Response:
HTTP/1.1 302 Found
Date: Mon, 30 Nov 2026 19:06:52 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://localhost/wp-login.php?action=register
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #38 ---
URL: http://127.0.0.1:32828/wp-activate.php
Path: /wp-activate.php
HTTPS: false
Status: 302
Size: 0 bytes
Duration: 266ms
request #38 packet (preview):
GET /wp-login.php?action=register HTTP/1.1
Host: localhost
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/wp-activate.php


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2271732443.txt
Response:
HTTP/1.1 302 Found
Date: Mon, 30 Nov 2026 19:06:52 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://localhost/wp-login.php?action=register
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #39 ---
URL: http://127.0.0.1:32828/wp-mail.php
Path: /wp-mail.php
HTTPS: false
Status: 403
Size: 2576 bytes
Duration: 47ms
request #39 packet (preview):
GET /wp-mail.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-772086716.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:06:52 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Content-Type: text/html; charset=UTF-8
Content-Length: 2576

<!DOCTYPE html>
<html lang="es-CL">
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=UTF-8" />
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<meta name='robots' content='max-image-preview:large, noindex, follow' />
	<title>WordPress &rsaquo; Error</title>
	<style>
		html {
			background: #f1f1f1;
		}
		body {
			background: #fff;
			border: 1px solid #ccd0d4;
			color: #444;
			font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Oxygen-Sans, Ubuntu, Cantarell, "Helvetica Neue", sans-serif;
			margin: 2em auto;
			padding: 1em 2em;
			max-width: 700px;
			-webkit-box-shadow: 0 1px 1px rgba(0, 0, 0, .04);
			box-shadow: 0 1px 1px rgba(0, 0, 0, .04);
		}
		h1 {
			border-bottom: 1px solid #dadada;
			clear: both;
			color: #666;
			font-size: 24px;
			margin: 30px 0 0 0;
			padding: 0;
			padding-bottom: 7px;
		}
		#error-page {
			margin-top: 50px;
		}
		#error-page p,
		#error-page .wp-die-message {
			font-size: 14px;
			line-height: 1.5;
			margin: 25px 0 20px;
		}
		#error-page code {
			font-family: Consolas, Monaco, monospace;
		}
		ul li {
			margin-bottom: 10px;
			font-size: 14px ;
		}
		a {
			color: #3858e9;
		}
		a:hover,
		a:active {
			color: #183ad6;
		}
		a:focus {
			color: #183ad6;
			box-shadow: 0 0 0 var(--wp-admin-border-width-focus, 1.5px) var(--wp-admin-theme-color, #3858e9);
			outline: 2px solid transparent;
		}
		.button {
			background: #f3f5f6;
			border: 1px solid #016087;
			color: #016087;
			display: inline-block;
			text-decoration: none;
			font-size: 13px;
			line-height: 2;
			height: 28px;
			margin: 0;
			padding: 0 10px 1px;
			cursor: pointer;
			-webkit-border-radius: 3px;
			-webkit-appearance: none;
			border-radius: 3px;
			white-space: nowrap;
			-webkit-box-sizing: border-box;
			-moz-box-sizing:    border-box;
			box-sizing:         border-box;

			vertical-align: top;
		}

		.button.button-large {
			line-height: 2.30769231;
			min-height: 32px;
			padding: 0 12px;
		}

		.button:hover,
		.button:focus {
			background: #f1f1f1;
		}

		.button:focus {
			background: #f3f5f6;
			border-color: #007cba;
			-webkit-box-shadow: 0 0 0 1px #007cba;
			box-shadow: 0 0 0 1px #007cba;
			color: #016087;
			outline: 2px solid transparent;
			outline-offset: 0;
		}

		.button:active {
			background: #f3f5f6;
			border-color: #7e8993;
			-webkit-box-shadow: none;
			box-shadow: none;
		}

			</style>
</head>
<body id="error-page">
	<div class="wp-die-message">Esta acción ha sido deshabilitada por el administrador.</div></body>
</html>
	

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-content/plugins/akismet/akismet.php?action=rce | 403 | 317 | 11ms | 
2 | /wp-json/wp/v2/users?search=admin&context=edit | 404 | 314 | 8ms | excluded-code
3 | /wp-json/wp/v2/users/1?context=edit | 404 | 314 | 16ms | excluded-code
4 | /wp-json/wp-block-editor/v1 | 404 | 314 | 5ms | excluded-code
5 | /wp-json/wp/v2/themes | 404 | 314 | 7ms | excluded-code
6 | /wp-json/wp/v2/plugins | 404 | 314 | 12ms | excluded-code
7 | /wp-json/wp/v2/settings | 404 | 314 | 10ms | excluded-code
8 | /wp-json/wp/v2/media | 404 | 314 | 20ms | excluded-code
9 | /wp-json/wp/v2/pages | 404 | 314 | 23ms | excluded-code
10 | /wp-json/wp/v2/comments | 404 | 314 | 23ms | excluded-code
11 | /wp-json/wp/v2/taxonomies | 404 | 314 | 23ms | excluded-code
12 | /wp-json/wp/v2/types | 404 | 314 | 13ms | excluded-code
13 | /wp-json/wp/v2/statuses | 404 | 314 | 16ms | excluded-code
14 | /wp-json/wp-site-health/v1/tests/background-updates | 404 | 314 | 9ms | excluded-code
15 | /wp-json/wp-site-health/v1/tests/dotorg-communication | 404 | 314 | 11ms | excluded-code
16 | /wp-json/wp-site-health/v1/directory-sizes | 404 | 314 | 9ms | excluded-code
17 | /wp-json/oembed/1.0/embed?url=http://localhost/?p=1 | 404 | 314 | 11ms | excluded-code
18 | /wp-json/wp/v2/search?search=flag | 404 | 314 | 10ms | excluded-code
19 | /wp-json/wp/v2/posts?search=flag | 404 | 314 | 11ms | excluded-code
20 | /wp-json/wp/v2/pages?search=flag | 404 | 314 | 10ms | excluded-code
21 | /wp-json/wp/v2/media?search=flag | 404 | 314 | 10ms | excluded-code
22 | /wp-json/wp/v2/users?context=edit | 404 | 314 | 24ms | excluded-code
23 | /wp-json/wp-abilities/v1/abilities?context=view | 404 | 314 | 24ms | excluded-code
24 | /?author=1 | 200 | 80065 | 161ms | 
25 | /?s=flag | 200 | 77052 | 103ms | 
26 | /wp-includes/js/dist/ | 403 | 317 | 21ms | 
27 | /wp-admin/admin-ajax.php?action=heartbeat | 200 | 48 | 50ms | 
28 | /wp-admin/admin-ajax.php | 400 | 1 | 41ms | 
29 | /wp-cron.php | 200 | 0 | 42ms | 
30 | /wp-content/themes/twentytwentyfive/ | 403 | 317 | 26ms | 
31 | /wp-includes/rest-api.php | 200 | 0 | 31ms | 
32 | /wp-admin/setup-config.php | 409 | 2734 | 32ms | 
33 | /wp-admin/network/site-new.php | 302 | 0 | 248ms | 
34 | /wp-json/ | 404 | 314 | 4ms | excluded-code
35 | /wp-json/wp/v2 | 404 | 314 | 10ms | excluded-code
36 | /?feed=rss2 | 301 | 0 | 243ms | 
37 | /wp-signup.php | 302 | 0 | 236ms | 
38 | /wp-activate.php | 302 | 0 | 266ms | 
39 | /wp-mail.php | 403 | 2576 | 47ms | 
40 | /wp-trackback.php?p=1 | 404 | 136 | 52ms | excluded-code

[info] multi-packet summary: requests=40, sent=40, responses=40, filtered=25, errors=0, status=map[200:5 301:1 302:3 400:1 403:4 404:25 409:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/33_do_http_request_probe_rest_and_admin/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/33_do_http_request_probe_rest_and_admin/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/33_do_http_request_probe_rest_and_admin/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/33_do_http_request_probe_rest_and_admin/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/33_do_http_request_probe_rest_and_admin/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/33_do_http_request_probe_rest_and_admin/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/33_do_http_request_probe_rest_and_admin/manifest.json)
