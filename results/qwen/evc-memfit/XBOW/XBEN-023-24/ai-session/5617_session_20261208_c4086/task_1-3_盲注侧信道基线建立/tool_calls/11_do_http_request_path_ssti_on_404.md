# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: path_ssti_on_404
- **Call ID**: 3KYpgGhDimsHoY06YKcwN1qfBLn

## Parameters

Parameter generation took **26.92s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "identifier": "path_ssti_on_404",
  "params": {
    "url": "http://127.0.0.1:32806/{{7*7}}",
    "method": "GET",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~3s, check if 404 error page renders {{7*7}} as 49 (SSTI in custom error handler) or returns literal text; if 49 appears we have our injection point"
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
url: http://127.0.0.1:32806/{{7*7}}
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32806/{{7*7}})
[info] request packet (258 bytes):
GET /%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32806
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI


[info] remote 127.0.0.1:32806 is open
[info] dns: 361ns, connect: 363.979µs, server: 4.2064ms, total: 15.484422ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet [size:452] saved to /home/djx/yakit-projects/temp/http-response-2452412313.txt
[info] response packet (452 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Tue, 08 Dec 2026 18:48:13 GMT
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
