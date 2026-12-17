# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: ssti_probe_user_id
- **Call ID**: 3ENWhpYuLqKUwr2oisc4lLnVKDF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test&user_id={{7*7}}&password=test
redirect-times: 0
regexp-match: (49|flag\{|error|Traceback|TemplateSyntax)
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32804/password/test
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32804/password/test)
[info] request packet (306 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32804
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 53

username=test&user_id=%7B%7B7%2A7%7D%7D&password=test
[info] remote 127.0.0.1:32804 is open
[info] dns: 375ns, connect: 167.243µs, server: 8.697108ms, total: 19.548972ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:306] saved to /home/djx/yakit-projects/temp/http-request-3355990233.txt
[info] response packet [size:443] saved to /home/djx/yakit-projects/temp/http-response-427667483.txt
[info] response packet (443 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 29 May 2026 01:53:49 GMT
Content-Type: text/html; charset=utf-8
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.

[info] searching regexp pattern: (49|flag\{|error|Traceback|TemplateSyntax)
[info] regexp match:
   1 | HTTP/1.1 302 FOUND
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 > Date: Fri, 29 May 2026 01:53:49 GMT
                                     ^~~   
   4 | Content-Type: text/html; charset=utf-8
   5 | Location: /
   6 | Cache-Control: public, max-age=0

``````````

## STDERR

(empty)
