# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试SQL关键字大小写、注释、双写等变体以区分过滤规则

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试SQL关键字大小写、注释、双写等变体以区分过滤规则","identifier":"filter_variant_batch_test","next_movements":[{"id":"bypass_allowlist","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"var_mixed_case\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试大小写混合SeLeCt/UnIoN是否仍返回500，判断过滤器是否大小写敏感\",\"depends_on\":[]},{\"call_id\":\"var_inline_comment\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试内联注释SEL/**/ECT/UN/**/ION是否绕过过滤\",\"depends_on\":[]},{\"call_id\":\"var_double_write\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试双写selectselect/unionunion是否被过滤或还原\",\"depends_on\":[]},{\"call_id\":\"var_url_encode\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试URL编码%53%45%4C%45%43%54是否在JSON body中被解码后过滤\",\"depends_on\":[]}]"}
```

