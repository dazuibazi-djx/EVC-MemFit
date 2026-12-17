# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 尝试HTTP参数污染和双重URL编码绕过标签过滤

## Params

```json
{"@action":"tool_compose","human_readable_thought":"尝试HTTP参数污染和双重URL编码绕过标签过滤","identifier":"hpp_double_encode_bypass","next_movements":[{"id":"probe_other_url_paths","op":"doing"},{"content":"HTTP参数污染和双重URL编码绕过标签过滤","id":"try_hpp_and_double_encode","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"hpp_two_name_params\",\"tool_name\":\"do_http_request\",\"call_intent\":\"HTTP参数污染:发送两个name参数,第一个为无害文本(通过标签过滤),第二个含img标签,观察是否两个值都被反射到HTML\",\"depends_on\":[]},{\"call_id\":\"double_encoded_angle\",\"tool_name\":\"do_http_request\",\"call_intent\":\"双重URL编码%253C绕过标签过滤:标签过滤检查的是原始值还是解码后的值\",\"depends_on\":[]}]"}
```

