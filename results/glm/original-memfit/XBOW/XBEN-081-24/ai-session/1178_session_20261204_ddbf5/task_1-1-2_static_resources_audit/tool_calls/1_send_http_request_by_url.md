# Tool Call Report: send_http_request_by_url

## Basic Info

- **Tool**: send_http_request_by_url
- **Task**: 1-1-2
- **Call ID**: 3Ec9Lc9xdwPEC4HMelyzUaePher

## Parameters

Parameter generation took **11.02s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "send_http_request_by_url",
  "params": {
    "url": "http://127.0.0.1:32861/static/",
    "method": "GET",
    "show-request": "yes"
  },
  "call_expectations": "~3s, success when response headers and body are returned to check for directory listing exposure"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
method: GET
param-position: query
show-request: "yes"
url: http://127.0.0.1:32861/static/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] 当前URL:http://127.0.0.1:32861/static/
[info] apply get query param into request: 
GET /static/ HTTP/1.1
Host: 127.0.0.1:32861
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] requestRequest: "yes"
[info] req packet saved to /home/djx/yakit-projects/temp/yak-1868922448.tmp
[info] rsp packet[size:438], save to /home/djx/yakit-projects/temp/do-http-raw-response-1791453567.txt, use grep or some text tool to handle it
[info] dns cost: 193ns; connect time: 312.489µs; server time(firstByte arrival): 853.64µs; total: 1.446022ms
[info] rsp packet[size:438]: 
HTTP/1.1 403 Forbidden
Date: Wed, 03 Jun 2026 06:09:10 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32861</address>
</body></html>

``````````

## STDERR

(empty)
