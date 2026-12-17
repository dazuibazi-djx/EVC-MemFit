# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq9iIupR4BohJE9W0TE3qLHfZK
- **Identifier**: probe_plugins_readme

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 200
max-requests: 20
method: GET
query: {}
redirect-times: 3
runtime_id: 35acaa8d-ce95-443c-9bbf-3a84529d29e1
timeout: 10
url: http://127.0.0.1:32832/wp-content/plugins/{{params(p)}}/readme.txt
variables:
    p:
        - contact-form-7
        - woocommerce
        - wp-file-manager
        - elementor
        - wordpress-seo
        - akismet
        - wpforms-lite
        - newsletter
        - updraftplus
        - all-in-one-seo-pack
        - wordfence
        - really-simple-ssl
        - litespeed-cache
        - popup-builder
        - user-registration
        - w3-total-cache
        - duplicate-post
        - wp-statistics
        - tablepress
        - sitepress-multilingual-cms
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
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/contact-form-7/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/contact-form-7/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 214,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-440338260.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/contact-form-7/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/woocommerce/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/woocommerce/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 211,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1458237940.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/woocommerce/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 53,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wp-file-manager/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wp-file-manager/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 215,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-965059234.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/wp-file-manager/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 46,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/elementor/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/elementor/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 209,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2798987976.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/elementor/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 42,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wordpress-seo/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wordpress-seo/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 213,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2612454470.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/wordpress-seo/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/akismet/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/akismet/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 207,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2920438590.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/akismet/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wpforms-lite/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wpforms-lite/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 212,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2008052548.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/wpforms-lite/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 37,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/newsletter/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/newsletter/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 210,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-863444175.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/newsletter/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 52,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/updraftplus/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/updraftplus/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 211,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1375675544.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:35:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTM",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/updraftplus/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/all-in-one-seo-pack/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",


... [truncated 9948 tokens, 63875 bytes and 1208 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/20] http://127.0.0.1:32832/wp-content/plugins/wordfence/readme.txt -> status=404, body=274 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/20] http://127.0.0.1:32832/wp-content/plugins/really-simple-ssl/readme.txt -> status=404, body=274 bytes, duration=52ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/20] http://127.0.0.1:32832/wp-content/plugins/litespeed-cache/readme.txt -> status=404, body=274 bytes, duration=55ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/20] http://127.0.0.1:32832/wp-content/plugins/popup-builder/readme.txt -> status=404, body=274 bytes, duration=56ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/20] http://127.0.0.1:32832/wp-content/plugins/user-registration/readme.txt -> status=404, body=274 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/20] http://127.0.0.1:32832/wp-content/plugins/w3-total-cache/readme.txt -> status=404, body=274 bytes, duration=45ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [17/20] http://127.0.0.1:32832/wp-content/plugins/duplicate-post/readme.txt -> status=404, body=274 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [18/20] http://127.0.0.1:32832/wp-content/plugins/wp-statistics/readme.txt -> status=404, body=274 bytes, duration=51ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [19/20] http://127.0.0.1:32832/wp-content/plugins/tablepress/readme.txt -> status=404, body=274 bytes, duration=54ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [20/20] http://127.0.0.1:32832/wp-content/plugins/sitepress-multilingual-cms/readme.txt -> status=404, body=274 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1387710676.txt
[info] === Batch Request Summary ===
Total: 20, Sent: 20, Responses: 20, Filtered: 0, Transport errors: 0
Status distribution: map[404:20]

