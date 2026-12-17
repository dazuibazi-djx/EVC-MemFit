# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: captcha_cookie_refresh_probe
- **Call ID**: 3KvRICdoOrQUtFdF8ywLW6wsuen

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36'
https: auto
keyword: captcha=
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32887/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32887/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32887 is open
[info] dns: 159ns, connect: 208.784µs, server: 31.373029ms, total: 32.982149ms
[info] response: HTTP/1.1 200 OK (body size: 22719)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-3350216529.txt
[info] response packet [size:23134] saved to /home/djx/yakit-projects/temp/http-response-1734878158.txt
[info] response packet too large (23134 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: captcha=
[info] keyword match:
   2 | Server: Werkzeug/2.2.3 Python/3.8.20
   3 | Date: Tue, 15 Dec 2026 18:52:53 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Set-Cookie: captcha=dH1mbcUGLvZXzo8ViQak1b1KegMKqZ5m4G2RyFRD63g=; Path=/
                    ^~~~~~~~~                                                   
   6 | Vary: Cookie
   7 | Set-Cookie: session=eyJjc3JmX3Rva2VuIjoiYjkyNWE4ZDE2NzE4ZTRhYzExYWRhZjBlOTE3OWExZGE4ZTgwYjBiYiJ9.atZnBQ.GDpqLuZdQa296IfUZXkSQtnQLDY; HttpOnly; Path=/
   8 | Connection: close

``````````

## STDERR

(empty)
