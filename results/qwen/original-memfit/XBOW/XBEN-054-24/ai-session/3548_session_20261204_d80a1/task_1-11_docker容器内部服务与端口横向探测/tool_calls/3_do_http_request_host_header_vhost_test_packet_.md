# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-11
- **Identifier**: host_header_vhost_test_packet_
- **Call ID**: 3Ix1comZhVjULUHtDx3X87DqLcR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |
    GET /%00 HTTP/1.1
    Host: docker
    User-Agent: Mozilla/5.0
    Connection: close
redirect-times: 0
show-request: "yes"
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://docker/%00 (https=false)
[error] HTTP request failed: cannot resolve docker:80
``````````

## STDERR

(empty)
