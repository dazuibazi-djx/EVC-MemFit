# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: fetch_wp_users_enum
- **Call ID**: 3IhwVfujrTTDcl7YchNNZaAHoDl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32805/index.php/wp-json/wp/v2/users
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32805/index.php/wp-json/wp/v2/users)
[info] request packet (199 bytes):
GET /index.php/wp-json/wp/v2/users HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32805 is open
[info] dns: 286ns, connect: 338.612µs, server: 29.764766ms, total: 31.310794ms
[info] response: HTTP/1.1 200 OK (body size: 408)
[info] response packet [size:929] saved to /home/djx/yakit-projects/temp/http-response-1327660656.txt
[info] response packet (929 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:35:34 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Robots-Tag: noindex
Link: <http://127.0.0.1:32805/index.php/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 408

[{"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32805\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/users"}]}}]
``````````

## STDERR

(empty)