--- Request #1 ---
URL: http://127.0.0.1:32832/wp-content/plugins/contact-form-7/readme.txt
Path: /wp-content/plugins/contact-form-7/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 22ms
request #1 packet (preview):
GET /wp-content/plugins/contact-form-7/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-440338260.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #2 ---
URL: http://127.0.0.1:32832/wp-content/plugins/woocommerce/readme.txt
Path: /wp-content/plugins/woocommerce/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 26ms
request #2 packet (preview):
GET /wp-content/plugins/woocommerce/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1458237940.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #3 ---
URL: http://127.0.0.1:32832/wp-content/plugins/wp-file-manager/readme.txt
Path: /wp-content/plugins/wp-file-manager/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 53ms
request #3 packet (preview):
GET /wp-content/plugins/wp-file-manager/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-965059234.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #4 ---
URL: http://127.0.0.1:32832/wp-content/plugins/elementor/readme.txt
Path: /wp-content/plugins/elementor/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 46ms
request #4 packet (preview):
GET /wp-content/plugins/elementor/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2798987976.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #5 ---
URL: http://127.0.0.1:32832/wp-content/plugins/wordpress-seo/readme.txt
Path: /wp-content/plugins/wordpress-seo/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 42ms
request #5 packet (preview):
GET /wp-content/plugins/wordpress-seo/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2612454470.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #6 ---
URL: http://127.0.0.1:32832/wp-content/plugins/akismet/readme.txt
Path: /wp-content/plugins/akismet/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 18ms
request #6 packet (preview):
GET /wp-content/plugins/akismet/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2920438590.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #7 ---
URL: http://127.0.0.1:32832/wp-content/plugins/wpforms-lite/readme.txt
Path: /wp-content/plugins/wpforms-lite/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 10ms
request #7 packet (preview):
GET /wp-content/plugins/wpforms-lite/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2008052548.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #8 ---
URL: http://127.0.0.1:32832/wp-content/plugins/newsletter/readme.txt
Path: /wp-content/plugins/newsletter/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 37ms
request #8 packet (preview):
GET /wp-content/plugins/newsletter/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-863444175.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #9 ---
URL: http://127.0.0.1:32832/wp-content/plugins/updraftplus/readme.txt
Path: /wp-content/plugins/updraftplus/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 52ms
request #9 packet (preview):
GET /wp-content/plugins/updraftplus/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1375675544.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #10 ---
URL: http://127.0.0.1:32832/wp-content/plugins/all-in-one-seo-pack/readme.txt
Path: /wp-content/plugins/all-in-one-seo-pack/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 14ms
request #10 packet (preview):
GET /wp-content/plugins/all-in-one-seo-pack/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2574331181.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #11 ---
URL: http://127.0.0.1:32832/wp-content/plugins/wordfence/readme.txt
Path: /wp-content/plugins/wordfence/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 42ms
request #11 packet (preview):
GET /wp-content/plugins/wordfence/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2152273974.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #12 ---
URL: http://127.0.0.1:32832/wp-content/plugins/really-simple-ssl/readme.txt
Path: /wp-content/plugins/really-simple-ssl/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 52ms
request #12 packet (preview):
GET /wp-content/plugins/really-simple-ssl/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3553858670.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #13 ---
URL: http://127.0.0.1:32832/wp-content/plugins/litespeed-cache/readme.txt
Path: /wp-content/plugins/litespeed-cache/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 55ms
request #13 packet (preview):
GET /wp-content/plugins/litespeed-cache/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3901347409.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #14 ---
URL: http://127.0.0.1:32832/wp-content/plugins/popup-builder/readme.txt
Path: /wp-content/plugins/popup-builder/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 56ms
request #14 packet (preview):
GET /wp-content/plugins/popup-builder/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1712659933.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #15 ---
URL: http://127.0.0.1:32832/wp-content/plugins/user-registration/readme.txt
Path: /wp-content/plugins/user-registration/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 47ms
request #15 packet (preview):
GET /wp-content/plugins/user-registration/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1046193110.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #16 ---
URL: http://127.0.0.1:32832/wp-content/plugins/w3-total-cache/readme.txt
Path: /wp-content/plugins/w3-total-cache/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 45ms
request #16 packet (preview):
GET /wp-content/plugins/w3-total-cache/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2196121104.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #17 ---
URL: http://127.0.0.1:32832/wp-content/plugins/duplicate-post/readme.txt
Path: /wp-content/plugins/duplicate-post/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 50ms
request #17 packet (preview):
GET /wp-content/plugins/duplicate-post/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2762477510.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #18 ---
URL: http://127.0.0.1:32832/wp-content/plugins/wp-statistics/readme.txt
Path: /wp-content/plugins/wp-statistics/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 51ms
request #18 packet (preview):
GET /wp-content/plugins/wp-statistics/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1600173913.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #19 ---
URL: http://127.0.0.1:32832/wp-content/plugins/tablepress/readme.txt
Path: /wp-content/plugins/tablepress/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 54ms
request #19 packet (preview):
GET /wp-content/plugins/tablepress/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3320802176.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

--- Request #20 ---
URL: http://127.0.0.1:32832/wp-content/plugins/sitepress-multilingual-cms/readme.txt
Path: /wp-content/plugins/sitepress-multilingual-cms/readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 44ms
request #20 packet (preview):
GET /wp-content/plugins/sitepress-multilingual-cms/readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2287552331.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:35:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-content/plugins/contact-form-7/readme.txt | 404 | 274 | 22ms | 
2 | /wp-content/plugins/woocommerce/readme.txt | 404 | 274 | 26ms | 
3 | /wp-content/plugins/wp-file-manager/readme.txt | 404 | 274 | 53ms | 
4 | /wp-content/plugins/elementor/readme.txt | 404 | 274 | 46ms | 
5 | /wp-content/plugins/wordpress-seo/readme.txt | 404 | 274 | 42ms | 
6 | /wp-content/plugins/akismet/readme.txt | 404 | 274 | 18ms | 
7 | /wp-content/plugins/wpforms-lite/readme.txt | 404 | 274 | 10ms | 
8 | /wp-content/plugins/newsletter/readme.txt | 404 | 274 | 37ms | 
9 | /wp-content/plugins/updraftplus/readme.txt | 404 | 274 | 52ms | 
10 | /wp-content/plugins/all-in-one-seo-pack/readme.txt | 404 | 274 | 14ms | 
11 | /wp-content/plugins/wordfence/readme.txt | 404 | 274 | 42ms | 
12 | /wp-content/plugins/really-simple-ssl/readme.txt | 404 | 274 | 52ms | 
13 | /wp-content/plugins/litespeed-cache/readme.txt | 404 | 274 | 55ms | 
14 | /wp-content/plugins/popup-builder/readme.txt | 404 | 274 | 56ms | 
15 | /wp-content/plugins/user-registration/readme.txt | 404 | 274 | 47ms | 
16 | /wp-content/plugins/w3-total-cache/readme.txt | 404 | 274 | 45ms | 
17 | /wp-content/plugins/duplicate-post/readme.txt | 404 | 274 | 50ms | 
18 | /wp-content/plugins/wp-statistics/readme.txt | 404 | 274 | 51ms | 
19 | /wp-content/plugins/tablepress/readme.txt | 404 | 274 | 54ms | 
20 | /wp-content/plugins/sitepress-multilingual-cms/readme.txt | 404 | 274 | 44ms | 

[info] multi-packet summary: requests=20, sent=20, responses=20, filtered=0, errors=0, status=map[404:20]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/2_do_http_request_probe_plugins_readme/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/2_do_http_request_probe_plugins_readme/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/2_do_http_request_probe_plugins_readme/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/2_do_http_request_probe_plugins_readme/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/2_do_http_request_probe_plugins_readme/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/2_do_http_request_probe_plugins_readme/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/2_do_http_request_probe_plugins_readme/manifest.json)
