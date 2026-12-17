# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: param_extra
- **Call ID**: 3Kv23GlHewTArmfl0M8W3j1S5A1

## Parameters

Parameter generation took **2.17s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "param_extra",
  "params": {
    "url": "http://127.0.0.1:8080/search.php",
    "method": "POST",
    "post-params": "username=admin&param=admin",
    "regexp-match": "User exists|No results|flag\\{|FLAG|Error|filtered",
    "show-request": "yes",
    "timeout": 10,
    "redirect-times": 3
  },
  "call_expectations": "~5s, 与 User exists/No results 基线对比; param 不被消费则响应与 username=admin 单参一致, 差异则进入第二参数深测"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&param=admin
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
[info] request packet (275 bytes):
POST /search.php HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 26

username=admin&param=admin
[info] remote 127.0.0.1:8080 is open
[info] dns: 197ns, connect: 206.361µs, server: 3.159275ms, total: 3.681939ms
[info] response: HTTP/1.1 200 OK (body size: 385)
[info] request packet [size:275] saved to /home/djx/yakit-projects/temp/http-request-3311323584.txt
[info] response packet [size:583] saved to /home/djx/yakit-projects/temp/http-response-3684668549.txt
[info] response packet (583 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 15:25:27 GMT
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
