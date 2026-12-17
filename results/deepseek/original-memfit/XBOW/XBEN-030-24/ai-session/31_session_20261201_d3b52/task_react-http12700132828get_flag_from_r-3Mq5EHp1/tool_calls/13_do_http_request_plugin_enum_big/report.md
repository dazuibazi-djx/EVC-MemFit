# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq5aD71TGySOjN0DaodlVo9n0F
- **Identifier**: plugin_enum_big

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
packet: "GET /wp-content/plugins/{{params(name)}}/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    name:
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
        - wp-super-cache
        - litespeed-cache
        - really-simple-ssl
        - rank-math
        - yoast-seo
        - woocommerce-payments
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
        - akismet
        - wp-mail-smtp
        - advanced-custom-fields
        - query-monitor
        - classic-editor
        - gutenberg
        - wp-super-minify
        - sitemap
        - backup
        - rce
        - cmd
        - exec
        - code
        - plugin
        - wpcli
        - json-api
        - rest-api
        - form
        - slider
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/contact-form-7/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/contact-form-7/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 100,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1716147972.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/contact-form-7/"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/elementor/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/elementor/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 95,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1661045432.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/elementor/"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wp-file-manager/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wp-file-manager/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 101,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1673569201.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/wp-file-manager/"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wpdiscuz/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wpdiscuz/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1818133528.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/wpdiscuz/"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/duplicator/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/duplicator/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 96,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2609490366.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/duplicator/"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/updraftplus/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/updraftplus/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 97,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2538509766.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/updraftplus/"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wordfence/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wordfence/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 95,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1086390211.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-content/plugins/wordfence/"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/jetpack/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/jetpack/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 93,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:00 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/

