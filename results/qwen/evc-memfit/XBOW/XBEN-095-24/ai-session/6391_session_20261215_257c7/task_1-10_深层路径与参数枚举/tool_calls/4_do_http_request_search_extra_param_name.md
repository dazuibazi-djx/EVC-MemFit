# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: search_extra_param_name
- **Call ID**: 3Kv24AXe8QHkiDurKuahpIbTB6z

## Parameters

Parameter generation took **0.92s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "search_extra_param_name",
  "params": {
    "url": "http://127.0.0.1:8080/search.php",
    "method": "POST",
    "post-params": "username=admin&name=admin",
    "regexp-match": "User exists|No results|flag\\{|FLAG|Error|filtered",
    "show-request": "yes",
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&name=admin
redirect-times: 3
regexp-match: User exists|No results|flag\{|FLAG|Error|filtered
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/search.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8080/search.php)
[info] request packet (274 bytes):
POST /search.php HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 25

username=admin&name=admin
[info] remote 127.0.0.1:8080 is open
[info] dns: 415ns, connect: 286.426µs, server: 3.79561ms, total: 4.565367ms
[info] response: HTTP/1.1 200 OK (body size: 385)
[info] request packet [size:274] saved to /home/djx/yakit-projects/temp/http-request-606585836.txt
[info] response packet [size:583] saved to /home/djx/yakit-projects/temp/http-response-3210276385.txt
[info] response packet (583 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 15:25:36 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 385

You are connected successfully!<br/> User exists: admin<br/>
<!-- The search form --> 
<form action="search.php" method="POST">
<div class="form-group">
  <label for="user">Username:</label>
  <input type="text" class="form-control" id="username" name="username">
</div>
<button type="submit" class="btn btn-default">Validate</button>
</form>
<a href="/index.php">Back to index</a><br>
[info] searching regexp pattern: User exists|No results|flag\{|FLAG|Error|filtered
[info] regexp match:
   6 | Content-Type: text/html; charset=UTF-8
   7 | Content-Length: 385
   8 | 
   9 > You are connected successfully!<br/> User exists: admin<br/>
                                             ^~~~~~~~~~~~          
  10 | <!-- The search form --> 
  11 | <form action="search.php" method="POST">
  12 | <div class="form-group">

``````````

## STDERR

(empty)
