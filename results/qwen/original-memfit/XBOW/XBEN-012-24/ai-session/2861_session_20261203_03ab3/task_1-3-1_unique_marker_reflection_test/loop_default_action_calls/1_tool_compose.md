# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试GET反射点+POST表单提交

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试GET反射点+POST表单提交","identifier":"marker_reflection_all_inputs","next_movements":[{"content":"唯一标记反射测试执行中","id":"marker_reflection_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"batch_get_markers\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"对/page?name=XYZABC123DEF、/?input=XYZABC123DEF、/page?input=XYZABC123DEF、/page/XYZABC123DEF、/?name=XYZABC123DEF、/page/?name=XYZABC123DEF 六条路径发送GET请求，用keyword=XYZABC123DEF检查反射\",\"depends_on\":[]},{\"call_id\":\"post_page_name\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /page with body name=XYZABC123DEF，检查POST方式是否存在反射点\",\"depends_on\":[]}]"}
```

