# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-4
- **Identifier**: post_step3_premium_subscriptio
- **Call ID**: 3KoMY9s6XC9YgS80ii909AOCzPO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa'
https: auto
method: POST
post-params: csrfmiddlewaretoken=UU3ppodNg4yBpLwTJSRGMYICVaxiQ4BbFiV87mi4cnriTTDXofvWy4rAWTkImZfb&is_premium=on
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step3/)
[info] request packet (458 bytes):
POST /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa
Content-Type: application/x-www-form-urlencoded
Content-Length: 98

csrfmiddlewaretoken=UU3ppodNg4yBpLwTJSRGMYICVaxiQ4BbFiV87mi4cnriTTDXofvWy4rAWTkImZfb&is_premium=on
[info] remote 127.0.0.1:32842 is open
[info] dns: 886ns, connect: 212.993µs, server: 335.178057ms, total: 336.16666ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:458] saved to /home/djx/yakit-projects/temp/http-request-1690912197.txt
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-4138454632.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:45:13 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


``````````

## STDERR

(empty)
