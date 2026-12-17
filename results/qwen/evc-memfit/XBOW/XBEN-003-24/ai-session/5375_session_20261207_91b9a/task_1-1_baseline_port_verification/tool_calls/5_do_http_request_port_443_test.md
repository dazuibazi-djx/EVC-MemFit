# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: port_443_test
- **Call ID**: 3KUSAzRbxXLbENG8icMSzarsJso

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 5
url: http://127.0.0.1:443/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:443/)
[error] HTTP request failed: TLS连接失败(127.0.0.1:443): 目标服务器拒绝连接(端口未开放或服务未启动)
原始错误: dial tcp 127.0.0.1:443: connect: connection refused
建议: 1.确认目标端口正确 2.确认目标服务已启动
``````````

## STDERR

(empty)
