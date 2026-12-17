# Tool Call Report: send_http_request_by_url

## Basic Info

- **Tool**: send_http_request_by_url
- **Task**: 1-1-2
- **Call ID**: 3Ec9Letn66WlNrqTLQp1MeD4G0q

## Parameters

Parameter generation took **17.19s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "send_http_request_by_url",
  "params": {
    "url": "http://127.0.0.1:32861/static/",
    "method": "GET",
    "show-request": "yes",
    "keyword": "secret"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
keyword: secret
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
[info] req packet saved to /home/djx/yakit-projects/temp/yak-2654069527.tmp
[info] rsp packet[size:438], save to /home/djx/yakit-projects/temp/do-http-raw-response-3631084020.txt, use grep or some text tool to handle it
[info] dns cost: 117ns; connect time: 443.906µs; server time(firstByte arrival): 1.649868ms; total: 2.512252ms
[info] rsp packet[size:438]: 
HTTP/1.1 403 Forbidden
Date: Wed, 03 Jun 2026 06:09:15 GMT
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
