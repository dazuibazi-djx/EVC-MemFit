# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-8
- **Identifier**: post_step2_email_noprem
- **Call ID**: 3KoQLrPlPVAOJsUrfXC00j5iO9f

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=o0lrgt6r07gys8figddxv0ksdfxx60n1; csrftoken=q55IXX7uJIUKJBcbRKFmL74tl5slq78S'
https: auto
method: POST
post-params: csrfmiddlewaretoken=mK0Ho4loRYGmVBBPeQpP3P0SinjDn3RDCFVfbRiIqwqWu2DQVqU1EMUbtiBOD0Pl&email=noprem7x7b@test.com
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step2/)
[info] request packet (473 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=o0lrgt6r07gys8figddxv0ksdfxx60n1; csrftoken=q55IXX7uJIUKJBcbRKFmL74tl5slq78S
Content-Type: application/x-www-form-urlencoded
Content-Length: 112

csrfmiddlewaretoken=mK0Ho4loRYGmVBBPeQpP3P0SinjDn3RDCFVfbRiIqwqWu2DQVqU1EMUbtiBOD0Pl&email=noprem7x7b%40test.com
[info] remote 127.0.0.1:32842 is open
[info] dns: 98ns, connect: 223.304µs, server: 16.051771ms, total: 16.666832ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3352842104.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:16:27 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=o0lrgt6r07gys8figddxv0ksdfxx60n1; expires=Fri, 11 Dec 2026 07:16:27 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
