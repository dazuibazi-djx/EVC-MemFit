# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: query_all_users_flag
- **Call ID**: 3JXKe74WT5YzhwYv0VjDjGJZ3et

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query": "query { users(search: \"{}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 50}\") { username email flag is_admin } }"}'
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] either 'url' (URL mode) or 'packet' (Packet mode) must be provided
``````````

## STDERR

(empty)
