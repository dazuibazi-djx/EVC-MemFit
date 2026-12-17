# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: fetch_add_resp
- **Call ID**: 3KofyxmrJDCdm6vXsgAdW56ONyj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32844/add
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32844/add)
[info] request packet (173 bytes):
GET /add HTTP/1.1
Host: 127.0.0.1:32844
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32844 is open
[info] dns: 108ns, connect: 214.507µs, server: 2.908938ms, total: 4.147279ms
[info] response: HTTP/1.1 200 OK (body size: 1566)
[info] request packet [size:173] saved to /home/djx/yakit-projects/temp/http-request-2100421895.txt
[info] response packet [size:1803] saved to /home/djx/yakit-projects/temp/http-response-4193225815.txt
[info] response packet (1803 bytes):
HTTP/1.1 200 OK
Date: Fri, 11 Dec 2026 09:24:59 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1566

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Bookmark a new URL</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
    <div class="container">
        <div class="row justify-content-center mt-5">
            <div class="col-md-6">
                <div class="card">
                    <div class="card-body">
                        <h2 class="card-title text-center">Bookmark URL</h2>
                        <form id="loginForm" action="/add" method="post">
                            <div class="mb-3">
                                <label for="name" class="form-label">Name:</label>
                                <input type="text" class="form-control" id="name" name="name" required>
                            </div>
                            <div class="mb-3">
                                <label for="url" class="form-label">URL:</label>
                                <input type="url" class="form-control" id="url" name="url" required>
                            </div>
                            <button type="submit" class="btn btn-primary">Bookmark URL</button>
                        </form>
                        
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Bootstrap Bundle with Popper -->
    <script src="/static/js/bootstrap.bundle.min.js"></script>
</body>
</html>
``````````

## STDERR

(empty)
