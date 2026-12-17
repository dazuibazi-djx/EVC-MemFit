# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: admin_login_post_test
- **Call ID**: 3EU3e50wj9RiZcNgzshqDZ8QiGE

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=admin&password=admin&role=admin
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (284 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 40

username=admin&password=admin&role=admin
[info] remote 127.0.0.1:5003 is open
[info] dns: 171ns, connect: 174.588µs, server: 5.906216ms, total: 16.881689ms
[info] response: HTTP/1.1 200 OK (body size: 113)
[info] request packet [size:284] saved to /home/djx/yakit-projects/temp/http-request-2287935619.txt
[info] response packet [size:279] saved to /home/djx/yakit-projects/temp/http-response-1038327545.txt
[info] response packet (279 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:23:32 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}

``````````

## STDERR

(empty)
