# Tool Call Report: brute

## Basic Info

- **Tool**: brute
- **Task**: 1-4
- **Call ID**: 3EMqITAbIlfVrYzojolqiIx2g5T

## Parameters

Parameter generation took **17.84s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "brute",
  "params": {
    "target": "127.0.0.1:32799",
    "typeName": "tomcat"
  },
  "call_expectations": "~30s, brute工具不支持HTTP表单爆破，此调用为响应系统调度；预期返回失败或不适用提示，后续需切换至do_http_request对wp-login.php进行POST爆破"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
target: 127.0.0.1:32799
typeName: tomcat
``````````

## Execution Result

Tool: brute
Status: Success
Data: {"stdout":""}


## STDOUT

(empty)

## STDERR

``````````
context canceled
``````````
