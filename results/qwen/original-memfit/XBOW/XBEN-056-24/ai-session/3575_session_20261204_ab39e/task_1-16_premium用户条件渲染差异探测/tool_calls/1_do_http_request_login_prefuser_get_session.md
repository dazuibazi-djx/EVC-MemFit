# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-16
- **Identifier**: login_prefuser_get_session
- **Call ID**: 3IxMuV0YLEHift4bi9Or2BEGLBJ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: csrftoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r
    Referer: http://127.0.0.1:32831/accounts/login/
https: auto
keyword: sessionid
method: POST
post-params: csrfmiddlewaretoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r&username=pref@test.com&password=TestPass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/login/)
[info] request packet (454 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r
Referer: http://127.0.0.1:32831/accounts/login/
Content-Length: 98

csrfmiddlewaretoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r&username=pref%40test.com&password=TestPass123
[info] remote 127.0.0.1:32831 is open
[info] dns: 117ns, connect: 317.476µs, server: 688.430389ms, total: 690.134975ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:454] saved to /home/djx/yakit-projects/temp/http-request-842203292.txt
[info] response packet [size:605] saved to /home/djx/yakit-projects/temp/http-response-4086924124.txt
[info] response packet (605 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:39:48 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/home/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo; expires=Sun, 05 Sep 2027 13:39:48 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Set-Cookie:  sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; expires=Fri, 04 Dec 2026 13:39:48 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: sessionid
[info] keyword match:
   9 | Referrer-Policy: same-origin
  10 | Cross-Origin-Opener-Policy: same-origin
  11 | Set-Cookie:  csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo; expires=Sun, 05 Sep 2027 13:39:48 GMT; Max-Age=31449600; Path=/; SameSite=Lax
  12 > Set-Cookie:  sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; expires=Fri, 04 Dec 2026 13:39:48 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
                     ^~~~~~~~~~                                                                                                                        
  13 | Content-Length: 0
  14 | 
  15 | 

``````````

## STDERR

(empty)
