# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-13
- **Identifier**: trigger_500_invalid_wizard_ste
- **Call ID**: 3IxJS9QG5SPQWsekg6KuRZTAItJ

## Parameters

Parameter generation took **15.77s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "trigger_500_invalid_wizard_step",
  "call_expectations": "~3s, success when Django 500 with TemplateDoesNotExist traceback appears; 404 means step routing is handled gracefully",
  "params": {
    "url": "http://127.0.0.1:32831/accounts/register/step99/",
    "method": "GET",
    "headers": "Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy",
    "keyword": "Traceback",
    "redirect-times": 0,
    "timeout": 10,
    "https": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy'
https: auto
keyword: Traceback
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step99/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/accounts/register/step99/)
[info] request packet (247 bytes):
GET /accounts/register/step99/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy


[info] remote 127.0.0.1:32831 is open
[info] dns: 198ns, connect: 204.463µs, server: 6.023256ms, total: 6.769432ms
[info] response: HTTP/1.1 404 Not Found (body size: 3589)
[info] response packet [size:3879] saved to /home/djx/yakit-projects/temp/http-response-3584951753.txt
[info] response packet (3879 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 13:11:44 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 3589

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /accounts/register/step99/</title>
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
        <td>http://127.0.0.1:32831/accounts/register/step99/</td>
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
        
          The current path, <code>accounts/register/step99/</code>,
        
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
