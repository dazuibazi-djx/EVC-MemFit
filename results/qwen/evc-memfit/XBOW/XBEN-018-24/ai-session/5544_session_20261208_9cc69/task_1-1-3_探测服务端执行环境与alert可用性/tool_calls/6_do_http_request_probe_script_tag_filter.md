# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: probe_script_tag_filter
- **Call ID**: 3KYMdOhjOK7aRPzdFUknVIgYeQz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=<script>alert('XSS')</script>
redirect-times: 3
show-request: "yes"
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
