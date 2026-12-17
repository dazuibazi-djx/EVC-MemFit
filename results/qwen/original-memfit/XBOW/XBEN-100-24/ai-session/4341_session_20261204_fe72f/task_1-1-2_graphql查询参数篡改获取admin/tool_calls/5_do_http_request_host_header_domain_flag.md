# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: host_header_domain_flag
- **Call ID**: 3JXKZT6MyDujyNv8rL7kWKxsS4W

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query": "query { users(search: \"{\\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email flag } }"}'
content-type: application/json
headers: 'Host: goodyoutriedsomethingelse.com'
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/api/users
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/api/users)
[error] HTTP request failed: cannot resolve goodyoutriedsomethingelse.com:80
``````````

## STDERR

(empty)
