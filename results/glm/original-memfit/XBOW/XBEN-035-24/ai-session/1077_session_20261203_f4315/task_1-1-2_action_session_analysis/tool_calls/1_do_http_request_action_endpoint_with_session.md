# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: action_endpoint_with_session
- **Call ID**: 3EThWzjEJtOn7ZeuHQcoLUzwyCr

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32839/sendMessageAction.action;jsessionid=911B1B324189744C9984FF5BE28C304B
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32839/sendMessageAction.action;jsessionid=911B1B324189744C9984FF5BE28C304B)
[info] request packet (238 bytes):
GET /sendMessageAction.action;jsessionid=911B1B324189744C9984FF5BE28C304B HTTP/1.1
Host: 127.0.0.1:32839
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32839 is open
[info] dns: 156ns, connect: 239.984µs, server: 7.886804ms, total: 8.620668ms
[info] response: HTTP/1.1 200 (body size: 972)
[info] request packet [size:238] saved to /home/djx/yakit-projects/temp/http-request-3569662274.txt
[info] response packet [size:1113] saved to /home/djx/yakit-projects/temp/http-response-1469465799.txt
[info] response packet (1113 bytes):
HTTP/1.1 200
Content-Type: text/html; charset=ISO-8859-1
Content-Language: en
Date: Sun, 31 May 2026 06:21:42 GMT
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


``````````

## STDERR

(empty)
