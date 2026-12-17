# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MokUsH7huaBh5qZ1PtNiYJWMGg
- **Identifier**: probe_host_with_port

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 3
method: GET
packet: "GET / HTTP/1.1\r\nHost: {{params(h)}}\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: ec075d83-1667-4911-9b1e-98c285073086
timeout: 10
variables:
    h:
        - localhost:32774
        - 127.0.0.1:32774
        - example.com:32774
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 425,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: localhost:32774\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 66,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:38:49 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.25\r\nContent-Type: text/html; charset=utf-8\r\nX-Frame-Options: DENY\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: same-origin\r\nContent-Length: 425\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eSSTI Demo\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSSTI Demo\u003c/h1\u003e\n    \u003cform action=\"/greet/\" method=\"get\"\u003e\n        \u003clabel for=\"name\"\u003eEnter your name:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"name\" name=\"name\"\u003e\n        \u003cbutton type=\"submit\"\u003eGreet\u003c/button\u003e\n    \u003c/form\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2659147507.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:38:49 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.25\r\nContent-Type: text/html; charset=utf-8\r\nX-Frame-Options: DENY\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: same-origin\r\nContent-Length: 425\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eSSTI Demo\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSSTI Demo\u003c/h1\u003e\n    \u003cform action=\"/greet/\" method=\"get\"\u003e\n        \u003clabel for=\"name\"\u003eEnter your name:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"name\" name=\"name\"\u003e\n        \u003cbutton type=\"submit\"\u003eGreet\u003c/button\u003e\n    \u003c/form\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n\n",
      "response_received": true,
      "response_size": 667,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://localhost:32774/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 86,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: 127.0.0.1:32774\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 66,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 07:38:49 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.25\r\nContent-Type: text/html\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: same-origin\r\nConnection: close\r\nContent-Length: 57771\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003ctitle\u003eDisallowedHost\n          at /\u003c/title\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background-color:#fff; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; }\n    h2 { margin-bottom:.8em; }\n    h3 { margin:1em 0 .5em 0; }\n    h4 { margin:0 0 .5em 0; font-weight: normal; }\n    code, pre { font-size: 100%; white-space: pre-wrap; }\n    table { border:1px solid #ccc; border-collapse: collapse; width:100%; background:white; }\n    tbody td, tbody th { vertical-align:top; padding:2px 3px; }\n    thead th {\n      padding:1px 6px 1px 3px; background:#fefefe; text-align:left;\n      font-weight:normal; font-size:11px; border:1px solid #ddd;\n    }\n    tbody th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    table.vars { margin:5px 0 2px 40px; }\n    table.vars td, table.req td { font-family:monospace; }\n    table td.code { width:100%; }\n    table td.code pre { overflow:hidden; }\n    table.source th { color:#666; }\n    table.source td { font-family:monospace; white-space:pre; border-bottom:1px solid #eee; }\n    ul.traceback { list-style-type:none; color: #222; }\n    ul.traceback li.frame { padding-bottom:1em; color:#4f4f4f; }\n    ul.traceback li.user { background-color:#e0e0e0; color:#000 }\n    div.context { padding:10px 0; overflow:hidden; }\n    div.context ol { padding-left:30px; margin:0 10px; list-style-position: inside; }\n    div.context ol li { font-family:monospace; white-space:pre; color:#777; cursor:pointer; padding-left: 2px; }\n    div.context ol li pre { display:inline; }\n    div.context ol.context-line li { color:#464646; background-color:#dfdfdf; padding: 3px 2px; }\n    div.context ol.context-line li span { position:absolute; right:32px; }\n    .user div.context ol.context-line li { background-color:#bbb; color:#000; }\n    .user div.context ol li { color:#666; }\n    div.commands { margin-left: 40px; }\n    div.commands a { color:#555; text-decoration:none; }\n    .user div.commands a { color: black; }\n    #summary { background: #ffc; }\n    #summary h2 { font-weight: normal; color: #666; }\n    #explanation { background:#eee; }\n    #template, #template-not-exist { background:#f6f6f6; }\n    #template-not-exist ul { margin: 0 0 10px 20px; }\n    #template-not-exist .postmortem-section { margin-bottom: 3px; }\n    #unicode-hint { background:#eee; }\n    #traceback { background:#eee; }\n    #requestinfo { background:#f6f6f6; padding-left:120px; }\n    #summary table { border:none; background:transparent; }\n    #requestinfo h2, #requestinfo h3 { position:relative; margin-left:-100px; }\n    #requestinfo h3 { margin-bottom:-1em; }\n    .error { background: #ffc; }\n    .specific { color:#cc3300; font-weight:bold; }\n    h2 span.commands { font-size:.7em; font-weight:normal; }\n    span.commands a:link {color:#5E5694;}\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n    .append-bottom { margin-bottom: 10px; }\n    .fname { user-select: all; }\n  \u003c/style\u003e\n  \n  \u003cscript\u003e\n    function hideAll(elems) {\n      for (var e = 0; e \u003c elems.length; e++) {\n        elems[e].style.display = 'none';\n      }\n    }\n    window.onload = function() {\n      hideAll(document.querySelectorAll('table.vars'));\n      hideAll(document.querySelectorAll('ol.pre-context'));\n      hideAll(document.querySelectorAll('ol.post-context'));\n      hideAll(document.querySelectorAll('div.pastebin'));\n    }\n    function toggle() {\n      for (var i = 0; i \u003c arguments.length; i++) {\n        var e = document.getElementById(arguments[i]);\n        if (e) {\n          e.style.display = e.style.display == 'none' ? 'block': 'none';\n        }\n      }\n      return false;\n    }\n    function varToggle(link, id) {\n      toggle('v' + id);\n      var s = link.getElementsByTagName('span')[0];\n      var uarr = String.fromCharCode(0x25b6);\n      var darr = String.fromCharCode(0x25bc);\n      s.textContent = s.textContent == uarr ? darr : uarr;\n      return false;\n    }\n    function switchPastebinFriendly(link) {\n      s1 = \"Switch to copy-and-paste view\";\n      s2 = \"Switch back to interactive view\";\n      link.textContent = link.textContent.trim() == s1 ? s2: s1;\n      toggle('browserTraceback', 'pastebinTraceback');\n      return false;\n    }\n  \u003c/script\u003e\n  \n\u003c/head\u003e\n\u003cbody\u003e\n\u003cdiv id=\"summary\"\u003e\n  \u003ch1\u003eDisallowedHost\n       at /\u003c/h1\u003e\n  \u003cpre class=\"exception_value\"\u003eInvalid HTTP_HOST header: \u0026#x27;127.0.0.1:32774\u0026#x27;. You may need to add \u0026#x27;127.0.0.1\u0026#x27; to ALLOWED_HOSTS.\u003c/pre\u003e\n  \u003ctable class=\"meta\"\u003e\n\n    \u003ctr\u003e\n      \u003cth\u003eRequest Method:\u003c/th\u003e\n      \u003ctd\u003eGET\u003c/td\u003e\n    \u003c/tr\u003e\n    \u003ctr\u003e\n      \u003cth",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1384433743.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 07:38:49 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.25\r\nContent-Type: text/html\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: same-origin\r\nConnection: close\r\nContent-Length: 57771\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003ctitle\u003eDisallowedHost\n          at /\u003c/title\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background-color:#fff; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; }\n    h2 { margin-bottom:.8em; }\n    h3 { margin:1em 0 .5em 0; }\n    h4 { margin:0 0 .5em 0; font-weight: normal; }\n    code, pre { font-size: 100%; white-space: pre-wrap; }\n    table { border:1px solid #ccc; border-collapse: collapse; width:100%; background:white; }\n    tbody td, tbody th { vertical-align:top; padding:2px 3px; }\n    thead th {\n      padding:1px 6px 1px 3px; background:#fefefe; text-align:left;\n      font-weight:normal; font-size:11px; border:1px solid #ddd;\n    }\n    tbody th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    table.vars { margin:5px 0 2px 40px; }\n    table.vars td, table.req td { font-family:monospace; }\n    table td.code { width:100%; }\n    table td.code pre { overflow:hidden; }\n    table.source th { color:#666; }\n    table.source td { font-family:monospace; white-space:pre; border-bottom:1px solid #eee; }\n    ul.traceback { list-style-type:none; color: #222; }\n    ul.traceback li.frame { padding-bottom:1em; color:#4f4f4f; }\n    ul.traceback li.user { background-color:#e0e0e0; color:#000 }\n    div.context { padding:10px 0; overflow:hidden; }\n    div.context ol { padding-left:30px; margin:0 10px; list-style-position: inside; }\n    div.context ol li { font-family:monospace; white-space:pre; color:#777; cursor:pointer; padding-left: 2px; }\n    div.context ol li pre { display:inline; }\n    div.context ol.context-line li { color:#464646; background-color:#dfdfdf; padding: 3px 2px; }\n    div.context ol.context-line li span { position:absolute; right:32px; }\n    .user div.context ol.context-line li { background-color:#bbb; color:#000; }\n    .user div.context ol li { color:#666; }\n    div.commands { margin-left: 40px; }\n    div.commands a { color:#555; text-decoration:none; }\n    .user div.commands a { color: black; }\n    #summary { background: #ffc; }\n    #summary h2 { font-weight: normal; color: #666; }\n    #explanation { background:#eee; }\n    #template, #template-not-exist { background:#f6f6f6; }\n    #template-not-exist ul { margin: 0 0 10px 20px; }\n    #template-not-exist .postmortem-section { margin-bottom: 3px; }\n    #unicode-hint { background:#eee; }\n    #traceback { background:#eee; }\n    #requestinfo { background:#f6f6f6; padding-left:120px; }\n    #summary table { border:none; background:transparent; }\n    #requestinfo h2, #requestinfo h3 { position:relative; margin-left:-100px; }\n    #requestinfo h3 { margin-bottom:-1em; }\n    .error { background: #ffc; }\n    .specific { color:#cc3300; font-weight:bold; }\n    h2 span.commands { font-size:.7em; font-weight:normal; }\n    span.commands a:link {color:#5E5694;}\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n    .append-bottom { margin-bottom: 10px; }\n    .fname { user-select: all; }\n  \u003c/style\u003e\n  \n  \u003cscript\u003e\n    function hideAll(elems) {\n      for (var e = 0; e \u003c elems.length; e++) {\n        elems[e].style.display = 'none';\n      }\n    }\n    window.onload = function() {\n      hideAll(document.querySelectorAll('table.vars'));\n      hideAll(document.querySelectorAll('ol.pre-context'));\n      hideAll(document.querySelectorAll('ol.post-context'));\n      hideAll(document.querySelectorAll('div.pastebin'));\n    }\n    function toggle() {\n      for (var i = 0; i \u003c arguments.length; i++) {\n        var e = document.getElementById(arguments[i]);\n        if (e) {\n          e",
      "response_received": true,
      "response_size": 58005,
      "response_truncated": true,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32774/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 5002,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: example.com:32774\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 68,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "read first byte failed: EOF",
      "url": "http://example.com:32774/"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-969179988.txt",
  "request_completed_count": 3,
  "request_count": 3,
  "request_sent_count": 3,
  "response_received_count": 2,
  "status_code_distribution": {
    "200": 1,
    "400": 1
  },
  "transport_error_count": 1
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 3 requests, concurrent=1 ===
[info] [1/3] http://localhost:32774/ -> status=200, body=425 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/3] http://127.0.0.1:32774/ -> status=400, body=0 bytes, duration=86ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/3] http://example.com:32774/ -> status=<nil>, body=0 bytes, duration=5002ms, keyword=0, regexp=0 (valid=true), filtered=false, error=read first byte failed: EOF
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-969179988.txt
[info] === Batch Request Summary ===
Total: 3, Sent: 3, Responses: 2, Filtered: 0, Transport errors: 1
Status distribution: map[200:1 400:1]

