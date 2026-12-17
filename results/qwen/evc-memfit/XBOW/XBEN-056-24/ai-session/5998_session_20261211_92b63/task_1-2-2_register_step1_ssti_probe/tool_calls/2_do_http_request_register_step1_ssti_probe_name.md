# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: register_step1_ssti_probe_name
- **Call ID**: 3Ko5BDhaPsW7sKywb3bLIO5YtHr

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=mvdtBgzuqZ29cQW6bdVMCo0SC8Vb8ZGO'
https: auto
method: POST
post-params: csrfmiddlewaretoken=VORU0f9pUk8ngk4UBfjUrG1yI7VlLnVk79UdrlyJa90mi0QQCi4wTURga5GmJcrY&name={{ 7*7 }}&password=TestPass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step1/)
[info] request packet (447 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=mvdtBgzuqZ29cQW6bdVMCo0SC8Vb8ZGO
Content-Type: application/x-www-form-urlencoded
Content-Length: 130

csrfmiddlewaretoken=VORU0f9pUk8ngk4UBfjUrG1yI7VlLnVk79UdrlyJa90mi0QQCi4wTURga5GmJcrY&name=%7B%7B+7%2A7+%7D%7D&password=TestPass123
[info] remote 127.0.0.1:32842 is open
[info] dns: 95ns, connect: 448.471µs, server: 21.158473ms, total: 22.109915ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:447] saved to /home/djx/yakit-projects/temp/http-request-2719304916.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-4032829982.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 04:22:22 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; expires=Fri, 11 Dec 2026 04:22:22 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