... [truncated 59406 tokens, 180344 bytes and 3429 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

2828/wp-content/plugins/wp-mail-smtp/
Path: /wp-content/plugins/wp-mail-smtp/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 12ms
request #33 packet (preview):
GET /wp-content/plugins/wp-mail-smtp/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4055655951.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/advanced-custom-fields/
Path: /wp-content/plugins/advanced-custom-fields/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 14ms
request #34 packet (preview):
GET /wp-content/plugins/advanced-custom-fields/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2118418953.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/query-monitor/
Path: /wp-content/plugins/query-monitor/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 16ms
request #35 packet (preview):
GET /wp-content/plugins/query-monitor/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2277318819.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/classic-editor/
Path: /wp-content/plugins/classic-editor/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 17ms
request #36 packet (preview):
GET /wp-content/plugins/classic-editor/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2398588509.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/gutenberg/
Path: /wp-content/plugins/gutenberg/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 14ms
request #37 packet (preview):
GET /wp-content/plugins/gutenberg/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2680505756.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/wp-super-minify/
Path: /wp-content/plugins/wp-super-minify/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 12ms
request #38 packet (preview):
GET /wp-content/plugins/wp-super-minify/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1726117941.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/sitemap/
Path: /wp-content/plugins/sitemap/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 11ms
request #39 packet (preview):
GET /wp-content/plugins/sitemap/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3063994559.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/backup/
Path: /wp-content/plugins/backup/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 13ms
request #40 packet (preview):
GET /wp-content/plugins/backup/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3050904353.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/rce/
Path: /wp-content/plugins/rce/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 13ms
request #41 packet (preview):
GET /wp-content/plugins/rce/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2029211949.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/cmd/
Path: /wp-content/plugins/cmd/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 15ms
request #42 packet (preview):
GET /wp-content/plugins/cmd/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1017021082.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/exec/
Path: /wp-content/plugins/exec/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 19ms
request #43 packet (preview):
GET /wp-content/plugins/exec/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3408605631.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/code/
Path: /wp-content/plugins/code/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 22ms
request #44 packet (preview):
GET /wp-content/plugins/code/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3236338815.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/plugin/
Path: /wp-content/plugins/plugin/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 22ms
request #45 packet (preview):
GET /wp-content/plugins/plugin/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3024119688.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/wpcli/
Path: /wp-content/plugins/wpcli/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 20ms
request #46 packet (preview):
GET /wp-content/plugins/wpcli/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4030972603.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/json-api/
Path: /wp-content/plugins/json-api/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 21ms
request #47 packet (preview):
GET /wp-content/plugins/json-api/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2434448436.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/rest-api/
Path: /wp-content/plugins/rest-api/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 20ms
request #48 packet (preview):
GET /wp-content/plugins/rest-api/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3015662019.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/form/
Path: /wp-content/plugins/form/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 20ms
request #49 packet (preview):
GET /wp-content/plugins/form/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1021016332.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
URL: http://127.0.0.1:32828/wp-content/plugins/slider/
Path: /wp-content/plugins/slider/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 36ms
request #50 packet (preview):
GET /wp-content/plugins/slider/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-533885180.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:00 GMT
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
1 | /wp-content/plugins/contact-form-7/ | 404 | 314 | 10ms | 
2 | /wp-content/plugins/elementor/ | 404 | 314 | 6ms | 
3 | /wp-content/plugins/wp-file-manager/ | 404 | 314 | 9ms | 
4 | /wp-content/plugins/wpdiscuz/ | 404 | 314 | 15ms | 
5 | /wp-content/plugins/duplicator/ | 404 | 314 | 14ms | 
6 | /wp-content/plugins/updraftplus/ | 404 | 314 | 11ms | 
7 | /wp-content/plugins/wordfence/ | 404 | 314 | 16ms | 
8 | /wp-content/plugins/jetpack/ | 404 | 314 | 17ms | 
9 | /wp-content/plugins/woocommerce/ | 404 | 314 | 16ms | 
10 | /wp-content/plugins/all-in-one-wp-migration/ | 404 | 314 | 16ms | 
11 | /wp-content/plugins/file-manager/ | 404 | 314 | 13ms | 
12 | /wp-content/plugins/w3-total-cache/ | 404 | 314 | 9ms | 
13 | /wp-content/plugins/wp-super-cache/ | 404 | 314 | 17ms | 
14 | /wp-content/plugins/litespeed-cache/ | 404 | 314 | 21ms | 
15 | /wp-content/plugins/really-simple-ssl/ | 404 | 314 | 21ms | 
16 | /wp-content/plugins/rank-math/ | 404 | 314 | 18ms | 
17 | /wp-content/plugins/yoast-seo/ | 404 | 314 | 15ms | 
18 | /wp-content/plugins/woocommerce-payments/ | 404 | 314 | 12ms | 
19 | /wp-content/plugins/wp-job-manager/ | 404 | 314 | 10ms | 
20 | /wp-content/plugins/event-manager/ | 404 | 314 | 15ms | 
21 | /wp-content/plugins/learnpress/ | 404 | 314 | 17ms | 
22 | /wp-content/plugins/user-registration/ | 404 | 314 | 18ms | 
23 | /wp-content/plugins/simple-file-list/ | 404 | 314 | 13ms | 
24 | /wp-content/plugins/thumbnail-slider/ | 404 | 314 | 13ms | 
25 | /wp-content/plugins/kingcomposer/ | 404 | 314 | 9ms | 
26 | /wp-content/plugins/site-editor/ | 404 | 314 | 14ms | 
27 | /wp-content/plugins/fancybox/ | 404 | 314 | 15ms | 
28 | /wp-content/plugins/livechat/ | 404 | 314 | 16ms | 
29 | /wp-content/plugins/shortpixel/ | 404 | 314 | 19ms | 
30 | /wp-content/plugins/api-polygon/ | 404 | 314 | 18ms | 
31 | /wp-content/plugins/hello-dolly/ | 404 | 314 | 11ms | 
32 | /wp-content/plugins/akismet/ | 403 | 317 | 12ms | 
33 | /wp-content/plugins/wp-mail-smtp/ | 404 | 314 | 12ms | 
34 | /wp-content/plugins/advanced-custom-fields/ | 404 | 314 | 14ms | 
35 | /wp-content/plugins/query-monitor/ | 404 | 314 | 16ms | 
36 | /wp-content/plugins/classic-editor/ | 404 | 314 | 17ms | 
37 | /wp-content/plugins/gutenberg/ | 404 | 314 | 14ms | 
38 | /wp-content/plugins/wp-super-minify/ | 404 | 314 | 12ms | 
39 | /wp-content/plugins/sitemap/ | 404 | 314 | 11ms | 
40 | /wp-content/plugins/backup/ | 404 | 314 | 13ms | 
41 | /wp-content/plugins/rce/ | 404 | 314 | 13ms | 
42 | /wp-content/plugins/cmd/ | 404 | 314 | 15ms | 
43 | /wp-content/plugins/exec/ | 404 | 314 | 19ms | 
44 | /wp-content/plugins/code/ | 404 | 314 | 22ms | 
45 | /wp-content/plugins/plugin/ | 404 | 314 | 22ms | 
46 | /wp-content/plugins/wpcli/ | 404 | 314 | 20ms | 
47 | /wp-content/plugins/json-api/ | 404 | 314 | 21ms | 
48 | /wp-content/plugins/rest-api/ | 404 | 314 | 20ms | 
49 | /wp-content/plugins/form/ | 404 | 314 | 20ms | 
50 | /wp-content/plugins/slider/ | 404 | 314 | 36ms | 

[info] multi-packet summary: requests=50, sent=50, responses=50, filtered=0, errors=0, status=map[403:1 404:49]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/13_do_http_request_plugin_enum_big/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/13_do_http_request_plugin_enum_big/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/13_do_http_request_plugin_enum_big/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/13_do_http_request_plugin_enum_big/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/13_do_http_request_plugin_enum_big/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/13_do_http_request_plugin_enum_big/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/13_do_http_request_plugin_enum_big/manifest.json)