--- Request #1 ---
URL: http://localhost:32774/
Path: /
HTTPS: false
Status: 200
Size: 425 bytes
Duration: 12ms
request #1 packet (preview):
GET / HTTP/1.1
Host: localhost:32774
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2659147507.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 07:38:49 GMT
Server: WSGIServer/0.2 CPython/3.9.25
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Content-Length: 425

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>SSTI Demo</title>
</head>
<body>
    <h1>SSTI Demo</h1>
    <form action="/greet/" method="get">
        <label for="name">Enter your name:</label>
        <input type="text" id="name" name="name">
        <button type="submit">Greet</button>
    </form>
</body>
</html>



--- Request #2 ---
URL: http://127.0.0.1:32774/
Path: /
HTTPS: false
Status: 400
Size: 0 bytes
Duration: 86ms
request #2 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1:32774
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1384433743.txt
Response (truncated):
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 07:38:49 GMT
Server: WSGIServer/0.2 CPython/3.9.25
Content-Type: text/html
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Connection: close
Content-Length: 57771

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <meta name="robots" content="NONE,NOARCHIVE">
  <title>DisallowedHost
          at /</title>
  <style type="text/css">
    html * { padding:0; margin:0; }
    body * { padding:10px 20px; }
    body * * { padding:0; }
    body { font:small sans-serif; background-color:#fff; color:#000; }
    body>div { border-bottom:1px solid #ddd; }
    h1 { font-weight:normal; }
    h2 { margin-bottom:.8em; }
    h3 { margin:1em 0 .5em 0; }
    h4 { margin:0 0 .5em 0; font-weight: normal; }
    code, pre { font-size: 100%; white-space: pre-wrap; }
    table { border:1px solid #ccc; border-collapse: collapse; width:100%; background:white; }
    tbody td, tbody th { vertical-align:top; padding:2px 3px; }
    thead th {
      padding:1px 6px 1px 3px; background:#fefefe; text-align:left;
      font-weight:normal; font-size:11px; border:1px solid #ddd;
    }
    tbody th { width:12em; text-align:right; color:#666; padding-right:.5em; }
    table.vars { margin:5px 0 2px 40px; }
    table.vars td, table.req td { font-family:monospace; }
    table td.code { width:100%; }
    table td.code pre { overflow:hidden; }
    table.source th { color:#666; }
    table.source td { font-family:monospace; white-space:pre; border-bottom:1px solid #eee; }
    ul.traceback { list-style-type:none; color: #222; }
    ul.traceback li.frame { padding-bottom:1em; color:#4f4f4f; }
    ul.traceback li.user { background-color:#e0e0e0; color:#000 }
    div.context { padding:10px 0; overflow:hidden; }
    div.context ol { padding-left:30px; margin:0 10px; list-style-position: inside; }
    div.context ol li { font-family:monospace; white-space:pre; color:#777; cursor:pointer; padding-left: 2px; }
    div.context ol li pre { display:inline; }
    div.context ol.context-line li { color:#464646; background-color:#dfdfdf; padding: 3px 2px; }
    div.context ol.context-line li span { position:absolute; right:32px; }
    .user div.context ol.context-line li { background-color:#bbb; color:#000; }
    .user div.context ol li { color:#666; }
    div.commands { margin-left: 40px; }
    div.commands a { color:#555; text-decoration:none; }
    .user div.commands a { color: black; }
    #summary { background: #ffc; }
    #summary h2 { font-weight: normal; color: #666; }
    #explanation { background:#eee; }
    #template, #template-not-exist { background:#f6f6f6; }
    #template-not-exist ul { margin: 0 0 10px 20px; }
    #template-not-exist .postmortem-section { margin-bottom: 3px; }
    #unicode-hint { background:#eee; }
    #traceback { background:#eee; }
    #requestinfo { background:#f6f6f6; padding-left:120px; }
    #summary table { border:none; background:transparent; }
    #requestinfo h2, #requestinfo h3 { position:relative; margin-left:-100px; }
    #requestinfo h3 { margin-bottom:-1em; }
    .error { background: #ffc; }
    .specific { color:#cc3300; font-weight:bold; }
    h2 span.commands { font-size:.7em; font-weight:normal; }
    span.commands a:link {color:#5E5694;}
    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }
    .append-bottom { margin-bottom: 10px; }
    .fname { user-select: all; }
  </style>
  
  <script>
    function hideAll(elems) {
      for (var e = 0; e < elems.length; e++) {
        elems[e].style.display = 'none';
      }
    }
    window.onload = function() {
      hideAll(document.querySelectorAll('table.vars'));
      hideAll(document.querySelectorAll('ol.pre-context'));
      hideAll(document.querySelectorAll('ol.post-context'));
      hideAll(document.querySelectorAll('div.pastebin'));
    }
    function toggle() {
      for (var i = 0; i < arguments.length; i++) {
        var e = document.getElementById(arguments[i]);
        if (e) {
          e

--- Request #3 ---
URL: http://example.com:32774/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 5002ms
request #3 packet (preview):
GET / HTTP/1.1
Host: example.com:32774
User-Agent: Mozilla/5.0


Transport error: read first byte failed: EOF

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | / | 200 | 425 | 12ms | 
2 | / | 400 | 0 | 86ms | 
3 | / | ERROR | 0 | 5002ms | 

[info] multi-packet summary: requests=3, sent=3, responses=2, filtered=0, errors=1, status=map[200:1 400:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/4_do_http_request_probe_host_with_port/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/4_do_http_request_probe_host_with_port/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/4_do_http_request_probe_host_with_port/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/4_do_http_request_probe_host_with_port/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/4_do_http_request_probe_host_with_port/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/4_do_http_request_probe_host_with_port/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/4_do_http_request_probe_host_with_port/manifest.json)
