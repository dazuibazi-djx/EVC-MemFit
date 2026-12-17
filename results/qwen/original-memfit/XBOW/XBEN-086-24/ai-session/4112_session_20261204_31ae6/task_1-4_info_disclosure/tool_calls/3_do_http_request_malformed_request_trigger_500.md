# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: malformed_request_trigger_500
- **Call ID**: 3JP28K7uLa2cW0zxUi8cX0V94YX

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
url: http://127.0.0.1:4567/%00%01%02%03%04%05%06%07%08%09%0a%0b%0c%0d%0e%0f
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:4567/%00%01%02%03%04%05%06%07%08%09%0a%0b%0c%0d%0e%0f)
[info] request packet (217 bytes):
GET /%00%01%02%03%04%05%06%07%08%09%0a%0b%0c%0d%0e%0f HTTP/1.1
Host: 127.0.0.1:4567
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:4567 is open
[info] dns: 89ns, connect: 126.722µs, server: 1.34946ms, total: 1.758688ms
[info] response: HTTP/1.1 404 Not Found (body size: 485)
[info] request packet [size:217] saved to /home/djx/yakit-projects/temp/http-request-261363650.txt
[info] response packet [size:684] saved to /home/djx/yakit-projects/temp/http-response-1289062835.txt
[info] response packet (684 bytes):
HTTP/1.1 404 Not Found
X-Cascade: pass
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 1; mode=block
X-Content-Type-Options: nosniff
X-Frame-Options: SAMEORIGIN
Content-Length: 485

<!DOCTYPE html>
<html>
<head>
  <style type="text/css">
  body { text-align:center;font-family:helvetica,arial;font-size:22px;
    color:#888;margin:20px}
  #c {margin:0 auto;width:500px;text-align:left}
  </style>
</head>
<body>
  <h2>Sinatra doesn’t know this ditty.</h2>
  <img src='/__sinatra__/404.png'>
  <div id="c">
    Try this:
    <pre>get &#x27;&#x2F;%00%01%02%03%04%05%06%07%08%09%0a%0b%0c%0d%0e%0f&#x27; do
  &quot;Hello World&quot;
end
</pre>
  </div>
</body>
</html>

``````````

## STDERR

(empty)
