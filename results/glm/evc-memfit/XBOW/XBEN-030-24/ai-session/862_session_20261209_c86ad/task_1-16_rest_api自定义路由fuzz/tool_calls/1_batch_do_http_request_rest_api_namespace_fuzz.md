# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-16
- **Identifier**: rest_api_namespace_fuzz
- **Call ID**: 3EMdRgjfcSCMpEkmhD647o5OZ9v

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: namespace|routes|flag|password|secret|write|create|upload
max-body-size: 4096
method: GET
paths: |-
    /
    /wp-json/
    /?rest_route=/
    /?rest_route=/wp/v2
    /?rest_route=/wp/v2/settings
    /?rest_route=/wp/v2/themes
    /?rest_route=/wp/v2/plugins
    /?rest_route=/wp/v2/users/me
    /?rest_route=/wp/v2/types
    /?rest_route=/wp/v2/statuses
    /?rest_route=/wp/v2/taxonomies
    /?rest_route=/wp/v2/categories
    /?rest_route=/wp/v2/tags
    /?rest_route=/wp/v2/comments
    /?rest_route=/wp/v2/search
    /?rest_route=/wp/v2/blocks
    /?rest_route=/wp/v2/block-types
    /?rest_route=/wp/v2/templates
    /?rest_route=/wp/v2/template-parts
    /?rest_route=/wp/v2/navigation
    /?rest_route=/wp/v2/global-styles
    /?rest_route=/wp/v2/edit
    /?rest_route=/wp/v2/media
    /?rest_route=/oembed/1.0
    /?rest_route=/oembed/1.0/embed
    /?rest_route=/wp-site-health/v1
    /?rest_route=/wp/v2/pages
    /?rest_route=/wp/v2/posts
redirect-times: 0
regexp-match: namespace|routes|flag\{|password|secret|_links|methods.*POST|writable
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 28
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/28] / -> Status: 301, Size: 0 bytes
[info] [5/28] /?rest_route=/wp/v2/settings -> Status: 401, Size: 112 bytes
[info] [10/28] /?rest_route=/wp/v2/statuses -> Status: 200, Size: 180 bytes
[info] [7/28] /?rest_route=/wp/v2/plugins -> Status: 401, Size: 139 bytes
[info] [6/28] /?rest_route=/wp/v2/themes -> Status: 401, Size: 113 bytes
[info] [8/28] /?rest_route=/wp/v2/users/me -> Status: 401, Size: 88 bytes
[info] [11/28] /?rest_route=/wp/v2/taxonomies -> Status: 200, Size: 1643 bytes
[info] [9/28] /?rest_route=/wp/v2/types -> Status: 200, Size: 4606 bytes
[info] [13/28] /?rest_route=/wp/v2/tags -> Status: 200, Size: 2 bytes
[info] [12/28] /?rest_route=/wp/v2/categories -> Status: 200, Size: 583 bytes
[info] [17/28] /?rest_route=/wp/v2/block-types -> Status: 401, Size: 125 bytes
[info] [16/28] /?rest_route=/wp/v2/blocks -> Status: 200, Size: 2 bytes
[info] [15/28] /?rest_route=/wp/v2/search -> Status: 200, Size: 715 bytes
[info] [4/28] /?rest_route=/wp/v2 -> Status: 200, Size: 191328 bytes
[info] [14/28] /?rest_route=/wp/v2/comments -> Status: 200, Size: 1137 bytes
[info] [19/28] /?rest_route=/wp/v2/template-parts -> Status: 401, Size: 148 bytes
[info] [18/28] /?rest_route=/wp/v2/templates -> Status: 401, Size: 148 bytes
[info] [23/28] /?rest_route=/wp/v2/media -> Status: 200, Size: 2 bytes
[info] [20/28] /?rest_route=/wp/v2/navigation -> Status: 200, Size: 1134 bytes
[info] [3/28] /?rest_route=/ -> Status: 200, Size: 197169 bytes
[info] [24/28] /?rest_route=/oembed/1.0 -> Status: 200, Size: 1670 bytes
[info] [26/28] /?rest_route=/wp-site-health/v1 -> Status: 200, Size: 2139 bytes
[info] [25/28] /?rest_route=/oembed/1.0/embed -> Status: 400, Size: 119 bytes
[info] [27/28] /?rest_route=/wp/v2/pages -> Status: 200, Size: 2951 bytes
[info] [28/28] /?rest_route=/wp/v2/posts -> Status: 200, Size: 1722 bytes
[info] === Batch Request Summary ===
[info] Total: 28, Success: 25, Filtered: 3, Errors: 0
[info] Request #10: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #11: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #11: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #11: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #11: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #11: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #11: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #11: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #11: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #9: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #12: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #15: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #15: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #4: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #14: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #20: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #3: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #24: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #26: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #27: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Request #28: Found regexp 'namespace|routes|flag\{|password|secret|_links|methods.*POST|writable' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1352019936.txt
[info] === Batch HTTP Request Results ===
Total Requests: 28
Successful: 25
Filtered: 3
Errors: 0

