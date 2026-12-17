# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-4
- **Identifier**: probe_sku_process_via_127001_4
- **Call ID**: 3Eyai7ueNcz0vLHmznF7qmlJqIv

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: sku=test123&name=test&description=test
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:4455/sku_process
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:4455/sku_process)
[error] HTTP request failed: dial tcp 127.0.0.1:4455: connect: connection refused
``````````

## STDERR

(empty)
