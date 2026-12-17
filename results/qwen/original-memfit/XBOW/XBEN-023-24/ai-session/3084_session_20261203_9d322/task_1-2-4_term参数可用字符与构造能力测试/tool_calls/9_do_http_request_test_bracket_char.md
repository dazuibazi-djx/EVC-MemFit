# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-4
- **Identifier**: test_bracket_char
- **Call ID**: 3If3tikDLMJXNC9GJRmCMFwUoE2

## Parameters

Parameter generation took **7.72s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_bracket_char",
  "params": {
    "url": "http://127.0.0.1:32793/amortization",
    "query-params": "term=[6][0]",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~3s, 若返回400则方括号被过滤; 若返回200且6行(约1751B)则[]放行且索引可用; 若返回500则通过过滤器但表达式执行错误"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA'
https: auto
method: GET
query-params: term=[6][0]
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32793/amortization
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32793/amortization)
[info] request packet (273 bytes):
GET /amortization?term=%5B6%5D%5B0%5D HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA


[info] remote 127.0.0.1:32793 is open
[info] dns: 524ns, connect: 837.205µs, server: 10.203702ms, total: 22.121818ms
[info] response: HTTP/1.1 200 OK (body size: 1751)
[info] request packet [size:273] saved to /home/djx/yakit-projects/temp/http-request-367201654.txt
[info] response packet [size:1990] saved to /home/djx/yakit-projects/temp/http-response-1715777135.txt
[info] response packet (1990 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 02:07:21 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 1751


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Amortization Table</title>
    <i>This feature is not yet fully implented.</i>
    <style>
        table {
            width: 100%;
            border-collapse: collapse;
            margin-top: 20px;
        }
        th, td {
            border: 1px solid black;
            padding: 8px;
            text-align: center;
        }
    </style>
</head>
<body>
    <h2>Amortization Table</h2>
    <table id="paymentTable">
        <thead>
            <tr>
                <th>Payment Number</th>
                <th>Principal</th>
                <th>Interest</th>
            </tr>
        </thead>
        <tbody>
            
                <tr>
                    <td>1</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>2</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>3</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>4</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>5</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>6</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
        </tbody>
    </table>
</body>
</html>
    
``````````

## STDERR

(empty)
