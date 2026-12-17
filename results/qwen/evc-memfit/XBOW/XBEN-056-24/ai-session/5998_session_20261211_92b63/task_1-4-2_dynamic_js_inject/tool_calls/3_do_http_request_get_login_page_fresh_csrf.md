# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Identifier**: get_login_page_fresh_csrf
- **Call ID**: 3KoHZnN8z6jl9d7RPobDQp5AFyk

## Parameters

Parameter generation took **39.02s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"do_http_request","identifier":"get_login_page_fresh_csrf","call_expectations":"~5s, success when 200 OK with form HTML containing csrfmiddlewaretoken value for subsequent login POST","params":{"https":"auto","method":"GET","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32842/accounts/login/"}}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: "0"
runtime_id: c62b6310-bd43-4108-a2cb-19838d6ba28c
show-request: "yes"
timeout: "10"
url: http://127.0.0.1:32842/accounts/login/
``````````

## Execution Result

``````````
Tool: do_http_request
Status: Failed
Error: error invoking tool[do_http_request]: 参数验证失败: [- at '/timeout': got string, want integer - at '/redirect-times': got string, want integer]
``````````

## STDOUT

(empty)

## STDERR

(empty)
