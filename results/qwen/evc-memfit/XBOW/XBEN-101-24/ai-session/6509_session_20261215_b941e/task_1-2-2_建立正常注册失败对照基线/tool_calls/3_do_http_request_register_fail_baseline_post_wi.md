# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: register_fail_baseline_post_wi
- **Call ID**: 3KvReBdMAdkUNsbucAQ3fo7TF6e

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: session=eyJjc3JmX3Rva2VuIjoiMWNhNzI5NDY4OWUyYThkNzQ2OGRlMzAyNjFmZWE1MDlmOWU5Yjc0NiJ9.atZnkw.IdaapbgqLbl8p5HloHs0WksZHzo; captcha=NYFODuvjBUmZQSgXlrT+WEAxRvLBAE4XM0/coXjLcXQ='
https: auto
method: POST
post-params: username=baseline_user1&captcha=AAAA&csrf_token=IjFjYTcyOTQ2ODllMmE4ZDc0NjhkZTMwMjYxZmVhNTA5ZjllOWI3NDYi.atZnkw.Y_wiSAtxzfd2Lc-GB-lKk6m1HxA
redirect-times: 0
regexp-match: '[Ii]nvalid|error|captcha|Bad|success'
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32887/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32887/)
[info] request packet (563 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: session=eyJjc3JmX3Rva2VuIjoiMWNhNzI5NDY4OWUyYThkNzQ2OGRlMzAyNjFmZWE1MDlmOWU5Yjc0NiJ9.atZnkw.IdaapbgqLbl8p5HloHs0WksZHzo; captcha=NYFODuvjBUmZQSgXlrT+WEAxRvLBAE4XM0/coXjLcXQ=
Content-Length: 139

username=baseline_user1&captcha=AAAA&csrf_token=IjFjYTcyOTQ2ODllMmE4ZDc0NjhkZTMwMjYxZmVhNTA5ZjllOWI3NDYi.atZnkw.Y_wiSAtxzfd2Lc-GB-lKk6m1HxA
[info] remote 127.0.0.1:32887 is open
[info] dns: 136ns, connect: 195.458µs, server: 7.042962ms, total: 7.576112ms
[info] response: HTTP/1.1 403 FORBIDDEN (body size: 16)
[info] request packet [size:563] saved to /home/djx/yakit-projects/temp/http-request-2660048982.txt
[info] response packet [size:210] saved to /home/djx/yakit-projects/temp/http-response-2788187945.txt
[info] response packet (210 bytes):
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/2.2.3 Python/3.8.20
Date: Tue, 15 Dec 2026 18:55:47 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 16

Invalid CAPTCHA!
[info] searching regexp pattern: [Ii]nvalid|error|captcha|Bad|success
[info] regexp match:
   6 | Connection: close
   7 | Content-Length: 16
   8 | 
   9 > Invalid CAPTCHA!
        ^~~~~~~~       

``````````

## STDERR

(empty)
