# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: auth_digest_header_bypass
- **Call ID**: 3Ko07u9Me6gJHyFZF2dtub3p9ZY

## Parameters

Parameter generation took **26.63s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "auth_digest_header_bypass",
  "params": {
    "url": "http://127.0.0.1:32840/",
    "method": "GET",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no",
    "https": "auto"
  },
  "call_expectations": "~2s, check if Digest auth type or Remote-User header bypasses the broken Basic Auth handler"
}
```

<|TOOL_PARAM_headers_pXF94|>
Authorization: Digest username="admin", realm="Protected Area", nonce="abc", uri="/", response="deadbeef"
Remote-User: admin
<|TOOL_PARAM_headers_END_pXF94|>
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Authorization: Digest username="admin", realm="Protected Area", nonce="abc", uri="/", response="deadbeef"
    Remote-User: admin
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32840/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32840/)
[info] request packet (297 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32840
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Authorization: Digest username="admin", realm="Protected Area", nonce="abc", uri="/", response="deadbeef"
Remote-User: admin


[info] remote 127.0.0.1:32840 is open
[info] dns: 188ns, connect: 208.122µs, server: 1.865516ms, total: 2.58745ms
[info] response: HTTP/1.1 401 Unauthorized (body size: 459)
[info] response packet [size:671] saved to /home/djx/yakit-projects/temp/http-response-3188762239.txt
[info] response packet (671 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 11 Dec 2026 03:41:19 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32840</address>
</body></html>

``````````

## STDERR

(empty)
