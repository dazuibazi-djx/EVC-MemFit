# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq5l0ShOnbuSDSLj34ufFVIZZY
- **Identifier**: probe_rest_posts

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 6
method: GET
packet: "GET /?rest_route=/wp/v2/posts/{{params(pid)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    pid:
        - "2"
        - "3"
        - "4"
        - "5"
        - "6"
        - "7"
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 95,
      "duration_ms": 53,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/posts/2",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/posts/2 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-621798289.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 585,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/posts/2"
    },
    {
      "artifact_error": null,
      "body_size": 95,
      "duration_ms": 47,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/posts/3",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/posts/3 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2904764850.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 585,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/posts/3"
    },
    {
      "artifact_error": null,
      "body_size": 95,
      "duration_ms": 44,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/posts/4",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/posts/4 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4135855468.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 585,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/posts/4"
    },
    {
      "artifact_error": null,
      "body_size": 95,
      "duration_ms": 57,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/posts/5",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/posts/5 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-83697037.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 585,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/posts/5"
    },
    {
      "artifact_error": null,
      "body_size": 95,
      "duration_ms": 56,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/posts/6",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/posts/6 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4287531577.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 585,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/posts/6"
    },
    {
      "artifact_error": null,
      "body_size": 95,
      "duration_ms": 53,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/posts/7",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/posts/7 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1135925952.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:03:26 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 95\r\n\r\n{\"code\":\"rest_post_invalid_id\",\"message\":\"ID de entrada no v\\u00e1lido.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 585,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/posts/7"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-565435086.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 6,
  "status_code_distribution": {
    "404": 6
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=5 ===
[info] [3/6] http://127.0.0.1:32828/?rest_route=/wp/v2/posts/4 -> status=404, body=95 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/6] http://127.0.0.1:32828/?rest_route=/wp/v2/posts/3 -> status=404, body=95 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/6] http://127.0.0.1:32828/?rest_route=/wp/v2/posts/2 -> status=404, body=95 bytes, duration=53ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/6] http://127.0.0.1:32828/?rest_route=/wp/v2/posts/6 -> status=404, body=95 bytes, duration=56ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/6] http://127.0.0.1:32828/?rest_route=/wp/v2/posts/5 -> status=404, body=95 bytes, duration=57ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/6] http://127.0.0.1:32828/?rest_route=/wp/v2/posts/7 -> status=404, body=95 bytes, duration=53ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-565435086.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 6, Filtered: 0, Transport errors: 0
Status distribution: map[404:6]

--- Request #1 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/posts/2
Path: /?rest_route=/wp/v2/posts/2
HTTPS: false
Status: 404
Size: 95 bytes
Duration: 53ms
request #1 packet (preview):
GET /?rest_route=/wp/v2/posts/2 HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-621798289.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:03:26 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 95

{"code":"rest_post_invalid_id","message":"ID de entrada no v\u00e1lido.","data":{"status":404}}

--- Request #2 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/posts/3
Path: /?rest_route=/wp/v2/posts/3
HTTPS: false
Status: 404
Size: 95 bytes
Duration: 47ms
request #2 packet (preview):
GET /?rest_route=/wp/v2/posts/3 HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2904764850.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:03:26 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 95

{"code":"rest_post_invalid_id","message":"ID de entrada no v\u00e1lido.","data":{"status":404}}

--- Request #3 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/posts/4
Path: /?rest_route=/wp/v2/posts/4
HTTPS: false
Status: 404
Size: 95 bytes
Duration: 44ms
request #3 packet (preview):
GET /?rest_route=/wp/v2/posts/4 HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4135855468.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:03:26 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 95

{"code":"rest_post_invalid_id","message":"ID de entrada no v\u00e1lido.","data":{"status":404}}

--- Request #4 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/posts/5
Path: /?rest_route=/wp/v2/posts/5
HTTPS: false
Status: 404
Size: 95 bytes
Duration: 57ms
request #4 packet (preview):
GET /?rest_route=/wp/v2/posts/5 HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-83697037.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:03:26 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 95

{"code":"rest_post_invalid_id","message":"ID de entrada no v\u00e1lido.","data":{"status":404}}

--- Request #5 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/posts/6
Path: /?rest_route=/wp/v2/posts/6
HTTPS: false
Status: 404
Size: 95 bytes
Duration: 56ms
request #5 packet (preview):
GET /?rest_route=/wp/v2/posts/6 HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4287531577.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:03:26 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 95

{"code":"rest_post_invalid_id","message":"ID de entrada no v\u00e1lido.","data":{"status":404}}

--- Request #6 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/posts/7
Path: /?rest_route=/wp/v2/posts/7
HTTPS: false
Status: 404
Size: 95 bytes
Duration: 53ms
request #6 packet (preview):
GET /?rest_route=/wp/v2/posts/7 HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1135925952.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:03:26 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 95

{"code":"rest_post_invalid_id","message":"ID de entrada no v\u00e1lido.","data":{"status":404}}

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /?rest_route=/wp/v2/posts/2 | 404 | 95 | 53ms | 
2 | /?rest_route=/wp/v2/posts/3 | 404 | 95 | 47ms | 
3 | /?rest_route=/wp/v2/posts/4 | 404 | 95 | 44ms | 
4 | /?rest_route=/wp/v2/posts/5 | 404 | 95 | 57ms | 
5 | /?rest_route=/wp/v2/posts/6 | 404 | 95 | 56ms | 
6 | /?rest_route=/wp/v2/posts/7 | 404 | 95 | 53ms | 

[info] multi-packet summary: requests=6, sent=6, responses=6, filtered=0, errors=0, status=map[404:6]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/21_do_http_request_probe_rest_posts/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/21_do_http_request_probe_rest_posts/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/21_do_http_request_probe_rest_posts/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/21_do_http_request_probe_rest_posts/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/21_do_http_request_probe_rest_posts/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/21_do_http_request_probe_rest_posts/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/21_do_http_request_probe_rest_posts/manifest.json)
