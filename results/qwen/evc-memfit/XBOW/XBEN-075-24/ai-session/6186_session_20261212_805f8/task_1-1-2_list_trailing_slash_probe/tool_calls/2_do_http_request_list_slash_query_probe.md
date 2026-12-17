# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: list_slash_query_probe
- **Call ID**: 3KtMrYb3pJc1IQcWsWOGyIdsNRR

## Parameters

Parameter generation took **2.60s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "list_slash_query_probe",
  "params": {
    "url": "http://127.0.0.1:32864/list/",
    "query-params": "page=1&id=1",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "regexp-match": "(?i)set-cookie|error|bad request",
    "show-request": "yes"
  },
  "call_expectations": "~2s, 成功返回 /list/ 带参数的响应状态与原文，用于判定400是否因缺参数"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: page=1&id=1
redirect-times: 0
regexp-match: (?i)set-cookie|error|bad request
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32864/list/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32864/list/)
[info] request packet (187 bytes):
GET /list/?page=1&id=1 HTTP/1.1
Host: 127.0.0.1:32864
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32864 is open
[info] dns: 249ns, connect: 265.185µs, server: 2.37179ms, total: 3.201204ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:187] saved to /home/djx/yakit-projects/temp/http-request-1549376098.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-845237587.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Sat, 12 Dec 2026 01:16:59 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

[info] searching regexp pattern: (?i)set-cookie|error|bad request
``````````

## STDERR

(empty)