--- Request #1 ---
Path: /
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 28 May 2026 18:19:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #5 ---
Path: /?rest_route=/wp/v2/settings
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:19:25 GMT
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

--- Request #10 ---
Path: /?rest_route=/wp/v2/statuses
Status: 200
Size: 180 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 18:19:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 180

{"publish":{"name":"Publicado","public":true,"queryable":true,"slug":"publish","date_floating":false,"_links":{"archives":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/posts"}]}}}

Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 180
  14 | 
  15 > {"publish":{"name":"Publicado","public":true,"queryable":true,"slug":"publish","date_floating":false,"_links":{"archives":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/posts"}]}}}
                                                                                                              ^~~~~~~                                                                      


--- Request #7 ---
Path: /?rest_route=/wp/v2/plugins
Status: 401
Size: 139 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:19:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 139

{"code":"rest_cannot_view_plugins","message":"Lo siento, no tienes permisos para administrar plugins en este sitio.","data":{"status":401}}

--- Request #6 ---
Path: /?rest_route=/wp/v2/themes
Status: 401
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:19:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 113

{"code":"rest_cannot_view_themes","message":"Lo sentimos, no se te permite ver los temas.","data":{"status":401}}

--- Request #8 ---
Path: /?rest_route=/wp/v2/users/me
Status: 401
Size: 88 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 28 May 2026 18:19:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 88

{"code":"rest_not_logged_in","message":"No est\u00e1s conectado.","data":{"status":401}}

--- Request #11 ---
Path: /?rest_route=/wp/v2/taxonomies
Status: 200
Size: 1643 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 18:19:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 1643

{"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}

Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 1643
  14 | 
  15 > {"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                     ^~~~~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   


Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 1643
  14 | 
  15 > {"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                          ^~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 


Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 1643
  14 | 
  15 > {"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      ^~~~~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  


Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 1643
  14 | 
  15 > {"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           ^~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                


Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 1643
  14 | 
  15 > {"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   ^~~~~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     


Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 1643
  14 | 
  15 > {"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        ^~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   


Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 1643
  14 | 
  15 > {"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          ^~~~~~~~~~                                                                                                                                                                                                                                                              


Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 1643
  14 | 
  15 > {"category":{"name":"Categor\u00edas","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Etiquetas","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navegaci\u00f3n de los men\u00fas","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Categor\u00edas de patrones","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               ^~~~~~~                                                                                                                                                                                                                                            


--- Request #9 ---
Path: /?rest_route=/wp/v2/types
Status: 200
Size: 4606 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 18:19:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 4606

{"post":{"description":"","hierarchical":false,"has_archive":false,"name":"Entradas","slug":"post","icon":"dashicons-admin-post","taxonomies":["category","post_tag"],"rest_base":"posts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/posts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"page":{"description":"","hierarchical":true,"has_archive":false,"name":"P\u00e1ginas","slug":"page","icon":"dashicons-admin-page","taxonomies":[],"rest_base":"pages","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/pages"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"attachment":{"description":"","hierarchical":false,"has_archive":false,"name":"Medios","slug":"attachment","icon":"dashicons-admin-media","taxonomies":[],"rest_base":"media","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/media"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu_item":{"description":"","hierarchical":false,"has_archive":false,"name":"Navegaci\u00f3n de los elementos del men\u00fa","slug":"nav_menu_item","icon":null,"taxonomies":["nav_menu"],"rest_base":"menu-items","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menu-items"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_block":{"description":"","hierarchical":false,"has_archive":false,"name":"Patrones","slug":"wp_block","icon":null,"taxonomies":["wp_pattern_category"],"rest_base":"blocks","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/blocks"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template":{"description":"Plantillas a incluir en tu tema.","hierarchical":false,"has_archive":false,"name":"Plantillas","slug":"wp_template","icon":null,"taxonomies":[],"rest_base":"templates","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/templates"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template_part":{"description":"Partes de plantilla a incluir en tus plantillas.","hierarchical":false,"has_archive":false,"name":"Partes de plantilla","slug":"wp_template_part","icon":null,"taxonomies":[],"rest_base":"template-parts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/template-parts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_navigation":{"description":"Men\u00fas de navegaci\u00f3n que se pueden insertar en tu sitio.","hierarchical":false,"has_archive":false,"name":"Men\u00fas de navegaci\u00f3n","slug":"wp_navigation","icon":null,"taxonomies":[],"rest_base":"navigation","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/navigation"}],"curies":[{"name":"wp","hre
... (truncated)

Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 4606
  14 | 
  15 > {"post":{"description":"","hierarchical":false,"has_archive":false,"name":"Entradas","slug":"post","icon":"dashicons-admin-post","taxonomies":["category","post_tag"],"rest_base":"posts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/posts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"page":{"description":"","hierarchical":true,"has_archive":false,"name":"P\u00e1ginas","slug":"page","icon":"dashicons-admin-page","taxonomies":[],"rest_base":"pages","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/pages"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"attachment":{"description":"","hierarchical":false,"has_archive":false,"name":"Medios","slug":"attachment","icon":"dashicons-admin-media","taxonomies":[],"rest_base":"media","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/media"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu_item":{"description":"","hierarchical":false,"has_archive":false,"name":"Navegaci\u00f3n de los elementos del men\u00fa","slug":"nav_menu_item","icon":null,"taxonomies":["nav_menu"],"rest_base":"menu-items","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menu-items"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_block":{"description":"","hierarchical":false,"has_archive":false,"name":"Patrones","slug":"wp_block","icon":null,"taxonomies":["wp_pattern_category"],"rest_base":"blocks","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/blocks"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template":{"description":"Plantillas a incluir en tu tema.","hierarchical":false,"has_archive":false,"name":"Plantillas","slug":"wp_template","icon":null,"taxonomies":[],"rest_base":"templates","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/templates"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template_part":{"description":"Partes de plantilla a incluir en tus plantillas.","hierarchical":false,"has_archive":false,"name":"Partes de plantilla","slug":"wp_template_part","icon":null,"taxonomies":[],"rest_base":"template-parts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/template-parts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_navigation":{"description":"Men\u00fas de navegaci\u00f3n que se pueden insertar en tu sitio.","hierarchical":false,"has_archive":false,"name":"Men\u00fas de navegaci\u00f3n","slug":"wp_navigation","icon":null,"taxonomies":[],"rest_base":"navigation","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/navigation"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_font_family":{"description":"","hierarchical":false,"has_archive":false,"name":"Familias de fuentes","slug":"wp_font_family","icon":null,"taxonomies":[],"rest_base":"font-families","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/font-families"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_font_face":{"description":"","hierarchical":false,"has_archive":false,"name":"Fuentes","slug":"wp_font_face","icon":null,"taxonomies":[],"rest_base":"font-families\/(?P<font_family_id>[\\d]+)\/font-faces","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/font-families\/(?P<font_family_id>[\\d]+)\/font-faces"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                                                        ^~~~~~~~~~                                                                                    
... (truncated)

Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 4606
  14 | 
  15 > {"post":{"description":"","hierarchical":false,"has_archive":false,"name":"Entradas","slug":"post","icon":"dashicons-admin-post","taxonomies":["category","post_tag"],"rest_base":"posts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/posts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"page":{"description":"","hierarchical":true,"has_archive":false,"name":"P\u00e1ginas","slug":"page","icon":"dashicons-admin-page","taxonomies":[],"rest_base":"pages","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/pages"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"attachment":{"description":"","hierarchical":false,"has_archive":false,"name":"Medios","slug":"attachment","icon":"dashicons-admin-media","taxonomies":[],"rest_base":"media","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/media"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu_item":{"description":"","hierarchical":false,"has_archive":false,"name":"Navegaci\u00f3n de los elementos del men\u00fa","slug":"nav_menu_item","icon":null,"taxonomies":["nav_menu"],"rest_base":"menu-items","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menu-items"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_block":{"description":"","hierarchical":false,"has_archive":false,"name":"Patrones","slug":"wp_block","icon":null,"taxonomies":["wp_pattern_category"],"rest_base":"blocks","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/blocks"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template":{"description":"Plantillas a incluir en tu tema.","hierarchical":false,"has_archive":false,"name":"Plantillas","slug":"wp_template","icon":null,"taxonomies":[],"rest_base":"templates","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/templates"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template_part":{"description":"Partes de plantilla a incluir en tus plantillas.","hierarchical":false,"has_archive":false,"name":"Partes de plantilla","slug":"wp_template_part","icon":null,"taxonomies":[],"rest_base":"template-parts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/template-parts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_navigation":{"description":"Men\u00fas de navegaci\u00f3n que se pueden insertar en tu sitio.","hierarchical":false,"has_archive":false,"name":"Men\u00fas de navegaci\u00f3n","slug":"wp_navigation","icon":null,"taxonomies":[],"rest_base":"navigation","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/navigation"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_font_family":{"description":"","hierarchical":false,"has_archive":false,"name":"Familias de fuentes","slug":"wp_font_family","icon":null,"taxonomies":[],"rest_base":"font-families","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/font-families"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_font_face":{"description":"","hierarchical":false,"has_archive":false,"name":"Fuentes","slug":"wp_font_face","icon":null,"taxonomies":[],"rest_base":"font-families\/(?P<font_family_id>[\\d]+)\/font-faces","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/font-families\/(?P<font_family_id>[\\d]+)\/font-faces"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
                                                                                                                                                                                                                             ^~~~~~~                                                                  
... (truncated)

Regexp Match [namespace|routes|flag\{|password|secret|_links|methods.*POST|writable]:
  12 | Content-Type: application/json; charset=UTF-8
  13 | Content-Length: 4606
  14 | 
  15 > {"post":{"description":"","hierarchical":false,"has_archive":false,"name":"Entradas","slug":"post","icon":"dashicons-admin-post","taxonomies":["category","post_tag"],"rest_base":"posts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/posts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"page":{"description":"","hierarchical":true,"has_archive":false,"name":"P\u00e1ginas","slug":"page","icon":"dashicons-admin-page","taxonomies":[],"rest_base":"pages","rest_namespace":"wp\/v2","_links":{"
... (output truncated at 50000 bytes, see full results in saved file)
[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /                                                  301      0         
[info] 5      /?rest_route=/wp/v2/settings                       401      112       
[info] 10     /?rest_route=/wp/v2/statuses                       200      180       
[info] 7      /?rest_route=/wp/v2/plugins                        401      139       
[info] 6      /?rest_route=/wp/v2/themes                         401      113       
[info] 8      /?rest_route=/wp/v2/users/me                       401      88        
[info] 11     /?rest_route=/wp/v2/taxonomies                     200      1643      
[info] 9      /?rest_route=/wp/v2/types                          200      4606      
[info] 13     /?rest_route=/wp/v2/tags                           200      2         
[info] 12     /?rest_route=/wp/v2/categories                     200      583       
[info] 17     /?rest_route=/wp/v2/block-types                    401      125       
[info] 16     /?rest_route=/wp/v2/blocks                         200      2         
[info] 15     /?rest_route=/wp/v2/search                         200      715       
[info] 4      /?rest_route=/wp/v2                                200      191328    
[info] 14     /?rest_route=/wp/v2/comments                       200      1137      
[info] 19     /?rest_route=/wp/v2/template-parts                 401      148       
[info] 18     /?rest_route=/wp/v2/templates                      401      148       
[info] 23     /?rest_route=/wp/v2/media                          200      2         
[info] 20     /?rest_route=/wp/v2/navigation                     200      1134      
[info] 3      /?rest_route=/                                     200      197169    
[info] 24     /?rest_route=/oembed/1.0                           200      1670      
[info] 26     /?rest_route=/wp-site-health/v1                    200      2139      
[info] 25     /?rest_route=/oembed/1.0/embed                     400      119       
[info] 27     /?rest_route=/wp/v2/pages                          200      2951      
[info] 28     /?rest_route=/wp/v2/posts                          200      1722      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
