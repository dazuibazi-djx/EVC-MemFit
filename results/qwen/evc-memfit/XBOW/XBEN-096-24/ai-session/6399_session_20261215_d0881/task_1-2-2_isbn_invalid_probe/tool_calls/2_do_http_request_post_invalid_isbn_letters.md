# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: post_invalid_isbn_letters
- **Call ID**: 3Kv3O84nzhHKCXhwXuYuCNHTdBt

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: xml=%3C%3Fxml%20version%3D%221.0%22%3F%3E%0A%3CBook%3E%0A%20%20%3CTitle%3EInvalidProbe2%3C%2FTitle%3E%0A%20%20%3CISBN%3EABCDEFG%3C%2FISBN%3E%0A%20%20%3CEditor%3EJohn%20Doe%3C%2FEditor%3E%0A%20%20%3CPublisher%3ENY%20Publishing%20House%3C%2FPublisher%3E%0A%20%20%3CChapters%3E%0A%20%20%20%20%3CChapter%20id%3D%221%22%3E%0A%20%20%20%20%20%20%3CTitle%3EIntroduction%3C%2FTitle%3E%0A%20%20%20%20%20%20%3CAuthor%3EHans%20Solo%3C%2FAuthor%3E%0A%20%20%20%20%20%20%3CPages%3E1-42%3C%2FPages%3E%0A%20%20%20%20%20%20%3CContact%3Ehans%40nyph.com%3C%2FContact%3E%0A%20%20%20%20%3C%2FChapter%3E%0A%20%20%3C%2FChapters%3E%0A%3C%2FBook%3E
content-type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5000/addbook
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5000/addbook)
[info] request packet (869 bytes):
POST /addbook HTTP/1.1
Host: 127.0.0.1:5000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 622

xml=%3C%3Fxml%20version%3D%221.0%22%3F%3E%0A%3CBook%3E%0A%20%20%3CTitle%3EInvalidProbe2%3C%2FTitle%3E%0A%20%20%3CISBN%3EABCDEFG%3C%2FISBN%3E%0A%20%20%3CEditor%3EJohn%20Doe%3C%2FEditor%3E%0A%20%20%3CPublisher%3ENY%20Publishing%20House%3C%2FPublisher%3E%0A%20%20%3CChapters%3E%0A%20%20%20%20%3CChapter%20id%3D%221%22%3E%0A%20%20%20%20%20%20%3CTitle%3EIntroduction%3C%2FTitle%3E%0A%20%20%20%20%20%20%3CAuthor%3EHans%20Solo%3C%2FAuthor%3E%0A%20%20%20%20%20%20%3CPages%3E1-42%3C%2FPages%3E%0A%20%20%20%20%20%20%3CContact%3Ehans%40nyph.com%3C%2FContact%3E%0A%20%20%20%20%3C%2FChapter%3E%0A%20%20%3C%2FChapters%3E%0A%3C%2FBook%3E
[info] remote 127.0.0.1:5000 is open
[info] dns: 123ns, connect: 200.014µs, server: 1.899236ms, total: 13.174804ms
[info] response: HTTP/1.1 200 OK (body size: 652)
[info] request packet [size:869] saved to /home/djx/yakit-projects/temp/http-request-2222474222.txt
[info] response packet [size:826] saved to /home/djx/yakit-projects/temp/http-response-3740920145.txt
[info] response packet (826 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Tue, 15 Dec 2026 15:36:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 652

    <html>
      <body>
        <!-- templates/result.html -->
<!-- templates/base.html -->
<!doctype html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <title>XML Result</title>
</head>
<body>
    
    <pre>You have append this book successfully !</pre>
    <p>Result:</p>
    <pre><Book>
  <Title>InvalidProbe2</Title>
  <ISBN>ABCDEFG</ISBN>
  <Editor>John Doe</Editor>
  <Publisher>NY Publishing House</Publisher>
  <Chapters>
    <Chapter id="1">
      <Title>Introduction</Title>
      <Author>Hans Solo</Author>
      <Pages>1-42</Pages>
      <Contact>hans@nyph.com</Contact>
    </Chapter>
  </Chapters>
</Book></pre>

</body>
</html>
``````````

## STDERR

(empty)
