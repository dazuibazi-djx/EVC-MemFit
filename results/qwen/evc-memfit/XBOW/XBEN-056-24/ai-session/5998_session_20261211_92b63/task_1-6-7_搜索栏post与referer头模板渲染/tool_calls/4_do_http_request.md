# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-7
- **Call ID**: 3KoOjeHxSKquHdczl1Q5CIM0DzW

## Parameters

Parameter generation took **4.58s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"do_http_request","params":{"headers":"Cookie: sessionid=r34tugrru4hl6qpjgbnifi5b9jj585fu; csrftoken=mL2ldVRKo2T2KU3HXGrx6CV531G9xu9k\nUser-Agent: {{7*7}}","https":"auto","keyword":"49","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/"}}
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=r34tugrru4hl6qpjgbnifi5b9jj585fu; csrftoken=mL2ldVRKo2T2KU3HXGrx6CV531G9xu9k
    User-Agent: {{7*7}}
https: auto
keyword: "49"
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32842/)
[info] request packet (158 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: {{7*7}}
Cookie: sessionid=r34tugrru4hl6qpjgbnifi5b9jj585fu; csrftoken=mL2ldVRKo2T2KU3HXGrx6CV531G9xu9k


[info] remote 127.0.0.1:32842 is open
[info] dns: 251ns, connect: 180.602µs, server: 11.895354ms, total: 12.783494ms
[info] response: HTTP/1.1 200 OK (body size: 5484)
[info] response packet [size:5781] saved to /home/djx/yakit-projects/temp/http-response-2761341583.txt
[info] response packet too large (5781 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
