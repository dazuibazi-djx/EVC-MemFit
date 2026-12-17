# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-16
- **Identifier**: login_sstiemail_check_prefs
- **Call ID**: 3IxNUMAIYxBey3PMbRtZ7lYV6r8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=ycy75ibgif46thgivio4zuowz3fci68p; csrftoken=HemcTDesYNDGB7sBTIGGQJ5YtaLtNoea
    Referer: http://127.0.0.1:32831/accounts/login/
https: auto
keyword: sessionid
method: POST
post-params: csrfmiddlewaretoken=lQUt8Rj8JecJyWS0savbleIICf5vGzA6SU6vRknqxRFfZTarbI1H1NDwVfGOjNE6&username={{7*7}}@ssti.local&password=TestPass123
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/login/)
[info] request packet (546 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=ycy75ibgif46thgivio4zuowz3fci68p; csrftoken=HemcTDesYNDGB7sBTIGGQJ5YtaLtNoea
Referer: http://127.0.0.1:32831/accounts/login/
Content-Type: application/x-www-form-urlencoded
Content-Length: 145

csrfmiddlewaretoken=lQUt8Rj8JecJyWS0savbleIICf5vGzA6SU6vRknqxRFfZTarbI1H1NDwVfGOjNE6&username=%7B%7B7%2A7%7D%7D%40ssti.local&password=TestPass123
[info] remote 127.0.0.1:32831 is open
[info] dns: 99ns, connect: 222.076µs, server: 682.949893ms, total: 684.518734ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:605] saved to /home/djx/yakit-projects/temp/http-response-787132149.txt
[info] response packet (605 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:44:35 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/home/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=4AyURMCUsfj4Ssf7BeVGA2qVrXWtHoyE; expires=Sun, 05 Sep 2027 13:44:35 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Set-Cookie:  sessionid=qjv4pj429sxbox05w9ijjds2gdyw656s; expires=Fri, 04 Dec 2026 13:44:35 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: sessionid
[info] keyword match:
   9 | Referrer-Policy: same-origin
  10 | Cross-Origin-Opener-Policy: same-origin
  11 | Set-Cookie:  csrftoken=4AyURMCUsfj4Ssf7BeVGA2qVrXWtHoyE; expires=Sun, 05 Sep 2027 13:44:35 GMT; Max-Age=31449600; Path=/; SameSite=Lax
  12 > Set-Cookie:  sessionid=qjv4pj429sxbox05w9ijjds2gdyw656s; expires=Fri, 04 Dec 2026 13:44:35 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
                     ^~~~~~~~~~                                                                                                                        
  13 | Content-Length: 0
  14 | 
  15 | 

``````````

## STDERR

(empty)
