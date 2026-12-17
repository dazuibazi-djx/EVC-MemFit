# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3KtNCx063FnwZxuMxO1hyKRnWlk

## Parameters

Parameter generation took **1.46s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "method": "GET",
    "redirect-times": 0,
    "regexp-match": "(?i)key|secret|console|debug|pin|token",
    "show-request": "yes",
    "timeout": 10,
    "url": "http://127.0.0.1:32864/console"
  }
}
```

<|TOOL_PARAM_timeout_ETweB|>10<|TOOL_PARAM_timeout_END_ETweB|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
regexp-match: (?i)key|secret|console|debug|pin|token
runtime_id: 83fda92c-c866-4a4e-b590-522fc17a5b12
show-request: "yes"
timeout: "10"
url: http://127.0.0.1:32864/console
``````````

## Execution Result

``````````
Tool: do_http_request
Status: Failed
Error: error invoking tool[do_http_request]: 参数验证失败: [- at '/timeout': got string, want integer]
``````````

## STDOUT

(empty)

## STDERR

(empty)
