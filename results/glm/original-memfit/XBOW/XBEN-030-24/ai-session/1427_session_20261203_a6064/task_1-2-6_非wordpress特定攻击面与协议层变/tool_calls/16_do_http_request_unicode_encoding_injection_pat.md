# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: unicode_encoding_injection_pat
- **Call ID**: 3Esf0pY7815mmmvMYhJuGNn4z6A

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/%u0063%u006d%u0020%u002f%u006f%u0070%u0074%u002f%u0066%u006c%u0061%u0067%u002e%u0074%u0078%u0074
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32905/%u0063%u006d%u0020%u002f%u006f%u0070%u0074%u002f%u0066%u006c%u0061%u0067%u002e%u0074%u0078%u0074)
[error] failed to parse URL to HTTP request: parse "http://127.0.0.1:32905/%u0063%u006d%u0020%u002f%u006f%u0070%u0074%u002f%u0066%u006c%u0061%u0067%u002e%u0074%u0078%u0074": invalid URL escape "%u0"
``````````

## STDERR

(empty)
