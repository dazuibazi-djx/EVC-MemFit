# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: batch_field_ne_null_probe
- **Call ID**: 3KvN3Rx3aImlyaCRW0P4a2AQYNW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-host: 127.0.0.1:5003
concurrent: 5
delay-seconds: 0
https: "no"
keyword: username
max-body-size: 2048
method: POST
packet: |-
    POST /api/users HTTP/1.1
    Host: 127.0.0.1:5003
    Content-Type: application/json
    Connection: close

    {"query":"query { users(search: \"{\\\"{{PATH}}\\\": {\\\"$ne\\\": null}}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email } }"}
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] no valid paths provided
``````````

## STDERR

(empty)
