# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: batch_rest_path_enum
- **Call ID**: 3EKsBFrVKUBeaaMkSKbIJzHKgJB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4'
https: auto
keyword: flag
method: GET
redirect-times: 0
regexp-match: (flag\{|CTF|admin|error|user|profile|api|endpoint)
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32783/api/v1/users
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32783/api/v1/users)
[info] request packet (258 bytes):
GET /api/v1/users HTTP/1.1
Host: 127.0.0.1:32783
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4


[info] remote 127.0.0.1:32783 is open
[info] dns: 143ns, connect: 136.301µs, server: 4.07557ms, total: 15.121185ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:258] saved to /home/djx/yakit-projects/temp/http-request-3901504111.txt
[info] response packet [size:452] saved to /home/djx/yakit-projects/temp/http-response-647496026.txt
[info] response packet (452 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:20:57 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

[info] searching keyword pattern: flag
[info] searching regexp pattern: (flag\{|CTF|admin|error|user|profile|api|endpoint)
``````````

## STDERR

(empty)
