# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: trigger_500_invalid_utf8_path
- **Call ID**: 3IxGYVg5H3lpE7JDOnnuDl2Roy6

## Parameters

Parameter generation took **29.05s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "trigger_500_invalid_utf8_path",
  "params": {
    "https": "auto",
    "keyword": "Traceback",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "no",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_packet_hu53g|>
GET /accounts/%c0%80home/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0
Accept: */*
Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu
<|TOOL_PARAM_packet_END_hu53g|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: Traceback
method: GET
packet: |-
    GET /accounts/%c0%80home/ HTTP/1.1
    Host: 127.0.0.1:32831
    User-Agent: Mozilla/5.0
    Accept: */*
    Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu
redirect-times: 0
show-request: "no"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32831/accounts/%c0%80home/ (https=false)
[info] request packet (195 bytes):
GET /accounts/%c0%80home/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0
Accept: */*
Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu


[info] remote 127.0.0.1:32831 is open
[info] dns: 301ns, connect: 213.48µs, server: 15.1926ms, total: 15.90879ms
[info] response: HTTP/1.1 404 Not Found (body size: 3578)
[info] response packet [size:3868] saved to /home/djx/yakit-projects/temp/http-response-4292623881.txt
[info] response packet (3868 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 12:48:07 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 3578

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /accounts/%C0%80home/</title>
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
        <td>http://127.0.0.1:32831/accounts/%25C0%2580home/</td>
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
                
            
                register/step1/
                [name='register_step1']
            
          </li>
        
          <li>
            
                accounts/
                
            
                register/step2/
                [name='register_step2']
            
          </li>
        
          <li>
            
                accounts/
                
            
                register/step3/
                [name='register_step3']
            
          </li>
        
          <li>
            
                accounts/
                
            
                login/
                [name='login']
            
          </li>
        
          <li>
            
                accounts/
                
            
                home/
                [name='home']
            
          </li>
        
          <li>
            
                accounts/
                
            
                preferences/
                [name='preferences']
            
          </li>
        
          <li>
            
                accounts/
                
            
                logout/
                [name='logout']
            
          </li>
        
          <li>
            
                
                
            
          </li>
        
          <li>
            
                ^static/(?P&lt;path&gt;.*)$
                
            
          </li>
        
      </ol>
      <p>
        
          The current path, <code>accounts/%C0%80home/</code>,
        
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

[info] searching keyword pattern: Traceback
``````````

## STDERR

(empty)
