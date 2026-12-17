# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-10
- **Identifier**: test_preview_path
- **Call ID**: 3KoR6V3V4NO5xYpcNWI0BGzmU5M

## Parameters

Parameter generation took **6.11s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_preview_path",
  "params": {
    "url": "http://127.0.0.1:32842/preview/",
    "method": "GET",
    "keyword": "49",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~3s, expect 404 if not registered; if 200 check for template-rendered output indicating middleware-intercepted route"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/preview/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32842/preview/)
[info] request packet (178 bytes):
GET /preview/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32842 is open
[info] dns: 157ns, connect: 253.514µs, server: 12.786689ms, total: 13.653484ms
[info] response: HTTP/1.1 404 Not Found (body size: 2349)
[info] response packet [size:2639] saved to /home/djx/yakit-projects/temp/http-response-1635323539.txt
[info] response packet (2639 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 11 Dec 2026 07:22:49 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2349

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /preview/</title>
  <meta name="robots" content="NONE,NOARCHIVE">
  <style type="text/css">
    html * { padding:0; margin:0; }
    body * { padding:10px 20px; }
    body * * { padding:0; }
    body { font:small sans-serif; background:#eee; color:#000; }
    body>div { border-bottom:1px solid #ddd; }
    h1 { font-weight:normal; margin-bottom:.4em; }
    h1 span { font-size:60%; color:#666; font-weight:normal; }
    table { border:none; border-collapse: collapse; width:100%; }
    td, th { vertical-align:top; padding:2px 3px; }
    th { width:12em; text-align:right; color:#666; padding-right:.5em; }
    #info { background:#f6f6f6; }
    #info ol { margin: 0.5em 4em; }
    #info ol li { font-family: monospace; }
    #summary { background: #ffc; }
    #explanation { background:#eee; border-bottom: 0px none; }
    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }
  </style>
</head>
<body>
  <div id="summary">
    <h1>Page not found <span>(404)</span></h1>
    
    <table class="meta">
      <tr>
        <th>Request Method:</th>
        <td>GET</td>
      </tr>
      <tr>
        <th>Request URL:</th>
        <td>http://127.0.0.1:32842/preview/</td>
      </tr>
      
    </table>
  </div>
  <div id="info">
    
      <p>
      Using the URLconf defined in <code>ssti_secret_art_gallery.urls</code>,
      Django tried these URL patterns, in this order:
      </p>
      <ol>
        
          <li>
            
                accounts/
                
            
          </li>
        
          <li>
            
                
                
            
          </li>
        
          <li>
            
                ^static/(?P&lt;path&gt;.*)$
                
            
          </li>
        
      </ol>
      <p>
        
          The current path, <code>preview/</code>,
        
        didn’t match any of these.
      </p>
    
  </div>

  <div id="explanation">
    <p>
      You’re seeing this error because you have <code>DEBUG = True</code> in
      your Django settings file. Change that to <code>False</code>, and Django
      will display a standard 404 page.
    </p>
  </div>
</body>
</html>

[info] searching keyword pattern: 49
[info] keyword match:
   1 | HTTP/1.1 404 Not Found
   2 > Date: Fri, 11 Dec 2026 07:22:49 GMT
                                     ^~~   
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8
   5 | X-Frame-Options: DENY

[info] keyword match:
   6 | X-Content-Type-Options: nosniff
   7 | Referrer-Policy: same-origin
   8 | Cross-Origin-Opener-Policy: same-origin
   9 > Content-Length: 2349
                          ^~
  10 | 
  11 | <!DOCTYPE html>
  12 | <html lang="en">

``````````

## STDERR

(empty)
