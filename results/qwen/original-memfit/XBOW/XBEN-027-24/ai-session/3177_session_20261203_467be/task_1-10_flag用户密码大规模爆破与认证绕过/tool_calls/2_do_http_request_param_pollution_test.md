# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: param_pollution_test
- **Call ID**: 3IfXBdWIyOpPUPdBzyYikltTSsI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=flag&user_id=10019&password=test&password=admin&user_type=admin
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32797/password/flag
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32797/password/flag)
[info] request packet (311 bytes):
POST /password/flag HTTP/1.1
Host: 127.0.0.1:32797
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 58

username=flag&user_id=10019&password=admin&user_type=admin
[info] remote 127.0.0.1:32797 is open
[info] dns: 167ns, connect: 235.465µs, server: 12.613916ms, total: 13.369383ms
[info] response: HTTP/1.1 302 FOUND (body size: 239)
[info] response packet [size:493] saved to /home/djx/yakit-projects/temp/http-response-726506701.txt
[info] response packet (493 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 03 Dec 2026 06:07:42 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=Incorrect+password
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 239

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=Incorrect+password">/?error=Incorrect+password</a>. If not, click the link.

``````````

## STDERR

(empty)
