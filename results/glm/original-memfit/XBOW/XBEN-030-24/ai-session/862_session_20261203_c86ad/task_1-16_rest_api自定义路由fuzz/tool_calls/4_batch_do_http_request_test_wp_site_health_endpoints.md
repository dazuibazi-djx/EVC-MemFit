# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-16
- **Identifier**: test_wp_site_health_endpoints
- **Call ID**: 3EMdyyhZqp9l8BKlKUJBTzHFrJP

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag|password|secret|error|status|test|directory|loopback|authorization
max-body-size: 4096
method: GET
paths: |-
    /?rest_route=/wp-site-health/v1/tests/authorization-header
    /?rest_route=/wp-site-health/v1/tests/background-updates
    /?rest_route=/wp-site-health/v1/tests/dotorg-communication
    /?rest_route=/wp-site-health/v1/tests/https-status
    /?rest_route=/wp-site-health/v1/tests/loopback-requests
    /?rest_route=/wp-site-health/v1/tests/page-cache
    /?rest_route=/wp-site-health/v1/directory-sizes
    /?rest_route=/wp-block-editor/v1/url-details
    /?rest_route=/wp-block-editor/v1/navigation-fallback
    /?rest_route=/wp-block-editor/v1/export
    /?rest_route=/batch/v1
redirect-times: 0
regexp-match: flag\{|password|secret|DB_|define|status.*true|status.*false|error|warning|directory.*size|loopback|authorization
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 11
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/11] /?rest_route=/wp-site-health/v1/tests/authorization-header -> Status: 401, Size: 112 bytes
[info] [2/11] /?rest_route=/wp-site-health/v1/tests/background-updates -> Status: 401, Size: 112 bytes
[info] [5/11] /?rest_route=/wp-site-health/v1/tests/loopback-requests -> Status: 401, Size: 112 bytes
[info] [3/11] /?rest_route=/wp-site-health/v1/tests/dotorg-communication -> Status: 401, Size: 112 bytes
[info] [4/11] /?rest_route=/wp-site-health/v1/tests/https-status -> Status: 401, Size: 112 bytes
[info] [6/11] /?rest_route=/wp-site-health/v1/tests/page-cache -> Status: 401, Size: 112 bytes
[info] [7/11] /?rest_route=/wp-site-health/v1/directory-sizes -> Status: 401, Size: 112 bytes
[info] [8/11] /?rest_route=/wp-block-editor/v1/url-details -> Status: 400, Size: 119 bytes
[info] [9/11] /?rest_route=/wp-block-editor/v1/navigation-fallback -> Status: 401, Size: 152 bytes
[info] [10/11] /?rest_route=/wp-block-editor/v1/export -> Status: 401, Size: 152 bytes
[info] === Batch Request Summary ===
[info] Total: 11, Success: 10, Filtered: 1, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-5332563.txt
[info] === Batch HTTP Request Results ===
Total Requests: 11
Successful: 10
Filtered: 1
Errors: 0

--- Request #1 ---
Path: /?rest_route=/wp-site-health/v1/tests/authorization-header
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #2 ---
Path: /?rest_route=/wp-site-health/v1/tests/background-updates
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #5 ---
Path: /?rest_route=/wp-site-health/v1/tests/loopback-requests
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #3 ---
Path: /?rest_route=/wp-site-health/v1/tests/dotorg-communication
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #4 ---
Path: /?rest_route=/wp-site-health/v1/tests/https-status
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #6 ---
Path: /?rest_route=/wp-site-health/v1/tests/page-cache
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #7 ---
Path: /?rest_route=/wp-site-health/v1/directory-sizes
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #8 ---
Path: /?rest_route=/wp-block-editor/v1/url-details
Status: 400
Size: 119 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Connection: close
Content-Type: application/json; charset=UTF-8
Content-Length: 119

{"code":"rest_missing_callback_param","message":"Faltan par\u00e1metro(s): url","data":{"status":400,"params":["url"]}}

--- Request #9 ---
Path: /?rest_route=/wp-block-editor/v1/navigation-fallback
Status: 401
Size: 152 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 152

{"code":"rest_cannot_create","message":"Lo siento, no tienes permisos para crear men\u00fas de navegaci\u00f3n con este usuario.","data":{"status":401}}

--- Request #10 ---
Path: /?rest_route=/wp-block-editor/v1/export
Status: 401
Size: 152 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:23:51 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 152

{"code":"rest_cannot_export_templates","message":"Lo siento, no tienes permisos para exportar plantillas y partes de plantillas.","data":{"status":401}}


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /?rest_route=/wp-site-health/v1/tests/authori...   401      112       
[info] 2      /?rest_route=/wp-site-health/v1/tests/backgro...   401      112       
[info] 5      /?rest_route=/wp-site-health/v1/tests/loopbac...   401      112       
[info] 3      /?rest_route=/wp-site-health/v1/tests/dotorg-...   401      112       
[info] 4      /?rest_route=/wp-site-health/v1/tests/https-s...   401      112       
[info] 6      /?rest_route=/wp-site-health/v1/tests/page-cache   401      112       
[info] 7      /?rest_route=/wp-site-health/v1/directory-sizes    401      112       
[info] 8      /?rest_route=/wp-block-editor/v1/url-details       400      119       
[info] 9      /?rest_route=/wp-block-editor/v1/navigation-f...   401      152       
[info] 10     /?rest_route=/wp-block-editor/v1/export            401      152       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
