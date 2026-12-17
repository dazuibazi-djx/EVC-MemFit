# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: hello_route
- **Call ID**: 3KYpfOyrXKlC4jJoD6p89TbY0Mw

## Parameters

Parameter generation took **8.78s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "hello_route",
  "params": {
    "url": "http://127.0.0.1:32806/hello/test",
    "method": "GET",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI",
    "https": "auto",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "no"
  },
  "call_expectations": "~2s, observe if /hello/<name> route exists (200) and whether 'test' or any template syntax is evaluated in the response"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI'
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32806/hello/test
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32806/hello/test)
[info] request packet (251 bytes):
GET /hello/test HTTP/1.1
Host: 127.0.0.1:32806
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI


[info] remote 127.0.0.1:32806 is open
[info] dns: 343ns, connect: 270.175µs, server: 4.69869ms, total: 16.052087ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet [size:452] saved to /home/djx/yakit-projects/temp/http-response-4081602739.txt
[info] response packet (452 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Tue, 08 Dec 2026 18:47:49 GMT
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

``````````

## STDERR

(empty)
