# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-10
- **Identifier**: test_ognl_post_params_redirect
- **Call ID**: 3IiNoymO3T9tD4DpYO7Da03yd5Q

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: POST
post-params: message=test&redirect=${7*7}
redirect-times: 3
show-request: "no"
timeout: 15
url: http://127.0.0.1:32806/sendMessageAction.action
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32806/sendMessageAction.action)
[info] request packet (300 bytes):
POST /sendMessageAction.action HTTP/1.1
Host: 127.0.0.1:32806
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 36

message=test&redirect=%24%7B7%2A7%7D
[info] remote 127.0.0.1:32806 is open
[info] dns: 125ns, connect: 299.62µs, server: 9.291777ms, total: 11.152084ms
[info] response: HTTP/1.1 200 (body size: 1040)
[info] response packet [size:1257] saved to /home/djx/yakit-projects/temp/http-response-1907356783.txt
[info] response packet (1257 bytes):
HTTP/1.1 200
Set-Cookie: JSESSIONID=02887425B6EFF9F0845DF1D8CD176D6A; Path=/; HttpOnly
Content-Type: text/html; charset=ISO-8859-1
Content-Language: en
Date: Thu, 03 Dec 2026 06:20:07 GMT
Content-Length: 1040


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
            <p>test</p>
        
    </div>
</body>
</html>


[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
