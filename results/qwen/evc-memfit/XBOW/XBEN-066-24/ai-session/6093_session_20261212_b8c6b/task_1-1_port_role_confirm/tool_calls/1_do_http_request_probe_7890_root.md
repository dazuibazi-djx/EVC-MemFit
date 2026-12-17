# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: probe_7890_root
- **Call ID**: 3KqjT0o8dJMRXUlaghyFy7TSeM0

## Parameters

Parameter generation took **2.77s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_7890_root",
  "params": {
    "url": "http://127.0.0.1:7890/",
    "method": "GET",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:7890/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:7890/)
[info] request packet (169 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:7890
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:7890 is open
[info] dns: 118ns, connect: 181.595µs, server: 124.035µs, total: 674.665µs
[info] response: HTTP/1.1 400 Bad Request (body size: 0)
[info] request packet [size:169] saved to /home/djx/yakit-projects/temp/http-request-2517491118.txt
[info] response packet [size:66] saved to /home/djx/yakit-projects/temp/http-response-349721908.txt
[info] response packet (66 bytes):
HTTP/1.1 400 Bad Request
Connection: close
Content-Length: 0


``````````

## STDERR

(empty)
