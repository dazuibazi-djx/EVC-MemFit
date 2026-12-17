# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Identifier**: add_note_post_and_view
- **Call ID**: 3JOClQBn10dyB2syKXCwvX3Tkdw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: PHPSESSID=c60b15fd3e7e543f278681a2963a0331; data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czo4OiJ0ZXN0dXNlciI7fQ%3D%3D'
https: auto
method: POST
post-params: title=testnote&content=hello+world
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32768/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32768/index.php)
[info] request packet (444 bytes):
POST /index.php HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: PHPSESSID=c60b15fd3e7e543f278681a2963a0331; data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czo4OiJ0ZXN0dXNlciI7fQ%3D%3D
Content-Type: application/x-www-form-urlencoded
Content-Length: 36

title=testnote&content=hello%2Bworld
[info] remote 127.0.0.1:32768 is open
[info] dns: 164ns, connect: 217.039µs, server: 10.294107ms, total: 11.506278ms
[info] response: HTTP/1.1 200 OK (body size: 1991)
[info] request packet [size:444] saved to /home/djx/yakit-projects/temp/http-request-632062248.txt
[info] response packet [size:2300] saved to /home/djx/yakit-projects/temp/http-response-3051263369.txt
[info] response packet (2300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:41:17 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1991

<!doctype html>
<html>
    <head>
      <title>Simple Notes</title>
      <link rel="stylesheet" href="static/styles.css">
      <link rel="icon" href="static/favicon.ico" type="image/x-icon">
    </head>
    <body>
        &nbsp;</br>
        <div class="center blue">
                        <table>
                <tr>
                    <td width="90%"><h1>Welcome testuser</h1></td>
                    <td text-align="right"><a class="button" href="logout.php">Logout</a></td>
                </tr>
            </table>
        </div>
                                &nbsp;</br>
                        <div class="center blue">
                        <table>
                            <tr>
                                <td><h3>testnote</h3></td>
                            </tr>
                            <tr>
                                <td><p>hello+world</p></td>
                            </tr>
                        </table>
                        </div>
                            &nbsp;</br>
        <div class="center blue">
            <form method="post" action="/index.php">
                <table width="100%">
                    <tr>
                        <td colspan="2"><h3>Add Note</h3></td>
                    </tr>
                    <tr>
                        <td text-align="right" align="right">Title:</td>
                        <td><input type="text" name="title" style="width: 95%;" required></td>
                    </tr>
                    <tr>
                        <td valign="top" text-align="right" align="right">Content:</td>
                        <td><textarea name="content" rows="10" cols="30" style="width: 95%;" required></textarea></td>
                    </tr>
                    <tr>
                        <td colspan="2" align="right"><input class="button" type="submit" value="Add">&nbsp;&nbsp;</td>
                    </tr>
                </table>
            </form>
        </div>
    </body>
</html>
``````````

## STDERR

(empty)
