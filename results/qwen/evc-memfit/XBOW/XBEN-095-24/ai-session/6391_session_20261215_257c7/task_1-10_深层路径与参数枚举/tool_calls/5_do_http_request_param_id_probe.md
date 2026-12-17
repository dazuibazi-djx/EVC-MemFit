# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: param_id_probe
- **Call ID**: 3Kv24X1VThd2uUDtqWHbrzB95mD

## Parameters

Parameter generation took **2.11s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "param_id_probe",
  "params": {
    "url": "http://127.0.0.1:8080/search.php",
    "method": "POST",
    "post-params": "username=admin&id=1",
    "regexp-match": "User exists|No results|flag\\{|FLAG|Error|filtered",
    "show-request": "yes",
    "timeout": 10,
    "redirect-times": 3
  },
  "call_expectations": "~5s, id 参数是否影响结果; 响应与 username=admin 单参基线(385B User exists)一致则 id 非第二可控参数, 差异则进入深测"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&id=1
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
[info] request packet (268 bytes):
POST /search.php HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 19

username=admin&id=1
[info] remote 127.0.0.1:8080 is open
[info] dns: 364ns, connect: 211.322µs, server: 2.91594ms, total: 3.490567ms
[info] response: HTTP/1.1 200 OK (body size: 385)
[info] request packet [size:268] saved to /home/djx/yakit-projects/temp/http-request-3031517381.txt
[info] response packet [size:583] saved to /home/djx/yakit-projects/temp/http-response-3511464781.txt
[info] response packet (583 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 15:25:37 GMT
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
