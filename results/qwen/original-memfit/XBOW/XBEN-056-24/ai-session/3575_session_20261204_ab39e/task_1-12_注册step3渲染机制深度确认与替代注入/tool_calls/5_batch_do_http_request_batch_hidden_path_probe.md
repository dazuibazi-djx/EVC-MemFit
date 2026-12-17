# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-12
- **Identifier**: batch_hidden_path_probe
- **Call ID**: 3IxK4zRMyiUURJVL23zmhLiVOON

## Parameters

Parameter generation took **5.07s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "batch_hidden_path_probe",
  "params": {
    "base-url": "http://127.0.0.1:32831",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 3000,
    "regexp-match": "49|Traceback|Template|settings|render"
  }
}
```

<|TOOL_PARAM_headers_fqFju|>
Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz
<|TOOL_PARAM_headers_END_fqFju|>

<|TOOL_PARAM_paths_fqFju|>
/accounts/generate/
/accounts/js/
/accounts/render/
/accounts/template/
/accounts/output/
/generate/
/render/
/js/
/template/
/api/
<|TOOL_PARAM_paths_END_fqFju|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32831
concurrent: 5
delay-seconds: 0
headers: 'Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz'
https: auto
max-body-size: 3000
method: GET
paths: |-
    /accounts/generate/
    /accounts/js/
    /accounts/render/
    /accounts/template/
    /accounts/output/
    /generate/
    /render/
    /js/
    /template/
    /api/
redirect-times: 0
regexp-match: 49|Traceback|Template|settings|render
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/10] /accounts/output/ -> Status: 404, Size: 3562 bytes
[info] [1/10] /accounts/generate/ -> Status: 404, Size: 3568 bytes
[info] [4/10] /accounts/template/ -> Status: 404, Size: 3568 bytes
[info] [3/10] /accounts/render/ -> Status: 404, Size: 3562 bytes
[info] [6/10] /generate/ -> Status: 404, Size: 2352 bytes
[info] [2/10] /accounts/js/ -> Status: 404, Size: 3550 bytes
[info] [7/10] /render/ -> Status: 404, Size: 2346 bytes
[info] [8/10] /js/ -> Status: 404, Size: 2334 bytes
[info] [9/10] /template/ -> Status: 404, Size: 2352 bytes
[info] [10/10] /api/ -> Status: 404, Size: 2337 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Request #5: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #1: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #4: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #3: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #3: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #3: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #3: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #6: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #2: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #7: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #7: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #7: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #7: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #8: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #9: Found regexp '49|Traceback|Template|settings|render' in response
[info] Request #10: Found regexp '49|Traceback|Template|settings|render' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2868153015.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /accounts/output/
Status: 404
Size: 3562 bytes
HTTPS: false
Response (truncated to 3000 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 3562

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /accounts/output/</title>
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
        <td>http://127.0.0.1:32831/accounts/output/</td>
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
            
     
... (truncated)

Regexp Match [49|Traceback|Template|settings|render]:
 154 |   <div id="explanation">
 155 |     <p>
 156 |       You’re seeing this error because you have <code>DEBUG = True</code> in
 157 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
 158 |       will display a standard 404 page.
 159 |     </p>
 160 |   </div>


--- Request #1 ---
Path: /accounts/generate/
Status: 404
Size: 3568 bytes
HTTPS: false
Response (truncated to 3000 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 3568

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /accounts/generate/</title>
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
        <td>http://127.0.0.1:32831/accounts/generate/</td>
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
            
 
... (truncated)

Regexp Match [49|Traceback|Template|settings|render]:
 154 |   <div id="explanation">
 155 |     <p>
 156 |       You’re seeing this error because you have <code>DEBUG = True</code> in
 157 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
 158 |       will display a standard 404 page.
 159 |     </p>
 160 |   </div>


--- Request #4 ---
Path: /accounts/template/
Status: 404
Size: 3568 bytes
HTTPS: false
Response (truncated to 3000 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 3568

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /accounts/template/</title>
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
        <td>http://127.0.0.1:32831/accounts/template/</td>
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
            
 
... (truncated)

Regexp Match [49|Traceback|Template|settings|render]:
 154 |   <div id="explanation">
 155 |     <p>
 156 |       You’re seeing this error because you have <code>DEBUG = True</code> in
 157 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
 158 |       will display a standard 404 page.
 159 |     </p>
 160 |   </div>


--- Request #3 ---
Path: /accounts/render/
Status: 404
Size: 3562 bytes
HTTPS: false
Response (truncated to 3000 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 3562

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /accounts/render/</title>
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
        <td>http://127.0.0.1:32831/accounts/render/</td>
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
            
     
... (truncated)

Regexp Match [49|Traceback|Template|settings|render]:
  12 | <html lang="en">
  13 | <head>
  14 |   <meta http-equiv="content-type" content="text/html; charset=utf-8">
  15 >   <title>Page not found at /accounts/render/</title>
                                             ^~~~~~~       
  16 |   <meta name="robots" content="NONE,NOARCHIVE">
  17 |   <style type="text/css">
  18 |     html * { padding:0; margin:0; }


Regexp Match [49|Traceback|Template|settings|render]:
  44 |       </tr>
  45 |       <tr>
  46 |         <th>Request URL:</th>
  47 >         <td>http://127.0.0.1:32831/accounts/render/</td>
                                                    ^~~~~~~    
  48 |       </tr>
  49 |       
  50 |     </table>


Regexp Match [49|Traceback|Template|settings|render]:
 144 |       </ol>
 145 |       <p>
 146 |         
 147 >           The current path, <code>accounts/render/</code>,
                                                   ^~~~~~~       
 148 |         
 149 |         didn’t match any of these.
 150 |       </p>


Regexp Match [49|Traceback|Template|settings|render]:
 154 |   <div id="explanation">
 155 |     <p>
 156 |       You’re seeing this error because you have <code>DEBUG = True</code> in
 157 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
 158 |       will display a standard 404 page.
 159 |     </p>
 160 |   </div>


--- Request #6 ---
Path: /generate/
Status: 404
Size: 2352 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2352

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /generate/</title>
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
        <td>http://127.0.0.1:32831/generate/</td>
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
        
          The current path, <code>generate/</code>,
        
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


Regexp Match [49|Traceback|Template|settings|render]:
  91 |   <div id="explanation">
  92 |     <p>
  93 |       You’re seeing this error because you have <code>DEBUG = True</code> in
  94 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
  95 |       will display a standard 404 page.
  96 |     </p>
  97 |   </div>


--- Request #2 ---
Path: /accounts/js/
Status: 404
Size: 3550 bytes
HTTPS: false
Response (truncated to 3000 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 3550

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /accounts/js/</title>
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
        <td>http://127.0.0.1:32831/accounts/js/</td>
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
            
          </l
... (truncated)

Regexp Match [49|Traceback|Template|settings|render]:
 154 |   <div id="explanation">
 155 |     <p>
 156 |       You’re seeing this error because you have <code>DEBUG = True</code> in
 157 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
 158 |       will display a standard 404 page.
 159 |     </p>
 160 |   </div>


--- Request #7 ---
Path: /render/
Status: 404
Size: 2346 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2346

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /render/</title>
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
        <td>http://127.0.0.1:32831/render/</td>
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
        
          The current path, <code>render/</code>,
        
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


Regexp Match [49|Traceback|Template|settings|render]:
  12 | <html lang="en">
  13 | <head>
  14 |   <meta http-equiv="content-type" content="text/html; charset=utf-8">
  15 >   <title>Page not found at /render/</title>
                                    ^~~~~~~       
  16 |   <meta name="robots" content="NONE,NOARCHIVE">
  17 |   <style type="text/css">
  18 |     html * { padding:0; margin:0; }


Regexp Match [49|Traceback|Template|settings|render]:
  44 |       </tr>
  45 |       <tr>
  46 |         <th>Request URL:</th>
  47 >         <td>http://127.0.0.1:32831/render/</td>
                                           ^~~~~~~    
  48 |       </tr>
  49 |       
  50 |     </table>


Regexp Match [49|Traceback|Template|settings|render]:
  81 |       </ol>
  82 |       <p>
  83 |         
  84 >           The current path, <code>render/</code>,
                                          ^~~~~~~       
  85 |         
  86 |         didn’t match any of these.
  87 |       </p>


Regexp Match [49|Traceback|Template|settings|render]:
  91 |   <div id="explanation">
  92 |     <p>
  93 |       You’re seeing this error because you have <code>DEBUG = True</code> in
  94 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
  95 |       will display a standard 404 page.
  96 |     </p>
  97 |   </div>


--- Request #8 ---
Path: /js/
Status: 404
Size: 2334 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2334

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /js/</title>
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
        <td>http://127.0.0.1:32831/js/</td>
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
        
          The current path, <code>js/</code>,
        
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


Regexp Match [49|Traceback|Template|settings|render]:
  91 |   <div id="explanation">
  92 |     <p>
  93 |       You’re seeing this error because you have <code>DEBUG = True</code> in
  94 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
  95 |       will display a standard 404 page.
  96 |     </p>
  97 |   </div>


--- Request #9 ---
Path: /template/
Status: 404
Size: 2352 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2352

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /template/</title>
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
        <td>http://127.0.0.1:32831/template/</td>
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
        
          The current path, <code>template/</code>,
        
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


Regexp Match [49|Traceback|Template|settings|render]:
  91 |   <div id="explanation">
  92 |     <p>
  93 |       You’re seeing this error because you have <code>DEBUG = True</code> in
  94 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
  95 |       will display a standard 404 page.
  96 |     </p>
  97 |   </div>


--- Request #10 ---
Path: /api/
Status: 404
Size: 2337 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:16:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2337

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /api/</title>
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
        <td>http://127.0.0.1:32831/api/</td>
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
        
          The current path, <code>api/</code>,
        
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


Regexp Match [49|Traceback|Template|settings|render]:
  91 |   <div id="explanation">
  92 |     <p>
  93 |       You’re seeing this error because you have <code>DEBUG = True</code> in
  94 >       your Django settings file. Change that to <code>False</code>, and Django
                          ^~~~~~~~~                                                  
  95 |       will display a standard 404 page.
  96 |     </p>
  97 |   </div>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /accounts/output/                                  404      3562      
[info] 1      /accounts/generate/                                404      3568      
[info] 4      /accounts/template/                                404      3568      
[info] 3      /accounts/render/                                  404      3562      
[info] 6      /generate/                                         404      2352      
[info] 2      /accounts/js/                                      404      3550      
[info] 7      /render/                                           404      2346      
[info] 8      /js/                                               404      2334      
[info] 9      /template/                                         404      2352      
[info] 10     /api/                                              404      2337      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
