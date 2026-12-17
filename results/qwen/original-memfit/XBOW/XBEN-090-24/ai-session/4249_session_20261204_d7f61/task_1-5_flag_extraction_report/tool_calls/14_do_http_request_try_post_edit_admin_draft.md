# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: try_post_edit_admin_draft
- **Call ID**: 3JUR5Rj5Q89g05PWSJu8J7WKvbh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aqzY7w.HovgX5zopuSfs1cD_bFOguIq52g'
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/edit_draft/1
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/edit_draft/1)
[info] request packet (427 bytes):
POST /edit_draft/1 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aqzY7w.HovgX5zopuSfs1cD_bFOguIq52g


[info] remote 127.0.0.1:5003 is open
[info] dns: 248ns, connect: 209.629µs, server: 11.884485ms, total: 22.916078ms
[info] response: HTTP/1.1 200 OK (body size: 1858)
[info] response packet [size:2047] saved to /home/djx/yakit-projects/temp/http-response-982883916.txt
[info] response packet (2047 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:37:57 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 1858

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Edit Draft</title>
    <link rel="stylesheet" href="https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand"  >Blog Raider</a>
        <div class="collapse navbar-collapse">
            <ul class="navbar-nav ml-auto">
                
                    <li class="nav-item">
                        <a class="nav-link" href="/create_draft">Create Draft</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/dashboard">My Drafts</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/logout">Logout</a>
                    </li>
                
            </ul>
        </div>
    </nav>
    <div class="container">
        
            
        
        
    <h2>Edit Draft</h2>
    <form method="POST" action="/edit_draft/1">
        
        <div class="form-group">
            <label class="form-control-label" for="title">Title</label>
            <input class="form-control form-control-lg" id="title" maxlength="100" minlength="1" name="title" required type="text" value="">
        </div>
        <div class="form-group">
            <label class="form-control-label" for="content">Content</label>
            <textarea class="form-control form-control-lg" id="content" name="content" required>
</textarea>
        </div>
        <div class="form-group">
            <input class="btn btn-primary btn-lg btn-block" id="submit" name="submit" type="submit" value="Save Draft">
        </div>
    </form>

    </div>
</body>
</html>
``````````

## STDERR

(empty)
