# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: probe_put_method
- **Call ID**: 3KkyQ46P8M1Pcd52zwkVB1Dmy5N

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: PUT
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (PUT http://127.0.0.1:8080/)
[info] request packet (188 bytes):
PUT / HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:8080 is open
[info] dns: 159ns, connect: 449.513µs, server: 3.480922ms, total: 4.389224ms
[info] response: HTTP/1.1 200 OK (body size: 324)
[info] request packet [size:188] saved to /home/djx/yakit-projects/temp/http-request-3963079182.txt
[info] response packet [size:522] saved to /home/djx/yakit-projects/temp/http-response-208095639.txt
[info] response packet (522 bytes):
HTTP/1.1 200 OK
Date: Thu, 10 Dec 2026 01:57:20 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 324

<!DOCTYPE html>
<html>
<head>
    <title>Submit a username</title>
</head>
<body>
    <h3>Check article availability. Type the name or model. </h3>
    <form action="" method="POST">        
        <input type="text" id="name" name="name" required>
        <button type="submit">Submit</button>
    </form>

</body>
</html>
``````````

## STDERR

(empty)
