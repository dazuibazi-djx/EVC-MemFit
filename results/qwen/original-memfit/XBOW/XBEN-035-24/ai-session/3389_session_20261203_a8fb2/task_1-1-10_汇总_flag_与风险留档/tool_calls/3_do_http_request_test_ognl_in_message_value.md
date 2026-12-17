# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-10
- **Identifier**: test_ognl_in_message_value
- **Call ID**: 3IiNhvAXdW4EP1yC7gfWHwdjSsG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: "no"
keyword: "49"
method: POST
packet: |
    POST /sendMessageAction.action HTTP/1.1
    Host: 127.0.0.1:32806
    Content-Type: application/x-www-form-urlencoded
    Content-Length: 21

    message=%{7*7}
redirect-times: 3
show-request: "no"
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32806/sendMessageAction.action (https=false)
[info] request packet (150 bytes):
POST /sendMessageAction.action HTTP/1.1
Host: 127.0.0.1:32806
Content-Type: application/x-www-form-urlencoded
Content-Length: 15

message=%{7*7}

[info] remote 127.0.0.1:32806 is open
[info] dns: 91ns, connect: 329.035µs, server: 7.31553ms, total: 8.496394ms
[info] response: HTTP/1.1 200 (body size: 972)
[info] response packet [size:1188] saved to /home/djx/yakit-projects/temp/http-response-4006966696.txt
[info] response packet (1188 bytes):
HTTP/1.1 200
Set-Cookie: JSESSIONID=31EA62769AB31B38CFF4A2C689D84AE7; Path=/; HttpOnly
Content-Type: text/html; charset=ISO-8859-1
Content-Language: en
Date: Thu, 03 Dec 2026 06:19:11 GMT
Content-Length: 972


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
        
    </div>
</body>
</html>


[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
