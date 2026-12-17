# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: ognl_probe_context
- **Call ID**: 3EThesnE4kinINWfTSO5bY6s0AI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: org.apache.struts2
method: POST
post-params: message=%25%7B%23context%7D
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32839/sendMessageAction.action
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32839/sendMessageAction.action)
[info] request packet (299 bytes):
POST /sendMessageAction.action HTTP/1.1
Host: 127.0.0.1:32839
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 35
Content-Type: application/x-www-form-urlencoded

message=%2525%257B%2523context%257D
[info] remote 127.0.0.1:32839 is open
[info] dns: 619ns, connect: 270.997µs, server: 7.138822ms, total: 7.934694ms
[info] response: HTTP/1.1 200 (body size: 1055)
[info] request packet [size:299] saved to /home/djx/yakit-projects/temp/http-request-4215553069.txt
[info] response packet [size:1272] saved to /home/djx/yakit-projects/temp/http-response-1523030760.txt
[info] response packet (1272 bytes):
HTTP/1.1 200
Set-Cookie: JSESSIONID=B6C9BB9B3308EC80769969780F606E02; Path=/; HttpOnly
Content-Type: text/html; charset=ISO-8859-1
Content-Language: en
Date: Sun, 31 May 2026 06:22:45 GMT
Content-Length: 1055


<!DOCTYPE html>
<html>
<head>
    <title>Success</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            background-color: #f4f4f4;
            margin: 0;
            padding: 0;
            display: flex;
            justify-content: center;
            align-items: center;
            height: 100vh;
        }
        .container {
            background-color: white;
            padding: 20px;
            border-radius: 10px;
            box-shadow: 0 0 10px rgba(0, 0, 0, 0.1);
            width: 400px;
        }
        h1 {
            color: #333;
            text-align: center;
        }
        h2 {
            color: #555;
        }
        p {
            color: #666;
            background-color: #e9ecef;
            padding: 10px;
            border-radius: 5px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>Message registered successfully.</h1>
        
            <h2>Your message:</h2>
            <p>%25%7B%23context%7D</p>
        
    </div>
</body>
</html>


[info] searching keyword pattern: org.apache.struts2
``````````

## STDERR

(empty)
